package app

import (
	"fmt"
	"os"

	"afms-api/internal/modules/identity"
	"afms-api/internal/modules/umum"
)

// Dimiliki oleh agen modul "umum". Rute yang dipasang: PATCH /v1/me, POST /v1/me/password, GET /v1/web-links,
// GET /v1/meta, GET /v1/menu, notifikasi (4), POST /v1/uploads. Sisanya (home, search, scan, documents,
// lookups) tetap stub 501 sampai gelombang berikut (butuh data semua domain).
//
// Konfigurasi dari lingkungan (umum.SettingsFromEnv): AFMS_UPLOAD_DIR, AFMS_WEB_URL, AFMS_ANDROID_STORE_URL,
// AFMS_PRIVACY_URL, AFMS_SERVER_VERSION, AFMS_MIN_APP_VERSION, AFMS_LATEST_APP_VERSION, AFMS_MAINTENANCE,
// AFMS_MAINTENANCE_ENDS_AT.
func registerUmum(w wireDeps) {
	idSvc := identity.NewService(identity.NewPostgres(w.DB))
	svc, err := umum.NewService(umum.Deps{DB: w.DB, Settings: umum.SettingsFromEnv(), Auth: idSvc,
		Mailer: umumMailer, CodeKey: []byte(os.Getenv("AFMS_FILE_SIGNING_KEY"))})
	if err != nil {
		panic(fmt.Sprintf("app: modul umum: %v", err))
	}
	umum.SetDefault(svc)
	// PATCH /v1/me mengembalikan `Me` dengan bentuk yang sama dengan GET /v1/me (identity.Handler.GetMe).
	meRenderer := identity.NewHandler(idSvc, nil).GetMe
	umum.NewHandler(svc, meRenderer).Register(w.Handle)

	// Seam lookup: domain lain mendaftarkan penyedia lewat umum.RegisterLookup(name, provider); handler umum
	// umum.DefaultLookups.Handler() siap dipasang untuk GET /v1/lookups/{name} (sengaja belum didaftarkan: stub 501).
}
