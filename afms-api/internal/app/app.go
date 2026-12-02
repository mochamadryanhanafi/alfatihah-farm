// Package app merakit seluruh modul menjadi satu http.Handler (composition root).
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"afms-api/internal/modules/expense"
	"afms-api/internal/modules/identity"
	"afms-api/internal/platform/clientip"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/idem"
	"afms-api/internal/platform/migrate"
	"afms-api/migrations"
)

// App adalah aplikasi yang sudah dirakit.
type App struct {
	Router      *httpx.Router
	DB          *db.DB
	Designed    int // jumlah endpoint pada desain (docs/endpoints)
	Implemented int // jumlah endpoint yang sudah punya handler nyata
}

// Handler merakit handler server: seluruh API (/v1) ditambah penyaji berkas bertanda tangan yang BUKAN rute /v1:
//   - /files/uploads/   foto & bukti unggahan (UploadFileHandler)
//   - /files/           hasil ekspor & job (AdminToolsFileHandler)
//   - /dokumen-files/   PDF dokumen & label (DokumenFileHandler)
//
// ServeMux memilih pola terpanjang, sehingga /files/uploads/ menang atas /files/.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", a.Router)
	if UploadFileHandler != nil {
		mux.Handle("/files/uploads/", UploadFileHandler)
	}
	if AdminToolsFileHandler != nil {
		mux.Handle("/files/", AdminToolsFileHandler)
	}
	if DokumenFileHandler != nil {
		mux.Handle("/dokumen-files/", DokumenFileHandler)
	}
	return securityHeaders(mux)
}

// Close menutup koneksi basis data.
func (a *App) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}

var errNoDatabase = errors.New("app: AFMS_DATABASE_URL belum diatur (PostgreSQL wajib; jalankan ./afms.sh up atau set variabelnya)")

// New membuka PostgreSQL, menerapkan migrasi (bila AFMS_AUTO_MIGRATE), mengisi data dev, lalu merakit modul.
func New(ctx context.Context, cfg config.Config, devPassword string) (*App, error) {
	if cfg.DatabaseURL == "" {
		return nil, errNoDatabase
	}
	d, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a, err := NewWithDB(ctx, cfg, d, devPassword)
	if err != nil {
		d.Close()
		return nil, err
	}
	return a, nil
}

// NewWithDB merakit aplikasi di atas basis data yang sudah terbuka (dipakai uji).
func NewWithDB(ctx context.Context, cfg config.Config, d *db.DB, devPassword string) (*App, error) {
	if cfg.AutoMigrate {
		applied, err := migrate.Apply(ctx, d, migrations.FS)
		if err != nil {
			return nil, err
		}
		if len(applied) > 0 {
			slog.Info("migrasi diterapkan", "berkas", applied)
		}
	}
	if cfg.IsDev() {
		n, err := SeedDev(ctx, d, devPassword)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			slog.Warn("AFMS_DEV_PASSWORD kosong: tidak ada akun contoh baru, login memakai akun yang sudah ada")
		}
	}

	identitySvc := identity.NewService(identity.NewPostgres(d))
	router := httpx.NewRouter(httpx.Options{
		Auth:          MiscAPIAuthenticator(d, identitySvc), // token afms_pat_… (WA-7) lebih dulu; selain itu identity
		Idem:          idem.NewPostgres(d),
		Tx:            d.InTx,
		MinAppVersion: cfg.MinAppVersion,
		Maintenance:   func() bool { return cfg.Maintenance },
	})
	a := &App{Router: router, DB: d}

	// 1) Modul yang sudah diimplementasikan.
	router.Handle(httpx.Route{Method: "GET", Path: "/v1/health", Permission: httpx.PermPublic, Screen: "—", Handler: "system.Health"},
		func(w http.ResponseWriter, r *http.Request) error {
			if err := d.Pool().Ping(r.Context()); err != nil {
				return httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_unreachable"})
			}
			return httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})
	ipResolver, err := clientip.New(cfg.TrustedProxies, cfg.EdgeSecret)
	if err != nil {
		return nil, err
	}
	identity.NewHandler(identitySvc, ipResolver.IP).Register(router)
	expense.NewHandler(expense.NewService(expense.NewPostgres(d))).Register(router)
	registerAll(wireDeps{DB: d, router: router})

	// 2) Sisa endpoint pada desain didaftarkan sebagai stub 501, sehingga izin, lingkup farm,
	//    dan kewajiban Idempotency-Key sudah ditegakkan sebelum handlernya ditulis.
	for _, rt := range designedRoutes {
		router.Stub(rt)
	}

	for _, rt := range router.Routes() {
		a.Designed++
		if router.Implemented(rt) {
			a.Implemented++
		}
	}
	return a, nil
}
