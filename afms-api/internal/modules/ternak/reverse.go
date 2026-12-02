package ternak

import (
	"context"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
)

// ReverseSaleExit membatalkan keluarnya ternak karena PENJUALAN (pengiriman yang sudah berangkat dibatalkan):
// catatan Ternak Keluar kategori `sold` dihapus (nomor KELUAR-… tidak dipakai ulang; jejaknya ada di Audit Trail
// pemanggil), status kembali `active` di lokasi terakhirnya, dan isi blok bertambah lagi lewat Places.Adjust.
// Dipanggil modul orkestrator (opspenjualan) di dalam transaksi pemanggil; mengunci baris ternak (FOR UPDATE).
//
//   - notes = catatan keluar yang diharapkan ("Pengiriman <nomor>"); kosong = tidak diperiksa. Catatan milik
//     pengiriman lain → 409 state_conflict (ternak tidak dikembalikan).
//   - Idempoten: ternak yang sudah aktif tanpa catatan keluar → (false, nil).
//   - Episode karantina yang ditutup saat keluar TIDAK dibuka lagi (riwayat tetap benar).
//
// Mengembalikan true bila ternak benar-benar dikembalikan.
func (s *Service) ReverseSaleExit(ctx context.Context, farmID, livestockID, notes string) (bool, error) {
	if !validID(livestockID) {
		return false, apperr.NotFound()
	}
	l, err := s.st.getLivestock(ctx, farmID, livestockID, true)
	if err != nil {
		return false, internal(err)
	}
	if l == nil {
		return false, apperr.NotFound()
	}
	q := s.d.Q(ctx)
	var exitID, exitNotes string
	err = q.QueryRow(ctx, `SELECT id::text, coalesce(notes, '') FROM livestock_exits WHERE farm_id = $1 AND livestock_id = $2 AND category = 'sold'`,
		farmID, livestockID).Scan(&exitID, &exitNotes)
	if err != nil {
		if db.IsNoRows(err) {
			if l.Status == StatusActive {
				return false, nil
			}
			return false, apperr.StateConflict("Ternak " + l.Eartag + " tidak berstatus terjual, tidak dapat dikembalikan.")
		}
		return false, internal(err)
	}
	if notes != "" && exitNotes != notes {
		return false, apperr.StateConflict("Ternak " + l.Eartag + " terjual lewat pengiriman lain.")
	}
	if l.Status != StatusSoldAlive {
		return false, apperr.StateConflict("Ternak " + l.Eartag + " tidak berstatus terjual, tidak dapat dikembalikan.")
	}
	if _, err := q.Exec(ctx, `DELETE FROM livestock_exits WHERE id = $1`, exitID); err != nil {
		return false, internal(err)
	}
	if _, err := q.Exec(ctx, `UPDATE livestock SET status = 'active', updated_at = now() WHERE id = $1`, l.ID); err != nil {
		return false, internal(err)
	}
	if l.Loc.BlockID != "" {
		var w int64
		if l.LastWeightG != nil {
			w = *l.LastWeightG
		}
		if err := s.ports.Places.Adjust(ctx, farmID, []BlockDelta{{BlockID: l.Loc.BlockID, Heads: 1, WeightG: w}}); err != nil {
			return false, internal(err)
		}
	}
	return true, nil
}
