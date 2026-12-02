package ternak

import (
	"context"
	"sort"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/id"
)

// Efek untuk domain lain. Metode di bawah dipanggil oleh adaptor koordinator (internal/app/wire_*.go) di dalam
// transaksi permintaan modul pemanggil (ctx dibawa apa adanya). Modul ini tidak mengimpor modul lain.

// LivestockState adalah keadaan ternak yang dibutuhkan modul lain (penjualan, pemotongan, kandang).
type LivestockState struct {
	ID            string
	Eartag        string
	Sex           string
	Status        string // livestock_status
	Condition     string
	LastWeightG   *int64 // bobot terakhir (g)
	PenID         string
	BlockID       string
	IsQuarantined bool
}

func stateOf(l *Livestock) LivestockState {
	return LivestockState{ID: l.ID, Eartag: l.Eartag, Sex: l.Sex, Status: l.Status, Condition: l.Condition, LastWeightG: l.LastWeightG,
		PenID: l.Loc.PenID, BlockID: l.Loc.BlockID, IsQuarantined: l.IsQuarantined}
}

// LockLivestock mengunci baris ternak (FOR UPDATE, urut id agar bebas deadlock) dan mengembalikan keadaannya.
// Dipakai penjualan (SO/invoice) dan pemotongan untuk memastikan ternak masih aktif sebelum dijual/dipotong.
// ID yang tidak ada di farm → apperr.NotFound().
func (s *Service) LockLivestock(ctx context.Context, farmID string, ids ...string) ([]LivestockState, error) {
	return s.states(ctx, farmID, true, ids)
}

// Snapshot membaca keadaan ternak tanpa mengunci: status dan bobot terakhir (tampilan/penilaian).
func (s *Service) Snapshot(ctx context.Context, farmID string, ids ...string) ([]LivestockState, error) {
	return s.states(ctx, farmID, false, ids)
}

func (s *Service) states(ctx context.Context, farmID string, lock bool, ids []string) ([]LivestockState, error) {
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	out := make([]LivestockState, 0, len(sorted))
	for _, lid := range sorted {
		l, err := s.loadLivestock(ctx, farmID, lid, lock)
		if err != nil {
			return nil, err
		}
		out = append(out, stateOf(l))
	}
	return out, nil
}

// ExitResult adalah catatan keluar yang dibuat.
type ExitResult struct {
	ID     string
	Number string // KELUAR-YYYY-MM-NNNN
}

// RecordExit mencatat ternak keluar otomatis dari modul lain: invoice terbit (Category=sold → status sold_alive),
// pemotongan dikonfirmasi (Category=slaughtered → slaughtered). Mengunci ternak, menutup karantina berjalan,
// mengeluarkannya dari isi blok, dan membuat catatan KELUAR-… (urutan sama dengan keluar manual).
// Galat: apperr.StateConflict bila ternak sudah keluar; apperr.NotFound bila tidak ada.
func (s *Service) RecordExit(ctx context.Context, r ExitRequest) (ExitResult, error) {
	if r.Category == ExitDead || r.Category == ExitGrant || r.Category == ExitFarmTransfer || r.Category == ExitOther {
		// Kematian dan keluar manual punya jalurnya sendiri (endpoint); domain lain hanya sold/slaughtered.
		return ExitResult{}, apperr.BadRequest("Kategori keluar tidak didukung untuk pencatatan otomatis.")
	}
	if r.Source.Type == "" || r.Source.Type == SourceManual {
		return ExitResult{}, apperr.BadRequest("Sumber transaksi wajib diisi.")
	}
	e, err := s.recordExit(ctx, r)
	if err != nil {
		return ExitResult{}, err
	}
	return ExitResult{ID: e.ID, Number: e.Number}, nil
}

// TransferEvent adalah mutasi yang dibuat modul Kandang (manual) dan harus tercermin pada ternak.
type TransferEvent struct {
	FarmID   string
	Date     time.Time
	Transfer Ref // id + nomor MUTASI-…
	Moves    []TransferMove
}

// ApplyTransfer memindahkan ternak sesuai mutasi buatan modul Kandang: lokasi + riwayat (tab Mutasi), isi blok,
// dan siklus karantina — pindah ke blok karantina membuka episode (source=transfer); keluar dari blok karantina
// menutup episode (status cleared, destination=other_pen) lewat logika yang sama dengan Akhiri Karantina.
// TransferMove.From diabaikan (dibaca dari ternak). Dipanggil dalam transaksi Kandang.
func (s *Service) ApplyTransfer(ctx context.Context, ev TransferEvent) error {
	deltas := blockMoves{}
	for _, m := range ev.Moves {
		l, err := s.loadLivestock(ctx, ev.FarmID, m.LivestockID, true)
		if err != nil {
			return err
		}
		if l.Status != StatusActive {
			return apperr.StateConflict("Ternak sudah keluar dari farm.")
		}
		from, to := l.Loc, m.To
		var toQ bool
		if to.BlockID != "" {
			b, err := s.ports.Places.Block(ctx, ev.FarmID, to.BlockID)
			if err != nil {
				return internal(err)
			}
			toQ = b != nil && b.IsQuarantine
		}
		if err := s.fillPlaces(ctx, ev.FarmID, &from); err != nil {
			return err
		}
		typ := "transfer_in"
		if from.Quarantine && !toQ {
			typ = "transfer_out"
		}
		if err := s.st.setLocation(ctx, l.ID, to, ev.Date); err != nil {
			return internal(err)
		}
		if err := s.st.addMovement(ctx, ev.FarmID, l.ID, typ, ev.Date, from, to, ev.Transfer); err != nil {
			return internal(err)
		}
		ep, err := s.st.activeQuarantineOf(ctx, l.ID, true)
		if err != nil {
			return internal(err)
		}
		switch {
		case ep != nil && !toQ:
			end := ev.Date
			if dayNum(end) < dayNum(ep.StartDate) {
				end = ep.StartDate
			}
			if err := s.st.closeQuarantine(ctx, ep.ID, QuarantineCleared, end, nil, "other_pen", ev.Transfer, ""); err != nil {
				return internal(err)
			}
			if err := s.st.setQuarantineFlag(ctx, l.ID, ""); err != nil {
				return internal(err)
			}
		case ep == nil && toQ:
			nq := &Quarantine{ID: id.New(), Livestock: LRef{ID: l.ID}, Source: "transfer", QuarantineLoc: to, OriginLoc: from, StartDate: ev.Date}
			if err := s.st.insertQuarantine(ctx, ev.FarmID, nq, ""); err != nil {
				return internal(err)
			}
			if err := s.st.setQuarantineFlag(ctx, l.ID, nq.ID); err != nil {
				return internal(err)
			}
		case ep != nil && toQ:
			if err := s.st.touchQuarantine(ctx, ep.ID, to.PenID, to.BlockID, "", Ref{}); err != nil {
				return internal(err)
			}
		}
		var w int64
		if l.LastWeightG != nil {
			w = *l.LastWeightG
		}
		deltas.add(from.BlockID, -1, -w)
		deltas.add(to.BlockID, 1, w)
	}
	if len(deltas) > 0 {
		if err := s.ports.Places.Adjust(ctx, ev.FarmID, deltas.list()); err != nil {
			return internal(err)
		}
	}
	return nil
}
