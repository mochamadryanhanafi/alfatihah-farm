// Package testdb menyediakan basis data PostgreSQL sementara untuk uji integrasi.
//
// Set AFMS_TEST_DATABASE_URL ke URL admin server uji, mis.
//
//	postgres://postgres@127.0.0.1:55432/postgres?sslmode=disable
//
// Tiap panggilan New membuat basis data baru (afms_t_<acak>), menerapkan semua migrasi, dan
// menghapusnya saat uji selesai. Tanpa variabel itu, uji dilewati (t.Skip), bukan gagal.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/migrate"
	"afms-api/migrations"
)

// EnvURL adalah nama variabel lingkungan URL admin.
const EnvURL = "AFMS_TEST_DATABASE_URL"

// New membuat basis data uji yang sudah bermigrasi dengan FK LINTAS DOMAIN (migrasi 0900) DILEPAS: uji per modul
// dirancang terisolasi dan memakai ID rujukan ke domain lain tanpa membuat barisnya. Uji alur lintas domain
// memakai NewIntegration (FK utuh).
func New(t testing.TB) *db.DB {
	t.Helper()
	return newDB(t, false)
}

// NewIntegration seperti New tetapi mempertahankan seluruh FK lintas domain (skema produksi persis).
func NewIntegration(t testing.TB) *db.DB {
	t.Helper()
	return newDB(t, true)
}

// Hanya constraint bersufiks _xfk (migrasi 0900); FK dalam-domain milik modul tetap utuh.
const dropCrossDomainFKs = `DO $$ DECLARE r record; BEGIN
	FOR r IN SELECT conrelid::regclass AS tbl, conname FROM pg_constraint WHERE contype = 'f' AND conname LIKE '%\_xfk' ESCAPE '\' LOOP
		EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', r.tbl, r.conname);
	END LOOP;
END $$`

func newDB(t testing.TB, keepFKs bool) *db.DB {
	t.Helper()
	auth.UseFastHashingForTests() // login PBKDF2 600.000 iterasi membuat uji berjam-jam; hash tetap diverifikasi normal
	admin := os.Getenv(EnvURL)
	if admin == "" {
		t.Skipf("%s belum diatur; uji integrasi PostgreSQL dilewati", EnvURL)
	}
	ctx := context.Background()

	root, err := db.Open(ctx, admin)
	if err != nil {
		t.Fatalf("testdb: tidak bisa terhubung ke server uji: %v", err)
	}
	var b [6]byte
	_, _ = rand.Read(b[:])
	name := "afms_t_" + hex.EncodeToString(b[:])
	if _, err := root.Pool().Exec(ctx, `CREATE DATABASE `+name); err != nil {
		root.Close()
		t.Fatalf("testdb: gagal membuat basis data uji: %v", err)
	}

	u, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("testdb: %v", err)
	}
	u.Path = "/" + name
	d, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatalf("testdb: %v", err)
	}
	if _, err := migrate.Apply(ctx, d, migrations.FS); err != nil {
		d.Close()
		t.Fatalf("testdb: migrasi gagal: %v", err)
	}

	if !keepFKs {
		if _, err := d.Pool().Exec(ctx, dropCrossDomainFKs); err != nil {
			d.Close()
			t.Fatalf("testdb: gagal melepas FK lintas domain: %v", err)
		}
	}

	t.Cleanup(func() {
		d.Close()
		c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = root.Pool().Exec(c, `DROP DATABASE IF EXISTS `+name+` WITH (FORCE)`)
		root.Close()
	})
	return d
}
