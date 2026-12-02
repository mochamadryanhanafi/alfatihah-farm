package main

import (
	"strings"

	"afms-api/internal/platform/config"
)

// productionWarnings memeriksa pengaturan yang aman untuk dev tetapi berisiko di produksi. Hanya peringatan (tidak
// menghentikan start): operator yang sengaja memakai nilai itu tetap bisa berjalan, tetapi tidak diam-diam.
func productionWarnings(cfg config.Config, env func(string) string) []string {
	if cfg.IsDev() {
		return nil
	}
	var w []string
	if strings.TrimSpace(env("AFMS_FILE_SIGNING_KEY")) == "" {
		w = append(w, "AFMS_FILE_SIGNING_KEY kosong: kunci URL unduhan acak per proses — URL berkas yang sudah terbit batal tiap restart dan tidak sah antar-replika")
	}
	if strings.TrimSpace(env("AFMS_PUBLIC_BASE_URL")) == "" {
		w = append(w, "AFMS_PUBLIC_BASE_URL kosong: URL berkas bertanda tangan akan relatif dan tidak bisa dibuka klien")
	}
	if strings.TrimSpace(env("AFMS_DEV_PASSWORD")) != "" {
		w = append(w, "AFMS_DEV_PASSWORD terisi di luar mode dev: variabel ini hanya untuk dev dan sebaiknya dihapus")
	}
	if u := env("AFMS_DATABASE_URL"); strings.Contains(u, "sslmode=disable") {
		w = append(w, "AFMS_DATABASE_URL memakai sslmode=disable: koneksi basis data tidak terenkripsi")
	}
	if cfg.EdgeSecret == "" && len(cfg.TrustedProxies) == 0 {
		w = append(w, "AFMS_EDGE_SECRET dan AFMS_TRUSTED_PROXIES kosong: IP klien diambil dari koneksi langsung (di belakang proxy semua klien tampak satu IP sehingga pembatas laju login tidak efektif)")
	}
	return w
}
