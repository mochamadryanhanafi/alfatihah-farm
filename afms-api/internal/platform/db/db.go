// Package db membungkus pool PostgreSQL (pgx) dan transaksi per permintaan.
//
// Aturan pakai (semua modul):
//   - Repositori selalu memakai d.Q(ctx): di dalam transaksi permintaan ia menjadi transaksi itu,
//     di luar transaksi ia adalah pool.
//   - Router membuka satu transaksi untuk setiap permintaan bermutasi (POST/PATCH/PUT/DELETE);
//     galat apa pun (termasuk 4xx) membatalkan seluruh efeknya. Jangan memanggil Commit/Rollback sendiri.
//   - Penguncian: SELECT … FOR UPDATE pada baris induk (saldo stok, nomor dokumen, periode).
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier dipenuhi pgxpool.Pool dan pgx.Tx.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DB adalah pool koneksi dengan dukungan transaksi lewat context.
type DB struct {
	pool *pgxpool.Pool
}

type txKey struct{}

// Open membuka pool dan memastikan basis data terjangkau.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("db: URL basis data tidak valid: %w", err)
	}
	cfg.MaxConns = 20
	cfg.MaxConnLifetime = 30 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: gagal membuat pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: basis data tidak terjangkau: %w", err)
	}
	return &DB{pool: pool}, nil
}

// Close menutup pool.
func (d *DB) Close() { d.pool.Close() }

// Pool mengembalikan pool mentah (hanya untuk migrasi dan alat; kode modul memakai Q/InTx).
func (d *DB) Pool() *pgxpool.Pool { return d.pool }

// Q mengembalikan transaksi dari ctx bila ada, selain itu pool.
func (d *DB) Q(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return d.pool
}

// InTx menjalankan fn dalam satu transaksi (READ COMMITTED). Bila ctx sudah berada dalam transaksi,
// fn bergabung ke transaksi itu (tanpa savepoint). fn mengembalikan error → rollback.
func (d *DB) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return d.run(ctx, pgx.TxOptions{}, fn)
}

// InReadTx menjalankan fn dalam transaksi baca-saja REPEATABLE READ (snapshot konsisten untuk
// daftar + ringkasan). Bergabung bila sudah dalam transaksi.
func (d *DB) InReadTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return d.run(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (d *DB) run(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) (err error) {
	tx, err := d.pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("db: gagal memulai transaksi: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()
	if err = fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: gagal commit: %w", err)
	}
	return nil
}

// InTransaction melaporkan apakah ctx berada dalam transaksi.
func InTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(txKey{}).(pgx.Tx)
	return ok
}

// --- galat ----------------------------------------------------------------------

// Kode SQLSTATE yang dipakai aplikasi.
const (
	CodeUniqueViolation     = "23505"
	CodeForeignKeyViolation = "23503"
	CodeCheckViolation      = "23514"
	CodeSerializationFail   = "40001"
	CodeDeadlock            = "40P01"
)

// PgError mengembalikan galat PostgreSQL di balik err, atau nil.
func PgError(err error) *pgconn.PgError {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe
	}
	return nil
}

// IsUnique melaporkan pelanggaran keunikan; constraint kosong = constraint mana pun.
func IsUnique(err error, constraint string) bool {
	pe := PgError(err)
	return pe != nil && pe.Code == CodeUniqueViolation && (constraint == "" || pe.ConstraintName == constraint)
}

// IsForeignKey melaporkan pelanggaran kunci asing; constraint kosong = constraint mana pun.
func IsForeignKey(err error, constraint string) bool {
	pe := PgError(err)
	return pe != nil && pe.Code == CodeForeignKeyViolation && (constraint == "" || pe.ConstraintName == constraint)
}

// IsNoRows melaporkan pgx.ErrNoRows.
func IsNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// ErrNoRows diekspor agar repositori tak perlu mengimpor pgx langsung untuk perbandingan.
var ErrNoRows = pgx.ErrNoRows
