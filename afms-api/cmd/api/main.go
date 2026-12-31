// Command api menjalankan server HTTP AFMS.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg := config.Load()
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	// Subperintah salah ketik dulu diam-diam menjalankan server kedua (beserta pekerja latar
	// admintools) — sekarang berhenti dengan galat.
	switch cmd {
	case "", "serve", "migrate", "bootstrap", "seed-demo", "import-real-livestock", "import-real-sales",
		"import-real-mortality", "import-real-weighings", "import-real-transfers", "import-real-health",
		"purge-demo", "backfill-revenue", "import-real-feed", "import-real-births", "import-real-slaughter", "import-real-blocks", "import-real-relocate",
		"fix-quarantine-exited", "seed-masters", "import-real-masters", "import-real-place", "fix-receipts":
	default:
		fmt.Fprintf(os.Stderr, "subperintah tidak dikenal: %q\n", cmd)
		os.Exit(2)
	}
	if cmd == "migrate" || cmd == "bootstrap" || cmd == "seed-demo" || cmd == "import-real-livestock" || cmd == "import-real-sales" || cmd == "import-real-mortality" || cmd == "import-real-weighings" || cmd == "import-real-transfers" || cmd == "import-real-health" || cmd == "purge-demo" || cmd == "backfill-revenue" || cmd == "import-real-feed" || cmd == "import-real-births" || cmd == "import-real-slaughter" || cmd == "import-real-blocks" || cmd == "import-real-relocate" || cmd == "fix-quarantine-exited" || cmd == "seed-masters" || cmd == "import-real-masters" || cmd == "import-real-place" || cmd == "fix-receipts" {
		cfg.AutoMigrate = true
	}
	if cmd == "bootstrap" {
		os.Exit(runBootstrap(cfg))
	}
	if cmd == "seed-demo" {
		os.Exit(runSeedDemo(cfg))
	}
	if cmd == "import-real-livestock" {
		os.Exit(runImportRealLivestock(cfg))
	}
	if cmd == "import-real-sales" {
		os.Exit(runImportRealSales(cfg))
	}
	if cmd == "import-real-mortality" {
		os.Exit(runImportRealMortality(cfg))
	}
	if cmd == "import-real-weighings" {
		os.Exit(runImportRealWeighings(cfg))
	}
	if cmd == "import-real-transfers" {
		os.Exit(runImportRealTransfers(cfg))
	}
	if cmd == "purge-demo" {
		os.Exit(runPurgeDemo(cfg))
	}
	if cmd == "fix-quarantine-exited" {
		os.Exit(runFixQuarantineExited(cfg))
	}
	if cmd == "import-real-feed" {
		os.Exit(runImportRealFeed(cfg))
	}
	if cmd == "backfill-revenue" {
		os.Exit(runBackfillRevenue(cfg))
	}
	if cmd == "import-real-relocate" {
		os.Exit(runImportRealRelocate(cfg))
	}
	if cmd == "import-real-blocks" {
		os.Exit(runImportRealBlocks(cfg))
	}
	if cmd == "import-real-births" {
		os.Exit(runImportRealBirths(cfg))
	}
	if cmd == "import-real-slaughter" {
		os.Exit(runImportRealSlaughter(cfg))
	}
	if cmd == "import-real-health" {
		os.Exit(runImportRealHealth(cfg))
	}
	if cmd == "seed-masters" {
		os.Exit(runSeedMasters(cfg))
	}
	if cmd == "import-real-place" {
		os.Exit(runImportRealPlace(cfg))
	}
	if cmd == "import-real-masters" {
		os.Exit(runImportRealMasters(cfg))
	}
	if cmd == "fix-receipts" {
		os.Exit(runFixReceipts(cfg))
	}
	for _, w := range productionWarnings(cfg, os.Getenv) {
		slog.Warn("konfigurasi produksi berisiko", "peringatan", w)
	}
	a, err := app.New(context.Background(), cfg, os.Getenv("AFMS_DEV_PASSWORD"))
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		os.Exit(1)
	}
	defer a.Close()
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		slog.Info("migrasi selesai")
		return
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Pekerja latar belakang admintools (ekspor/job besar, pembersihan berkas kedaluwarsa).
	stopWorker := app.StartAdminToolsWorker(ctx)
	defer stopWorker()
	// Backup harian + tombol Backup Sekarang (aktif bila AFMS_BACKUP_DIR diisi).
	stopBackup := app.StartBackupWorker(ctx, a.DB)
	defer stopBackup()
	// Antrean email (tidak mengirim apa pun sebelum email diatur di web).
	stopEmail := app.StartEmailWorker(ctx, a.DB)
	defer stopEmail()

	go func() {
		slog.Info("AFMS API berjalan", "addr", cfg.Addr, "env", cfg.Env,
			"endpoint_didesain", a.Designed, "endpoint_diimplementasikan", a.Implemented)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server berhenti", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown tidak bersih", "err", err)
	}
}
