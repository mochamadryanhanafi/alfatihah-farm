// Package dokumen memuat agregat baca-saja untuk berkas PDF dan cetak label:
//
//   - GET  /v1/documents/{type}/{id} — PDF invoice, nota timbang, kwitansi, surat jalan, slip gaji (docs/endpoints/01 §5.18);
//   - POST /v1/labels, GET /v1/labels — PDF label 60×40 mm (QR/barcode) + riwayat cetak (docs/endpoints/07 §6.12).
//
// Paket ini hanya MEMBACA tabel domain lain (penjualan, tim, kandang, ternak, gudang) lewat SQL dan tidak mengimpor
// paket domain lain; satu-satunya tabel yang ditulisnya adalah milik sendiri (label_prints, label_print_items).
// PDF ditulis dengan stdlib (pdf.go), QR dengan pembuat kecil (qr.go). Nilai total/terbilang dicetak dari kolom
// tersimpan di server; tidak dihitung ulang (kecuali total slip gaji, yang memang tak punya kolom total).
package dokumen

import (
	"context"
	"sync"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ReceiptPrintCounter adalah PORT ke modul penjualan: menambah receipts.print_count tiap PDF kwitansi diminta
// (INTEGRATION-TODO: "Modul Dokumen memanggil penjualan.BumpReceiptPrintCount"). Agregat tidak boleh menulis tabel
// domain lain maupun mengimpor penjualan, jadi adaptor ditulis koordinator di internal/app (tetapkan
// DokumenReceiptPrints). Semantik: ikut transaksi/ctx pemanggil, berlingkup farmID; galat tidak menggagalkan GET.
type ReceiptPrintCounter interface {
	Bump(ctx context.Context, farmID, receiptID string) error
}

type noopCounter struct{}

func (noopCounter) Bump(context.Context, string, string) error { return nil }

// Service adalah layanan dokumen & label.
type Service struct {
	d      *db.DB
	signer *Signer
	now    func() time.Time
	prints ReceiptPrintCounter

	logo     LogoLoader
	logoMu   sync.Mutex
	logoMemo map[string]*pdfImage // farmID/uploadID → gambar (nil = gagal dibaca); unggahan tak berubah isinya
}

// NewService membuat Service. prints boleh nil (tanpa pencacah cetak kwitansi).
func NewService(d *db.DB, signer *Signer, now func() time.Time, prints ReceiptPrintCounter) *Service {
	if now == nil {
		now = time.Now
	}
	if prints == nil {
		prints = noopCounter{}
	}
	return &Service{d: d, signer: signer, now: now, prints: prints}
}

// Document adalah respons GET /v1/documents/{type}/{id} (status selalu "ready": PDF dibuat sinkron).
type Document struct {
	Type         string
	ID           string
	Number       string // kosong = null (slip gaji)
	EmployeeName string
	Period       string
	FileName     string
	PageCount    int
	Size         int
	URL          string
	URLExpiresAt time.Time
}

// Get menerbitkan dokumen PDF. Urutan galat: jenis tak dikenal / id tak valid → 404; tanpa izin jenis → 403;
// tak ada atau milik farm lain → 404; status belum boleh dicetak → 409.
func (s *Service) Get(ctx context.Context, p *auth.Principal, typ, docID string) (*Document, error) {
	spec, ok := docSpecs[typ]
	if !ok || !id.Valid(docID) {
		return nil, apperr.NotFound()
	}
	if !p.Can(spec.perm) {
		return nil, apperr.Forbidden()
	}
	r, err := s.render(ctx, spec, p.FarmID, docID)
	if err != nil {
		return nil, err
	}
	if typ == "receipt" {
		_ = s.prints.Bump(ctx, p.FarmID, docID) // kegagalan penghitung cetak tidak menghalangi dokumen
	}
	// Setiap penerbitan URL dicatat di audit (siapa, dokumen, request_id); URL sendiri tidak dicatat.
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "document.view", EntityType: typ, EntityID: docID}); err != nil {
		return nil, apperr.Internal(err)
	}
	u, exp := s.signer.URL(typ, p.FarmID, docID)
	return &Document{Type: typ, ID: docID, Number: r.number, EmployeeName: r.employeeName, Period: r.period,
		FileName: r.fileName, PageCount: r.pageCount, Size: len(r.pdf), URL: u, URLExpiresAt: exp}, nil
}

// SetLogoLoader memasang port pembaca berkas logo (nil = dokumen tanpa logo).
func (s *Service) SetLogoLoader(l LogoLoader) { s.logo = l }

// logoFor mengembalikan logo farm siap tanam, atau nil. Hasil disimpan per unggahan: mengganti logo di Pengaturan
// membuat unggahan baru (id baru), jadi cache tidak pernah basi.
func (s *Service) logoFor(ctx context.Context, farmID, uploadID string) *pdfImage {
	if s.logo == nil || uploadID == "" || !id.Valid(uploadID) {
		return nil
	}
	key := farmID + "/" + uploadID
	s.logoMu.Lock()
	img, ok := s.logoMemo[key]
	s.logoMu.Unlock()
	if ok {
		return img
	}
	b, err := s.logo(ctx, farmID, uploadID)
	if err != nil {
		return nil // galat baca sementara: jangan disimpan, coba lagi pada cetak berikutnya
	}
	img, err = decodeLogo(b)
	if err != nil {
		img = nil // format tak didukung (mis. WebP) — disimpan agar tidak didekode ulang tiap cetak
	}
	s.logoMu.Lock()
	if s.logoMemo == nil || len(s.logoMemo) >= 64 {
		s.logoMemo = map[string]*pdfImage{}
	}
	s.logoMemo[key] = img
	s.logoMu.Unlock()
	return img
}
