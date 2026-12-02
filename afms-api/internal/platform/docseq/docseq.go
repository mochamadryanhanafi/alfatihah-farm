// Package docseq membuat nomor dokumen berurutan per (farm, prefiks, tahun, bulan): PREFIX-YYYY-MM-NNNN.
package docseq

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"afms-api/internal/platform/db"
)

// Formatter adalah hook penomoran yang dipasang perakit (adaptor): menerbitkan nomor menurut pengaturan Nomor Dokumen
// farm (gaya sederhana/formal, awalan). handled=false → Next memakai perilaku bawaan (PREFIX-YYYY-MM-NNNN).
// Hook dipanggil di transaksi pembuat dokumen (q = transaksi yang sama); galat dikembalikan apa adanya.
type Formatter func(ctx context.Context, q db.Querier, farmID, prefix string, date time.Time) (number string, handled bool, err error)

var formatter atomic.Pointer[Formatter]

// SetFormatter memasang (f != nil) atau mencabut (nil) hook penomoran untuk seluruh proses. Tanpa hook, perilaku
// Next tidak berubah sama sekali.
func SetFormatter(f Formatter) {
	if f == nil {
		formatter.Store(nil)
		return
	}
	formatter.Store(&f)
}

type skipKey struct{}

// WithoutFormatter menghasilkan ctx yang membuat Next melewati hook. Dipakai hook itu sendiri saat mendelegasikan
// kembali ke Next (mis. lewat admincore.NextNumber gaya sederhana), agar tidak rekursif.
func WithoutFormatter(ctx context.Context) context.Context {
	return context.WithValue(ctx, skipKey{}, true)
}

// Next mengembalikan nomor berikutnya, mis. "BIAYA-2026-11-0007". WAJIB dipanggil di dalam transaksi
// yang membuat dokumennya: upsert mengunci baris urutan sampai commit, sehingga dua pembuat bersamaan
// tidak pernah mendapat nomor sama dan transaksi yang dibatalkan tidak membuat nomor bolong.
// t = tanggal dokumen (zona kalender farm).
func Next(ctx context.Context, q db.Querier, farmID, prefix string, t time.Time) (string, error) {
	if f := formatter.Load(); f != nil && ctx.Value(skipKey{}) == nil {
		if n, handled, err := (*f)(ctx, q, farmID, prefix, t); handled || err != nil {
			return n, err
		}
	}
	y, m := t.Year(), int(t.Month())
	var last int
	err := q.QueryRow(ctx, `
		INSERT INTO document_sequences (farm_id, prefix, year, month, last) VALUES ($1, $2, $3, $4, 1)
		ON CONFLICT (farm_id, prefix, year, month) DO UPDATE SET last = document_sequences.last + 1
		RETURNING last`, farmID, prefix, y, m).Scan(&last)
	if err != nil {
		return "", fmt.Errorf("docseq: %w", err)
	}
	return fmt.Sprintf("%s-%04d-%02d-%04d", prefix, y, m, last), nil
}
