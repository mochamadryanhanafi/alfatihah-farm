package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealFeed: `api import-real-feed [--commit]` — pembelian & pemakaian pakan historis dari
// data-real/staging/feed-purchases.csv + feed-usage.csv. Bawaan PRATINJAU (semua dijalankan lalu dibatalkan,
// jadi angkanya sama dengan commit). Wajib: AFMS_IMPORT_FARM_ID, AFMS_IMPORT_ACTOR_EMAIL (akun aktif farm itu,
// dicatat sebagai PIC/petugas). "--commit" + AFMS_CONFIRM_IMPORT_REAL=yes baru menulis. Aman diulang.
func runImportRealFeed(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	actor := os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi (id farm tujuan + email akun yang dicatat sebagai PIC).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-feed --commit menulis data nyata ke farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	pc := envOr("AFMS_IMPORT_FEED_PURCHASES_CSV", "data-real/staging/feed-purchases.csv")
	uc := envOr("AFMS_IMPORT_FEED_USAGE_CSV", "data-real/staging/feed-usage.csv")
	purchases, err := app.ParseImportRealFeedPurchasesCSV(pc)
	if err != nil {
		slog.Error("gagal membaca CSV pembelian pakan", "path", pc, "err", err)
		return 1
	}
	usage, err := app.ParseImportRealFeedUsageCSV(uc)
	if err != nil {
		slog.Error("gagal membaca CSV pemakaian pakan", "path", uc, "err", err)
		return 1
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.ImportRealFeed(ctx, a.DB, farmID, actor, purchases, usage, commit)
	if err != nil {
		slog.Error("import-real-feed gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-feed — %s ===\n", mode)
	fmt.Printf("Pembelian: %d baris CSV · ditulis %d · sudah ada %d · total Rp %d\n", rep.PurchasesTotal, rep.PurchasesWritten, rep.PurchasesExisting, rep.PurchaseAmount)
	for _, m := range rep.Months {
		fmt.Printf("  %s : Rp %d\n", m, rep.PurchaseAmountByMonth[m])
	}
	fmt.Printf("Pemakaian: %d baris CSV · ditulis %d · sudah ada %d\n", rep.UsageTotal, rep.FeedingsWritten, rep.FeedingsExisting)
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	if rep.CategoryCreated != "" {
		fmt.Println("Kategori baru:", rep.CategoryCreated)
	}
	list("Item baru", rep.ItemsCreated)
	list("Supplier baru", rep.SuppliersCreated)
	list("Kandang tidak ditemukan (pembelian ditulis tanpa kandang)", rep.PenMissing)
	list("Saldo awal (nilai Rp 0)", rep.Openings)
	list("Koreksi tambahan (nilai Rp 0)", rep.TopUps)
	list("Dilewati", rep.Skipped)
	fmt.Printf("Catatan yang SUDAH ada di aplikasi (bukan impor ini) — periksa kemungkinan dobel:\n  pembelian per bulan %v\n  pemberian pakan per bulan %v\n",
		rep.ExistingManualPurchases, rep.ExistingManualFeedings)
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk menulis.")
	}
	return 0
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
