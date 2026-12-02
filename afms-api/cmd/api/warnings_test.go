package main

import (
	"strings"
	"testing"

	"afms-api/internal/platform/config"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestProductionWarnings(t *testing.T) {
	// Dev: tidak ada peringatan sama sekali.
	if w := productionWarnings(config.Config{Env: "dev"}, envOf(nil)); len(w) != 0 {
		t.Fatalf("dev tanpa peringatan, dapat %v", w)
	}
	// Produksi tanpa pengaturan apa pun: semua peringatan relevan muncul.
	w := productionWarnings(config.Config{Env: "prod"}, envOf(map[string]string{"AFMS_DATABASE_URL": "postgres://u@h/db?sslmode=disable", "AFMS_DEV_PASSWORD": "x"}))
	joined := strings.Join(w, "\n")
	for _, want := range []string{"AFMS_FILE_SIGNING_KEY", "AFMS_PUBLIC_BASE_URL", "AFMS_DEV_PASSWORD", "sslmode=disable", "AFMS_EDGE_SECRET"} {
		if !strings.Contains(joined, want) {
			t.Errorf("peringatan %q tidak muncul: %v", want, w)
		}
	}
	// Produksi yang dikonfigurasi baik: bersih.
	ok := productionWarnings(config.Config{Env: "prod", EdgeSecret: "s"}, envOf(map[string]string{
		"AFMS_FILE_SIGNING_KEY": "k", "AFMS_PUBLIC_BASE_URL": "https://api.example.id", "AFMS_DATABASE_URL": "postgres://u@h/db?sslmode=require",
	}))
	if len(ok) != 0 {
		t.Fatalf("konfigurasi baik tidak boleh diperingatkan: %v", ok)
	}
}
