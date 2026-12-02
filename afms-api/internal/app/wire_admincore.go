package app

import (
	"context"
	"net/http"
	"os"
	"strings"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/platform/clientip"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "admincore" (Pengaturan, User & akun, Role & Hak Akses, Audit Trail).
//
// Port yang dirakit koordinator saat integrasi (nil/bawaan = perilaku mandiri, lihat admincore.Options):
//   - adminCoreEmployees: Data ABK (employees.user_id) — bawaan UnavailableEmployees (operasi ABK → 501)
//   - adminCoreStats:     jumlah baris domain lain + notifikasi terakhir (Informasi Sistem)
//   - adminCoreRegistry:  pemeriksaan nomor dokumen yang sudah terbit (tabrakan penomoran)
//   - adminCoreSigner:    penanda tangan URL berkas (logo, tanda tangan)
//   - adminCoreMailer:    saluran undangan (email/WhatsApp); nil → undangan manual + setup_url
//
// Variabel lingkungan: AFMS_WEB_BASE_URL (awalan setup_url undangan), AFMS_MAINTENANCE_NOTES (dipisah ";").
var (
	adminCoreEmployees admincore.EmployeeDirectory
	adminCoreStats     admincore.DomainStats
	adminCoreRegistry  admincore.NumberRegistry
	adminCoreSigner    admincore.URLSigner
	adminCoreMailer    admincore.InvitationSender
)

func registerAdminCore(w wireDeps) {
	cfg := config.Load()
	var ip func(*http.Request) string
	if res, err := clientip.New(cfg.TrustedProxies, cfg.EdgeSecret); err == nil {
		ip = res.IP
	}
	var notes []string
	for _, n := range strings.Split(os.Getenv("AFMS_MAINTENANCE_NOTES"), ";") {
		if n = strings.TrimSpace(n); n != "" {
			notes = append(notes, n)
		}
	}
	m := admincore.New(admincore.Options{
		DB: w.DB, Employees: adminCoreEmployees, Stats: adminCoreStats, Registry: adminCoreRegistry,
		Signer: adminCoreSigner, Mailer: adminCoreMailer, ClientIP: ip,
		// AFMS_WEB_BASE_URL didahulukan; AFMS_WEB_URL (nama yang sama dipakai modul umum) sebagai cadangan agar
		// setup_url undangan tidak relatif bila hanya salah satunya yang diatur.
		SetupBaseURL: firstEnv("AFMS_WEB_BASE_URL", "AFMS_WEB_URL"), Environment: cfg.Env, MaintenanceNotes: notes,
	})
	m.Register(w.Handle)
}

// seedAdminCore melengkapi peran contoh (deskripsi, tampilan beranda, bawaan) dan izin tambahan sesuai
// docs/endpoints/07-web-admin.md §3 (matriks peran = ASUMSI, WA-1), serta pengaturan Umum contoh.
func seedAdminCore(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	roles := []struct{ code, desc, variant string }{
		{"super_admin", "Akses penuh ke seluruh fitur dan pengaturan.", "super_admin"},
		{"farm_manager", "Operasional kandang, tim, dan pemotongan.", "manager"},
		{"abk", "Operasional lapangan tanpa nilai rupiah.", "staff"},
		{"finance", "Penjualan dan keuangan penuh.", "finance"},
	}
	for _, r := range roles {
		if _, err := q.Exec(ctx, `UPDATE roles SET is_builtin = true, home_variant = $2, description = coalesce(description, $3) WHERE code = $1`, r.code, r.variant, r.desc); err != nil {
			return err
		}
	}
	extra := map[string][]string{
		"farm_manager": {"trace.view", "import.manage", "export.run", "label.print"},
		"finance":      {"settings.view", "period.view", "period.adjust", "trace.view", "export.run"},
	}
	for code, perms := range extra {
		for _, p := range perms {
			if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) SELECT id, $2 FROM roles WHERE code = $1 ON CONFLICT DO NOTHING`, code, p); err != nil {
				return err
			}
		}
	}
	_, err := q.Exec(ctx, `INSERT INTO farm_settings (farm_id, key, value, version) VALUES ($1, 'general',
		jsonb_build_object('company', jsonb_build_object('name', 'Alfatihah Farm Boyolali', 'address', 'Boyolali, Jawa Tengah')), 1)
		ON CONFLICT (farm_id, key) DO NOTHING`, DevFarmID)
	return err
}

// firstEnv mengembalikan nilai variabel lingkungan pertama yang tidak kosong (tanpa garis miring akhir).
func firstEnv(names ...string) string {
	for _, n := range names {
		if v := strings.TrimRight(strings.TrimSpace(os.Getenv(n)), "/"); v != "" {
			return v
		}
	}
	return ""
}
