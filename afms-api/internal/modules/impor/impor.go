// Package impor melayani Impor Excel/CSV (docs/endpoints/07-web-admin.md §6.11) dan Aksi Massal ternak (§6.10).
//
// Modul ini bertipe ORKESTRATOR TULIS LINTAS DOMAIN: ia memanggil API publik service domain lain (ternak,
// kandang, masterdata) sehingga semua aturan bisnis domain itu (validasi, nomor dokumen, audit, penguncian periode,
// efek samping) tetap berlaku, dan tidak menulis langsung ke tabel domain lain kecuali dua aksi massal yang tak
// punya fungsi service (kondisi & mitra; lihat bulk.go).
//
// Cara kerja impor: pratinjau/validasi dan commit memakai SATU jalur kode — tiap baris diterjemahkan menjadi input
// service domain, lalu dijalankan di dalam SAVEPOINT pada transaksi permintaan.
//   - validasi: seluruh baris dijalankan (efek kumulatif, mis. kapasitas blok & eartag kembar di berkas), lalu semuanya
//     di-ROLLBACK ke savepoint luar → server tidak menulis apa pun (kontrak "Server tidak menulis apa pun").
//   - commit: baris valid dijalankan tanpa rollback; bila satu baris gagal → rollback savepoint luar (semua atau tak
//     ada) dan impor ditandai `failed` dengan nama baris pertama yang bermasalah.
//
// Seluruh proses sinkron di dalam permintaan (status `validating`/`committing` tak pernah terlihat klien).
package impor

import (
	"context"
	"errors"
	"time"
)

// Nilai enum import_resource.
const (
	ResIntakes   = "livestock_intakes"
	ResWeighings = "weighings"
	ResMaster    = "master_data"
)

// Nilai enum import_status.
const (
	StValidating = "validating"
	StValidated  = "validated"
	StFailed     = "failed"
	StCommitting = "committing"
	StCommitted  = "committed"
	StCancelled  = "cancelled"
	StExpired    = "expired"
)

// Nilai enum import_row_status.
const (
	RowValid   = "valid"
	RowWarning = "warning"
	RowError   = "error"
)

// Izin.
const (
	PermImport      = "import.manage"
	PermLivestock   = "livestock.manage"
	PermWeighing    = "weighing.manage"
	PermMaster      = "master.manage"
	PermFinanceView = "finance.view"
)

// Batas.
const (
	MaxRows      = 5000
	MaxFileBytes = 5 << 20
	// ValidatedTTL: impor `validated` kedaluwarsa setelah 72 jam (⚠ kontrak).
	ValidatedTTL = 72 * time.Hour
	// CommittedRowRetention: baris disimpan 30 hari setelah `committed` (⚠ kontrak); dipakai PurgeExpired.
	CommittedRowRetention = 30 * 24 * time.Hour
)

// Kode galat tingkat berkas (Import.error.code).
const (
	CodeFileUnreadable = "file_unreadable"
	CodeFileEmpty      = "file_empty"
	CodeTooManyRows    = "too_many_rows"
	CodeColumnsMissing = "columns_missing"
	CodeCommitConflict = "commit_failed"
)

// ErrUploadNotFound: unggahan tidak ada / bukan milik pengguna / tujuan bukan import_file / sudah dipakai.
var ErrUploadNotFound = errors.New("impor: unggahan tidak ditemukan")

// ErrUploadTooLarge: unggahan melebihi 5 MB.
var ErrUploadTooLarge = errors.New("impor: unggahan terlalu besar")

// Files adalah port penyimpanan berkas (dirakit di internal/app/wire_impor.go dari modul umum & admintools).
type Files interface {
	// TakeUpload mengklaim unggahan purpose=import_file milik (farm, pengguna) — sekali pakai — dan mengembalikan
	// isinya. ErrUploadNotFound / ErrUploadTooLarge. Dipanggil di transaksi permintaan.
	TakeUpload(ctx context.Context, farmID, userID, uploadID string) ([]byte, error)
	// ReleaseUpload melepas berkas yang sudah diurai ke penyapu unggahan (dihapus berkala) — "berkas unggahan dihapus".
	ReleaseUpload(ctx context.Context, farmID, uploadID string) error
	// StoreDownload menyimpan berkas unduhan (template) dan mengembalikan URL bertanda tangan (<= 5 menit).
	StoreDownload(ctx context.Context, farmID, userID, filename, contentType string, data []byte) (url string, expires time.Time, err error)
}

// fieldErr adalah satu galat/peringatan baris.
type fieldErr struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// warn adalah peringatan baris (tidak menggagalkan).
type warn struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
