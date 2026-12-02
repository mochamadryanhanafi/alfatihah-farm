// Package config membaca konfigurasi dari variabel lingkungan (tanpa berkas rahasia di repo).
package config

import (
	"os"
	"strings"
)

// Config adalah konfigurasi proses API.
type Config struct {
	Env           string // "dev" | "staging" | "prod"
	Addr          string // alamat dengar, mis. ":8080"
	DatabaseURL   string // postgres://… (WAJIB)
	AutoMigrate   bool   // terapkan migrasi saat start (AFMS_AUTO_MIGRATE; bawaan true pada env dev)
	MinAppVersion string // versi Android minimum; kosong = tidak diperiksa
	Maintenance   bool   // true = semua endpoint (kecuali health/meta) membalas 503

	// TrustedProxies: CIDR proxy yang boleh menyetel CF-Connecting-IP / X-Forwarded-For (AFMS_TRUSTED_PROXIES, dipisah koma).
	TrustedProxies []string
	// EdgeSecret: rahasia bersama dengan Worker web (AFMS_EDGE_SECRET); bila cocok, IP klien diambil dari X-Afms-Client-Ip.
	EdgeSecret string
}

// Load membaca variabel AFMS_*.
func Load() Config {
	// Bawaan "prod" (aman bila lupa diatur): mode dev menjalankan migrasi otomatis dan menyuntikkan data/akun contoh
	// ke basis data, sehingga HARUS dinyalakan eksplisit (AFMS_ENV=dev).
	env := get("AFMS_ENV", "prod")
	// AFMS_AUTO_MIGRATE=true|false menentukan; bila tidak diatur, migrasi otomatis hanya pada env dev
	// (produksi menjalankan `api migrate` secara eksplisit).
	autoMigrate := env == "dev"
	if v := strings.TrimSpace(os.Getenv("AFMS_AUTO_MIGRATE")); v != "" {
		autoMigrate = strings.EqualFold(v, "true") || v == "1"
	}
	return Config{
		Env:            env,
		Addr:           get("AFMS_ADDR", ":8080"),
		DatabaseURL:    os.Getenv("AFMS_DATABASE_URL"),
		AutoMigrate:    autoMigrate,
		MinAppVersion:  os.Getenv("AFMS_MIN_APP_VERSION"),
		Maintenance:    strings.EqualFold(os.Getenv("AFMS_MAINTENANCE"), "true"),
		TrustedProxies: splitCSV(os.Getenv("AFMS_TRUSTED_PROXIES")),
		EdgeSecret:     os.Getenv("AFMS_EDGE_SECRET"),
	}
}

// IsDev melaporkan apakah data contoh di memori boleh dipakai.
func (c Config) IsDev() bool { return c.Env == "dev" }

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envBool(key string, def bool) bool {
	switch strings.ToLower(os.Getenv(key)) {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	}
	return def
}
