package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sort"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runFixQuarantineExited: `api fix-quarantine-exited [--commit]` — menutup karantina berstatus aktif milik ternak
// yang sudah keluar (mati/terjual/dipotong) di farm AFMS_IMPORT_FARM_ID, seperti alur keluar di aplikasi. Tanpa
// --commit hanya menampilkan jumlah. --commit wajib disertai AFMS_CONFIRM_FIX_QUARANTINE=yes.
func runFixQuarantineExited(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm produksi tujuan.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_FIX_QUARANTINE") != "yes" {
		fmt.Fprintln(os.Stderr, "fix-quarantine-exited --commit mengubah status karantina di farm produksi.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_FIX_QUARANTINE=yes bila laporan dry-run sudah diperiksa.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()

	rep, err := app.CloseExitedQuarantines(ctx, a.DB, farmID, commit)
	if err != nil {
		slog.Error("fix-quarantine-exited gagal (tidak ada yang diubah)", "err", err)
		return 1
	}
	mode := "DRY-RUN (belum mengubah apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah diubah)"
	}
	fmt.Printf("=== fix-quarantine-exited — %s ===\n", mode)
	statuses := make([]string, 0, len(rep.ByStatus))
	for s := range rep.ByStatus {
		statuses = append(statuses, s)
	}
	sort.Strings(statuses)
	fmt.Println("Karantina aktif milik ternak yang sudah tidak aktif, per status ternak:")
	for _, s := range statuses {
		fmt.Printf("  %-14s %d\n", s, rep.ByStatus[s])
	}
	fmt.Printf("Ditutup sebagai 'dead'    : %d\n", rep.ToDead)
	fmt.Printf("Ditutup sebagai 'cleared' : %d\n", rep.ToCleared)
	fmt.Printf("Dilewati (tanpa catatan keluar): %d\n", rep.SkippedNoExit)
	if !rep.Committed {
		fmt.Println("\nUntuk menerapkan: AFMS_CONFIRM_FIX_QUARANTINE=yes … fix-quarantine-exited --commit")
	}
	return 0
}
