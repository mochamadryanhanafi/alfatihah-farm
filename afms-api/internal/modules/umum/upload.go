package umum

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Batas ukuran unggahan (docs/API-CONVENTIONS.md §9).
const (
	MaxImageBytes = 5 << 20
	MaxPDFBytes   = 10 << 20

	// uploadClaimWindow: unggahan harus dirujuk dalam jangka ini; lewat dari itu dihapus.
	uploadClaimWindow = 24 * time.Hour
)

// uploadPurposes: izin pengunggah dan jenis berkas per tujuan (§3.12).
var uploadPurposes = map[string]struct {
	perm     string
	pdf      bool
	sheet    bool // true = hanya .xlsx/.csv (impor), bukan gambar/PDF
	maxImage int  // batas gambar khusus tujuan ini (byte); 0 = MaxImageBytes
}{
	"task_proof":         {"task.manage", false, false, 0},
	"payment_proof":      {"payment.manage", true, false, 0},
	"livestock_document": {"livestock.manage", true, false, 0},
	"mortality_proof":    {"mortality.manage", false, false, 0},
	"employee_photo":     {"employee.manage", false, false, 0},
	"delivery_proof":     {"shipment.manage", false, false, 0},
	"import_file":        {"import.manage", false, true, 0},          // 07 §7: .xlsx/.csv ≤ 5 MB
	"company_logo":       {"settings.manage", false, false, 2 << 20}, // 07 §6.1.1: PNG/JPEG/WebP ≤ 2 MB ⚠
	"signature":          {"settings.manage", false, false, 1 << 20}, // 07 §6.1.3: PNG/JPEG/WebP ≤ 1 MB ⚠
}

const (
	// MaxSheetBytes: batas berkas impor (.xlsx/.csv).
	MaxSheetBytes = 5 << 20

	contentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	contentTypeCSV  = "text/csv"
)

// detectSheet mengenali .xlsx (arsip zip) dan .csv (teks UTF-8 tanpa byte NUL) dari ISI berkas; "" = bukan keduanya.
func detectSheet(b []byte) string {
	if len(b) >= 4 && b[0] == 'P' && b[1] == 'K' && b[2] == 3 && b[3] == 4 {
		return contentTypeXLSX
	}
	for _, c := range b {
		if c == 0 {
			return ""
		}
	}
	if !utf8.Valid(b) {
		return ""
	}
	return contentTypeCSV
}

// UploadInput adalah isi permintaan unggah yang sudah dibaca handler dari multipart.
type UploadInput struct {
	Purpose   string
	File      []byte
	FileParts int  // jumlah bagian bernama "file" (harus tepat 1)
	Truncated bool // isi berkas melebihi batas baca mutlak (dianggap terlalu besar)
}

// Upload adalah hasil unggah / metadata sebuah unggahan.
type Upload struct {
	ID          string
	FarmID      string
	UserID      string
	Purpose     string
	ContentType string
	Size        int64
	StorageKey  string
	CreatedAt   time.Time
}

// ErrUploadNotFound: unggahan tidak ada, milik farm/pengguna lain, tujuannya tidak cocok, sudah dirujuk, atau
// kedaluwarsa. Domain pemakai memetakannya ke 422 reference_not_found pada field-nya.
var ErrUploadNotFound = errors.New("umum: unggahan tidak ditemukan")

// detectUpload menentukan tipe dari ISI berkas (bukan nama/Content-Type klien); "" = tidak didukung.
func detectUpload(b []byte) string {
	n := len(b)
	if n > 512 {
		n = 512
	}
	switch ct := http.DetectContentType(b[:n]); ct {
	case "image/jpeg", "image/png", "image/webp", "application/pdf":
		return ct
	}
	return ""
}

// CreateUpload memvalidasi, membuang metadata gambar, menyimpan berkas ke Storage, dan mencatat baris uploads.
// Urutan pemeriksaan mengikuti §4.1: izin (403) lalu validasi (422, semua field sekaligus).
func (s *Service) CreateUpload(ctx context.Context, p *auth.Principal, in UploadInput) (*Upload, error) {
	purpose, purposeOK := uploadPurposes[in.Purpose]
	if purposeOK && !p.Can(purpose.perm) {
		return nil, apperr.Forbidden()
	}

	var v apperr.Validation
	ct := ""
	switch {
	case in.FileParts > 1:
		v.Add("file", apperr.FieldInvalid, "Hanya satu berkas yang boleh diunggah.") // ⚠ copy usulan
	case in.FileParts == 0 || (len(in.File) == 0 && !in.Truncated):
		v.Add("file", apperr.FieldRequired, "Berkas wajib dipilih.")
	case purposeOK && purpose.sheet:
		ct = detectSheet(in.File)
		switch {
		case ct == "":
			v.Add("file", apperr.FieldNotAllowed, "Jenis berkas tidak didukung. Gunakan XLSX atau CSV.") // ⚠ copy usulan
		case in.Truncated || len(in.File) > MaxSheetBytes:
			v.Add("file", apperr.FieldTooLarge, "Ukuran berkas terlalu besar. Maksimal 5 MB.") // sama dengan pesan impor
		}
	default:
		ct = detectUpload(in.File)
		switch {
		case ct == "" || (ct == "application/pdf" && purposeOK && !purpose.pdf):
			v.Add("file", apperr.FieldNotAllowed, "Jenis berkas tidak didukung. Gunakan JPG, PNG, WebP, atau PDF.")
		case purposeOK && purpose.maxImage > 0 && (in.Truncated || len(in.File) > purpose.maxImage):
			// Logo/tanda tangan punya batas gambar sendiri; pesan menyebut batas yang berlaku (⚠ copy usulan).
			v.Add("file", apperr.FieldTooLarge, fmt.Sprintf("Ukuran berkas terlalu besar. Maksimal %d MB.", purpose.maxImage>>20))
		case in.Truncated || (ct == "application/pdf" && len(in.File) > MaxPDFBytes) || (ct != "application/pdf" && len(in.File) > MaxImageBytes):
			v.Add("file", apperr.FieldTooLarge, "Ukuran berkas terlalu besar. Maksimal 5 MB untuk gambar dan 10 MB untuk PDF.")
		}
	}
	if !purposeOK {
		v.Add("purpose", apperr.FieldInvalid, "Tujuan unggahan tidak valid.")
	}
	if v.Failed() {
		return nil, v.Err()
	}

	data := in.File
	// Metadata hanya dibuang dari gambar; PDF dan berkas impor (xlsx/csv) disimpan apa adanya.
	if ct != "application/pdf" && ct != contentTypeXLSX && ct != contentTypeCSV {
		clean, err := stripMetadata(ct, data)
		if err != nil { // gambar rusak = bukan gambar yang valid
			v.Add("file", apperr.FieldNotAllowed, "Jenis berkas tidak didukung. Gunakan JPG, PNG, WebP, atau PDF.")
			return nil, v.Err()
		}
		data = clean
	}

	now := s.now().In(httpx.Jakarta)
	up := &Upload{
		ID: id.New(), FarmID: p.FarmID, UserID: p.UserID, Purpose: in.Purpose, ContentType: ct, Size: int64(len(data)),
	}
	// Kunci dibuat server dari id; nama berkas asli tidak dipakai.
	up.StorageKey = fmt.Sprintf("%s/%04d/%02d/%s", p.FarmID, now.Year(), int(now.Month()), up.ID)

	q := s.db.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		up.ID, up.FarmID, up.UserID, up.Purpose, up.ContentType, up.Size, up.StorageKey); err != nil {
		return nil, apperr.Internal(err)
	}
	// Berkas ditulis SETELAH baris (dalam transaksi permintaan): bila Put gagal, baris ikut di-rollback.
	// Jika commit gagal setelah Put, tersisa berkas yatim tanpa baris (aman; tak terjangkau API).
	if _, err := s.storage.Put(ctx, up.StorageKey, bytes.NewReader(data)); err != nil {
		return nil, apperr.Internal(err)
	}
	return up, nil
}

// ClaimUpload menandai unggahan sebagai dirujuk (sekali pakai) oleh dokumen domain lain. Syarat: milik
// (farm, pengguna) pemanggil, tujuan = purpose, belum dirujuk, umur ≤ 24 jam. Selain itu ErrUploadNotFound
// (domain menjawab 422 reference_not_found). Panggil di transaksi permintaan: q = d.Q(ctx).
func ClaimUpload(ctx context.Context, q db.Querier, farmID, userID, uploadID, purpose string) (*Upload, error) {
	if !id.Valid(uploadID) {
		return nil, ErrUploadNotFound
	}
	var u Upload
	err := q.QueryRow(ctx, `UPDATE uploads SET attached_at = now()
		WHERE id = $1 AND farm_id = $2 AND user_id = $3 AND purpose = $4 AND attached_at IS NULL
		  AND created_at > now() - make_interval(secs => $5)
		RETURNING id, farm_id, user_id, purpose, content_type, size, storage_key, created_at`,
		uploadID, farmID, userID, purpose, uploadClaimWindow.Seconds()).
		Scan(&u.ID, &u.FarmID, &u.UserID, &u.Purpose, &u.ContentType, &u.Size, &u.StorageKey, &u.CreatedAt)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, ErrUploadNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetUpload membaca metadata unggahan dalam farm (untuk menampilkan kembali lewat objek pemiliknya).
// ErrUploadNotFound bila tidak ada / farm lain.
func GetUpload(ctx context.Context, q db.Querier, farmID, uploadID string) (*Upload, error) {
	if !id.Valid(uploadID) {
		return nil, ErrUploadNotFound
	}
	var u Upload
	err := q.QueryRow(ctx, `SELECT id, farm_id, user_id, purpose, content_type, size, storage_key, created_at FROM uploads
		WHERE id = $1 AND farm_id = $2`, uploadID, farmID).
		Scan(&u.ID, &u.FarmID, &u.UserID, &u.Purpose, &u.ContentType, &u.Size, &u.StorageKey, &u.CreatedAt)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, ErrUploadNotFound
		}
		return nil, err
	}
	return &u, nil
}

// OpenUpload membuka isi berkas unggahan (untuk modul yang menyajikan/menautkan berkas, mis. dokumen PDF).
func (s *Service) OpenUpload(ctx context.Context, farmID, uploadID string) (*Upload, io.ReadCloser, error) {
	u, err := GetUpload(ctx, s.db.Q(ctx), farmID, uploadID)
	if err != nil {
		return nil, nil, err
	}
	rc, err := s.storage.Open(ctx, u.StorageKey)
	if err != nil {
		return nil, nil, err
	}
	return u, rc, nil
}

// PurgeUnattachedUploads menghapus unggahan yang tidak dirujuk > 24 jam (berkas lalu baris). Dipanggil
// pekerja latar/cron milik koordinator; mengembalikan jumlah yang dihapus. Idempoten dan aman paralel
// (baris dikunci FOR UPDATE SKIP LOCKED per kelompok).
func (s *Service) PurgeUnattachedUploads(ctx context.Context) (int, error) {
	total := 0
	for {
		n := 0
		err := s.db.InTx(ctx, func(ctx context.Context) error {
			q := s.db.Q(ctx)
			rows, err := q.Query(ctx, `SELECT id, storage_key FROM uploads WHERE attached_at IS NULL AND created_at < $1
				ORDER BY created_at LIMIT 200 FOR UPDATE SKIP LOCKED`, s.now().Add(-uploadClaimWindow))
			if err != nil {
				return err
			}
			type item struct{ id, key string }
			var items []item
			for rows.Next() {
				var it item
				if err := rows.Scan(&it.id, &it.key); err != nil {
					rows.Close()
					return err
				}
				items = append(items, it)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			for _, it := range items {
				if err := s.storage.Delete(ctx, it.key); err != nil {
					return err
				}
				if _, err := q.Exec(ctx, `DELETE FROM uploads WHERE id = $1`, it.id); err != nil {
					return err
				}
				n++
			}
			return nil
		})
		if err != nil {
			return total, err
		}
		total += n
		if n < 200 {
			return total, nil
		}
	}
}

// --- layanan bawaan untuk fungsi paket ---------------------------------------------------

var defaultSvc atomic.Pointer[Service]

// SetDefault memasang Service bawaan (dipanggil wiring) untuk fungsi paket yang butuh Storage.
func SetDefault(s *Service) { defaultSvc.Store(s) }

// Default mengembalikan Service bawaan; nil sebelum wiring.
func Default() *Service { return defaultSvc.Load() }
