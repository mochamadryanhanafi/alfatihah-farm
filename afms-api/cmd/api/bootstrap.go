package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runBootstrap: `api bootstrap` — migrasi lalu buat farm + Super Admin + akun admin pertama dari variabel
// lingkungan. Kata sandi tidak pernah dicetak atau dicatat. Mengembalikan kode keluar proses.
func runBootstrap(cfg config.Config) int {
	in := app.BootstrapInput{
		FarmName:  os.Getenv("AFMS_BOOTSTRAP_FARM_NAME"),
		ShortName: os.Getenv("AFMS_BOOTSTRAP_FARM_SHORT_NAME"),
		AdminName: os.Getenv("AFMS_BOOTSTRAP_ADMIN_NAME"),
		Email:     os.Getenv("AFMS_BOOTSTRAP_ADMIN_EMAIL"),
		Password:  os.Getenv("AFMS_BOOTSTRAP_ADMIN_PASSWORD"),
	}
	// Opsional: satu akun per peran baku, mis. "farm_manager=a@x.id,abk=b@x.id,finance=c@x.id".
	accounts, err := app.ParseRoleAccounts(os.Getenv("AFMS_BOOTSTRAP_ROLE_ACCOUNTS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	in.Accounts = accounts
	// Periksa isian sebelum menyentuh basis data.
	if err := in.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	res, err := app.Bootstrap(ctx, a.DB, in)
	if err != nil {
		slog.Error("bootstrap gagal", "err", err)
		return 1
	}
	slog.Info("bootstrap selesai", "farm_dibuat", res.FarmCreated, "peran_dibuat", res.RoleCreated, "admin_dibuat", res.AdminCreated)
	if !res.AdminCreated {
		slog.Warn("akun dengan email itu sudah ada: kata sandi TIDAK diubah; keanggotaan Super Admin dipastikan aktif")
	}
	if len(res.NewAccounts) > 0 {
		// Kata sandi acak dicetak SEKALI ke layar (bukan ke log terstruktur) dan tidak bisa dibaca lagi dari basis data.
		fmt.Println("\n=== AKUN PERAN BARU — simpan sekarang, kata sandi tidak ditampilkan lagi ===")
		for _, a := range res.NewAccounts {
			fmt.Printf("%-13s  %s  %s\n", a.RoleCode, a.Email, a.Password)
		}
		fmt.Println("Ganti/atur ulang kata sandi lewat web (Pengaturan → Pengguna). Jangan bagikan lewat kanal terbuka.")
	}
	return 0
}
