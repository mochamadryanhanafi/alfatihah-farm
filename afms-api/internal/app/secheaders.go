package app

import (
	"net/http"
	"strings"
)

// securityHeaders menambahkan header keamanan baku pada SETIAP respons (API dan penyaji berkas):
//   - X-Content-Type-Options: nosniff — berkas unggahan pengguna tidak boleh ditebak tipenya oleh peramban.
//   - Referrer-Policy: no-referrer.
//   - Untuk rute /v1 (JSON): Cache-Control: no-store (data terautentikasi tidak boleh tersimpan di cache bersama atau
//     peramban; handler yang menyetel Cache-Control sendiri, mis. ETag katalog, menimpanya), X-Frame-Options: DENY dan
//     CSP frame-ancestors 'none'. Penyaji berkas (/files/, /dokumen-files/) tidak diberi aturan bingkai karena web
//     dapat menyematkan pratinjau PDF.
//   - Strict-Transport-Security hanya bila permintaan datang lewat HTTPS (langsung atau dari proxy yang menandainya).
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/v1" {
			h.Set("Cache-Control", "no-store")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", "frame-ancestors 'none'")
		}
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}
