package app

import (
	"context"

	"afms-api/internal/modules/dashboard"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "dashboard" (agregat baca-saja): GET /v1/dashboard, /v1/dashboard/trends,
// /v1/scan/identify, /v1/traces/{type}/{id}. Tidak ada tabel sendiri (tanpa migrasi) dan tidak ada seed:
// semua dihitung dari data domain lain.
func registerDashboard(w wireDeps) {
	dashboard.NewHandler(dashboard.NewService(w.DB, nil)).Register(w.Handle)
}

func seedDashboard(ctx context.Context, d *db.DB) error { return nil }
