// Package migrations menyematkan berkas SQL migrasi ke biner API.
package migrations

import "embed"

// FS berisi semua berkas *.sql, diterapkan berurutan menurut nama (0001_…, 0100_…).
//
//go:embed *.sql
var FS embed.FS
