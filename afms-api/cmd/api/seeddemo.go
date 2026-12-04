package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runSeedDemo: `api seed-demo` — memuat data contoh ke basis data yang SUDAH BERISI (produksi) sebagai farm terpisah
// "Farm Contoh". Harus dikonfirmasi dengan AFMS_CONFIRM_SEED_DEMO=yes. Tidak menyentuh farm asli dan tidak membuat akun
// contoh yang bisa login; pengguna yang sudah ada otomatis menjadi anggota Farm Contoh.
func runSeedDemo(cfg config.Config) int {
	if os.Getenv("AFMS_CONFIRM_SEED_DEMO") != "yes" {
		fmt.Fprintln(os.Stderr, "seed-demo memasukkan data fiktif ke basis data ini sebagai farm terpisah \"Farm Contoh\".\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_SEED_DEMO=yes bila Anda yakin.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	res, err := app.SeedDemoIntoExisting(ctx, a.DB)
	if err != nil {
		slog.Error("seed-demo gagal", "err", err)
		return 1
	}
	slog.Info("seed-demo selesai", "farm_contoh_dibuat", res.FarmCreated, "peran_dibuat", res.RolesCreated,
		"pengguna_nyata", res.RealUsersSeen, "diberi_akses", res.GrantedUsers)
	if res.RealUsersSeen == 0 {
		slog.Warn("belum ada pengguna nyata: jalankan `bootstrap` dulu agar ada akun yang dapat membuka Farm Contoh")
	}
	return 0
}
