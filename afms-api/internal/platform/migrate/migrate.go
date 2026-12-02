// Package migrate menerapkan migrasi SQL bernomor ke PostgreSQL.
//
// Berkas: migrations/NNNN_nama.sql, urut menurut nama. Tiap berkas dijalankan dalam SATU transaksi
// (jangan menulis BEGIN/COMMIT di dalamnya) lalu dicatat di schema_migrations. Berkas yang sudah
// diterapkan tidak pernah dijalankan ulang dan TIDAK boleh diubah (tulis migrasi baru).
package migrate

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"afms-api/internal/platform/db"
)

// advisoryKey mencegah dua proses menerapkan migrasi bersamaan.
const advisoryKey = 7_346_201_901

// Apply menerapkan migrasi yang belum tercatat dan mengembalikan nama-namanya.
func Apply(ctx context.Context, d *db.DB, fsys fs.FS) ([]string, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)

	conn, err := d.Pool().Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryKey); err != nil {
		return nil, fmt.Errorf("migrate: kunci advisory: %w", err)
	}
	defer func() { _, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, advisoryKey) }()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	var applied []string
	for _, name := range names {
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, name).Scan(&exists); err != nil {
			return applied, fmt.Errorf("migrate: %w", err)
		}
		if exists {
			continue
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return applied, err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return applied, fmt.Errorf("migrate: %w", err)
		}
		// Tanpa argumen → protokol sederhana → boleh banyak pernyataan dalam satu berkas.
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migrate: %s gagal: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, strings.TrimSpace(name)); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migrate: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return applied, fmt.Errorf("migrate: %s commit: %w", name, err)
		}
		applied = append(applied, name)
	}
	return applied, nil
}
