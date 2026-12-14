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

// runPurgeDemo: `api purge-demo [--commit]` — menghapus farm "Farm Contoh" (hasil `seed-demo`) beserta seluruh
// datanya dan akun pemilik data contoh (@afms.test, nonaktif). Tanpa --commit hanya menampilkan jumlah yang akan
// dihapus. --commit wajib disertai AFMS_CONFIRM_PURGE_DEMO=yes. Farm asli tidak disentuh.
func runPurgeDemo(cfg config.Config) int {
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_PURGE_DEMO") != "yes" {
		fmt.Fprintln(os.Stderr, "purge-demo --commit MENGHAPUS Farm Contoh beserta seluruh datanya (tidak bisa dibatalkan tanpa backup).\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_PURGE_DEMO=yes bila laporan dry-run sudah diperiksa.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()

	rep, err := app.PurgeDemoFarm(ctx, a.DB, commit)
	if err != nil {
		slog.Error("purge-demo gagal (tidak ada yang dihapus)", "err", err)
		return 1
	}
	mode := "DRY-RUN (belum menghapus apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah dihapus)"
	}
	fmt.Printf("=== purge-demo — %s ===\n", mode)
	if !rep.FarmFound {
		fmt.Println("Farm Contoh tidak ditemukan — tidak ada yang perlu dihapus.")
		return 0
	}
	names := make([]string, 0, len(rep.Rows))
	for t := range rep.Rows {
		names = append(names, t)
	}
	sort.Strings(names)
	for _, t := range names {
		fmt.Printf("  %-36s %d\n", t, rep.Rows[t])
	}
	fmt.Printf("Total baris Farm Contoh : %d\n", rep.TotalRows)
	fmt.Printf("Akses pengguna (anggota): %d\n", rep.Members)
	fmt.Printf("Akun contoh @afms.test  : %d\n", rep.DemoUsers)
	if len(rep.KeptUsers) > 0 {
		fmt.Printf("Akun contoh dibiarkan (masih dirujuk data lain): %v\n", rep.KeptUsers)
	}
	if !rep.Committed {
		fmt.Println("\nUntuk menghapus: AFMS_CONFIRM_PURGE_DEMO=yes … purge-demo --commit")
	}
	return 0
}
