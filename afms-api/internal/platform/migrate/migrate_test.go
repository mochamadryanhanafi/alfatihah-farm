package migrate_test

import (
	"context"
	"testing"

	"afms-api/internal/platform/migrate"
	"afms-api/internal/testdb"
	"afms-api/migrations"
)

func TestMigrasiBerjalanDanIdempoten(t *testing.T) {
	d := testdb.New(t) // sudah menerapkan semua migrasi sekali
	ctx := context.Background()

	again, err := migrate.Apply(ctx, d, migrations.FS)
	if err != nil {
		t.Fatalf("penerapan kedua gagal: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("migrasi yang sudah diterapkan tidak boleh dijalankan ulang, dapat %v", again)
	}

	var n int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = ANY($1)`,
		[]string{"farms", "users", "roles", "sessions", "session_refresh_history", "idempotency_keys", "document_sequences", "accounting_periods", "audit_log", "expenses"}).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 10 {
		t.Fatalf("tabel inti mau 10, dapat %d", n)
	}
}
