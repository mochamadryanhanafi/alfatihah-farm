package app

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"afms-api/internal/modules/dokumen"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "dokumen" (agregat baca-saja: PDF dokumen + cetak label).
//
// Titik sambung untuk koordinator:
//   - DokumenFileHandler : pasang di mux server pada dokumen.FilesPrefix ("/dokumen-files/"; BUKAN rute /v1).
//     Melayani PDF lewat URL bertanda tangan (HMAC, ≤ 5 menit). Tanpa ini `url` pada document.Get / label.Create tak terbuka.
//     Prefiks "/files/" sudah dipakai AdminToolsFileHandler, karena itu prefiks terpisah.
//   - DokumenReceiptPrints : adaptor ke penjualan.BumpReceiptPrintCount (tetapkan dari adapt<X> sebelum registerAll);
//     nil = pencacah cetak kwitansi tidak berjalan.
//   - Kunci tanda tangan = AFMS_FILE_SIGNING_KEY (sama dengan admintools; kosong = acak per proses), basis URL = AFMS_PUBLIC_BASE_URL.
var (
	DokumenReceiptPrints dokumen.ReceiptPrintCounter
	DokumenFileHandler   http.Handler
)

// dokumenSvc dipakai port PDF laporan (registerLaporan berjalan setelah registerDokumen).
var dokumenSvc *dokumen.Service

func registerDokumen(w wireDeps) {
	secret := []byte(os.Getenv("AFMS_FILE_SIGNING_KEY"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			panic("dokumen: crypto/rand gagal: " + err.Error())
		}
	}
	signer := dokumen.NewSigner(secret, os.Getenv("AFMS_PUBLIC_BASE_URL"), time.Now)
	svc := dokumen.NewService(w.DB, signer, time.Now, DokumenReceiptPrints)
	svc.SetLogoLoader(dokumenLogo)
	dokumenSvc = svc
	dokumen.NewHandler(svc).Register(w.Handle)
	DokumenFileHandler = svc.FileHandler()
}

func seedDokumen(ctx context.Context, d *db.DB) error { return nil }

// dokumenLogo membaca berkas logo perusahaan (Pengaturan → Umum) untuk kop PDF lewat penyimpanan unggahan modul umum.
// Hanya unggahan bertujuan company_logo milik farm itu; dibaca paling banyak 2 MB (batas unggah logo).
func dokumenLogo(ctx context.Context, farmID, uploadID string) ([]byte, error) {
	svc := umum.Default()
	if svc == nil {
		return nil, errors.New("dokumen: penyimpanan unggahan belum siap")
	}
	up, rc, err := svc.OpenUpload(ctx, farmID, uploadID)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	if up.Purpose != "company_logo" {
		return nil, errors.New("dokumen: unggahan bukan logo")
	}
	return io.ReadAll(io.LimitReader(rc, 2<<20+1))
}
