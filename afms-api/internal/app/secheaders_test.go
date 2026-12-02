package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Pengenal tingkat-paket berawalan `sech`.

func sechDo(t *testing.T, h http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSechHeaderKeamanan(t *testing.T) {
	h := newHarness(t)
	handler := h.app.Handler()

	// Rute /v1 (JSON): lengkap, termasuk pada galat 401.
	for _, path := range []string{"/v1/health", "/v1/livestock"} {
		rec := sechDo(t, handler, path, nil)
		for k, want := range map[string]string{
			"X-Content-Type-Options":  "nosniff",
			"Referrer-Policy":         "no-referrer",
			"Cache-Control":           "no-store",
			"X-Frame-Options":         "DENY",
			"Content-Security-Policy": "frame-ancestors 'none'",
		} {
			if got := rec.Header().Get(k); got != want {
				t.Errorf("%s %s: %q, mau %q (status %d)", path, k, got, want, rec.Code)
			}
		}
	}

	// HSTS hanya untuk HTTPS (langsung atau ditandai proxy).
	if got := sechDo(t, handler, "/v1/health", nil).Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS tidak boleh ada pada HTTP biasa: %q", got)
	}
	if got := sechDo(t, handler, "/v1/health", map[string]string{"X-Forwarded-Proto": "https"}).Header().Get("Strict-Transport-Security"); got == "" {
		t.Error("HSTS harus ada bila proxy menandai https")
	}

	// Penyaji berkas (di luar /v1): nosniff ada, aturan bingkai/cache-no-store JSON tidak dipaksakan (pratinjau PDF di web).
	rec := sechDo(t, handler, "/files/tidak-ada", nil)
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("penyaji berkas harus nosniff: %v", rec.Header())
	}
	if rec.Header().Get("X-Frame-Options") != "" || rec.Header().Get("Content-Security-Policy") != "" {
		t.Errorf("penyaji berkas tidak boleh melarang pembingkaian: %v", rec.Header())
	}
}

// ID yang bukan UUID harus 404 (bukan 500 dari konversi tipe PostgreSQL) pada rute biaya; ditemukan matriks keamanan.
func TestSechIDBukanUUIDBiaya(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	for _, id := range []string{"x", "not-a-uuid", "1%27%20OR%201=1--", "00000000-0000-0000-0000-00000000000g"} {
		if r := h.do("GET", "/v1/expenses/"+id, fin, nil, nil); r.Status != 404 {
			t.Errorf("GET /v1/expenses/%s mau 404, dapat %d", id, r.Status)
		}
		if r := h.do("PATCH", "/v1/expenses/"+id, fin, map[string]any{"version": 1, "amount": 1000}, nil); r.Status >= 500 {
			t.Errorf("PATCH /v1/expenses/%s tidak boleh 5xx, dapat %d", id, r.Status)
		}
	}
}
