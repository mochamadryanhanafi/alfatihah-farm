// Package selisih memiliki dokumen selisih `SELISIH-YYYY-MM-NNNN` (tabel variance_documents, migrasi 0830).
//
// Dokumen dibuat otomatis oleh domain lain: serah terima shift dengan selisih (Kandang, lewat adaptor di
// internal/app) dan penerimaan pengiriman dengan selisih (Penjualan; dokumennya dibuat trigger basis data dari
// kolom shipments.variance_number). Tindak lanjut dilakukan di web; kontrak mobile tidak punya endpoint selisih.
// Paket ini tidak mengimpor modul lain dan tidak mengirim notifikasi: pemanggil (adaptor) yang memanggil umum.Notify.
package selisih

import (
	"context"
	"errors"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// Sumber dokumen selisih.
const (
	SourceHandover = "handover"
	SourceShipment = "shipment"
)

// Prefix nomor dokumen.
const Prefix = "SELISIH"

// Line adalah satu baris selisih (per blok / per butir).
type Line struct {
	Label    string
	Unit     string  // "ekor", "kg", …
	Expected float64 // nilai menurut sistem / pengiriman
	Actual   float64 // nilai fisik / diterima
}

// Input adalah masukan Create.
type Input struct {
	FarmID       string
	Source       string // SourceHandover | SourceShipment
	SourceID     string
	SourceNumber string
	Date         time.Time // tanggal kalender farm
	ActorID      string    // "" = tidak diketahui
	// Nomor yang sudah diterbitkan pemanggil (mis. Penjualan). Kosong = diterbitkan di sini lewat docseq.
	Number  string
	Summary string

	// Handover.
	PenID, BlockID string
	SystemCount    int
	PhysicalCount  int
	// Shipment (milli-unit: 1000 = 1 qty).
	QtyDiffMilli *int64
	WeightDiffG  *int64

	Lines []Line
}

// Doc adalah hasil Create.
type Doc struct {
	ID      string
	Number  string
	Created bool // false = dokumen untuk sumber ini sudah ada (idempoten) dan dikembalikan apa adanya
}

// Create membuat dokumen selisih dalam transaksi pemanggil (q = d.Q(ctx)). Idempoten per (Source, SourceID):
// pemanggilan ulang mengembalikan dokumen yang ada tanpa nomor baru. Selisih handover wajib ≠ 0.
func Create(ctx context.Context, q db.Querier, in Input) (Doc, error) {
	switch {
	case !id.Valid(in.FarmID) || !id.Valid(in.SourceID):
		return Doc{}, errors.New("selisih: FarmID/SourceID tidak valid")
	case in.Source != SourceHandover && in.Source != SourceShipment:
		return Doc{}, fmt.Errorf("selisih: sumber %q tidak dikenal", in.Source)
	case in.Date.IsZero():
		return Doc{}, errors.New("selisih: tanggal wajib diisi")
	case in.Source == SourceHandover && in.PhysicalCount == in.SystemCount:
		return Doc{}, errors.New("selisih: serah terima tanpa selisih tidak membuat dokumen")
	case in.Source == SourceShipment && in.QtyDiffMilli == nil && in.WeightDiffG == nil:
		return Doc{}, errors.New("selisih: selisih pengiriman wajib diisi")
	}
	// Penguncian per sumber: dua pembuat bersamaan untuk sumber yang sama tidak menerbitkan dua nomor.
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "selisih:"+in.Source+":"+in.SourceID); err != nil {
		return Doc{}, err
	}
	var d Doc
	err := q.QueryRow(ctx, `SELECT id::text, number FROM variance_documents WHERE source = $1 AND source_id = $2 AND farm_id = $3`,
		in.Source, in.SourceID, in.FarmID).Scan(&d.ID, &d.Number)
	if err == nil {
		return d, nil
	}
	if !db.IsNoRows(err) {
		return Doc{}, err
	}

	number := in.Number
	if number == "" {
		if number, err = docseq.Next(ctx, q, in.FarmID, Prefix, in.Date); err != nil {
			return Doc{}, err
		}
	}
	d = Doc{ID: id.New(), Number: number, Created: true}
	date := time.Date(in.Date.Year(), in.Date.Month(), in.Date.Day(), 0, 0, 0, 0, time.UTC)
	var (
		pen, block, actor any
		sys, phys, diff   any
		qty               any
	)
	if in.PenID != "" {
		pen = in.PenID
	}
	if in.BlockID != "" {
		block = in.BlockID
	}
	if in.ActorID != "" {
		actor = in.ActorID
	}
	if in.Source == SourceHandover {
		sys, phys, diff = in.SystemCount, in.PhysicalCount, in.PhysicalCount-in.SystemCount
	}
	if in.QtyDiffMilli != nil {
		qty = *in.QtyDiffMilli
	}
	if _, err := q.Exec(ctx, `INSERT INTO variance_documents
		(id, farm_id, number, source, source_id, source_number, date, pen_id, block_id, system_count, physical_count, difference,
		 qty_diff, weight_diff_g, summary, created_by)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,$9,$10,$11,$12,$13::bigint::numeric / 1000,$14,NULLIF($15,''),$16)`,
		d.ID, in.FarmID, d.Number, in.Source, in.SourceID, in.SourceNumber, date, pen, block, sys, phys, diff,
		qty, in.WeightDiffG, in.Summary, actor); err != nil {
		return Doc{}, err
	}
	for i, l := range in.Lines {
		if _, err := q.Exec(ctx, `INSERT INTO variance_lines (id, variance_id, seq, label, unit, expected, actual, difference)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id.New(), d.ID, i+1, l.Label, l.Unit, l.Expected, l.Actual, l.Actual-l.Expected); err != nil {
			return Doc{}, err
		}
	}
	return d, nil
}
