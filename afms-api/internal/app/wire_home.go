package app

import (
	"context"

	"afms-api/internal/modules/home"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "home" (agregat baca-saja lintas domain). Rute: GET /v1/home, GET /v1/search,
// GET /v1/scan/resolve, dan GET /v1/lookups/{name} (kerangka lookup umum; rute lookup spesifik milik domain
// didahulukan ServeMux — nama yang tak terdaftar di umum.DefaultLookups dijawab 404).
func registerHome(w wireDeps) {
	svc := home.NewService(home.Deps{
		DB: w.DB,
		// Jumlah notifikasi belum dibaca dihitung paket umum (home tidak boleh mengimpornya). registerUmum berjalan
		// lebih dulu; pembacaan Default() ditunda ke saat permintaan.
		UnreadCount: func(ctx context.Context, p *auth.Principal) (int, error) {
			if u := umum.Default(); u != nil {
				return u.UnreadCount(ctx, p)
			}
			return 0, nil
		},
	})
	home.NewHandler(svc).Register(w.Handle)
	w.Handle("GET", "/v1/lookups/{name}", umum.DefaultLookups.Handler())
}

// seedHome: modul ini hanya membaca tabel domain lain; data dev berasal dari seed modul pemilik. Tanpa seed sendiri.
func seedHome(ctx context.Context, d *db.DB) error { return nil }
