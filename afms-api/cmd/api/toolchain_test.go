package main

import (
	"os"
	"regexp"
	"testing"
)

// Versi Go di go.mod, Dockerfile, dan docker-compose.yml harus sama (major.minor). Build lokal memakai toolchain
// terbaru dan selalu lolos, sehingga `go get`/`go mod tidy` yang menaikkan direktif `go` di go.mod baru ketahuan saat
// `docker compose build` ("go.mod requires go >= X"). Uji ini menangkapnya lebih awal.

func goMinor(t *testing.T, path, pattern string) (string, bool) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	m := regexp.MustCompile(pattern).FindSubmatch(b)
	if m == nil {
		t.Fatalf("%s: pola %q tidak ditemukan", path, pattern)
	}
	return string(m[1]), true
}

func TestGoModSamaDenganDockerfile(t *testing.T) {
	mod, ok := goMinor(t, "../../go.mod", `(?m)^go (\d+\.\d+)`)
	if !ok {
		t.Fatal("go.mod tidak terbaca")
	}
	docker, ok := goMinor(t, "../../Dockerfile", `(?m)^FROM golang:(\d+\.\d+)`)
	if !ok {
		t.Skip("Dockerfile tidak ada pada pohon ini")
	}
	if mod != docker {
		t.Fatalf("go.mod meminta Go %s tetapi Dockerfile memakai golang:%s — samakan (build Docker gagal: \"go.mod requires go >= %s\")", mod, docker, mod)
	}
	// docker-compose.yml berada di akar proyek (di luar folder afms-api); lewati bila tidak ada.
	if compose, ok := goMinor(t, "../../../docker-compose.yml", `(?m)image: golang:(\d+\.\d+)`); ok && compose != mod {
		t.Fatalf("go.mod meminta Go %s tetapi layanan api-test di docker-compose.yml memakai golang:%s", mod, compose)
	}
}
