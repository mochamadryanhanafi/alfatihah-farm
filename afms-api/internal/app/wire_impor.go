package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"time"

	"afms-api/internal/modules/admintools"
	"afms-api/internal/modules/impor"
	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/masterdata"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Dimiliki oleh agen modul "impor" (orkestrator tulis lintas domain): Impor Excel/CSV (8 endpoint, 07 §6.11) dan
// Aksi Massal ternak (`livestock.BulkAction`, 07 §6.10). Service domain dipanggil lewat API publiknya
// (ternak.CreateIntake/CreateWeighing/CreateExit, masterdata.Create, kandang.CreateTransfer) sehingga seluruh aturan
// bisnis, nomor dokumen, audit, penguncian periode, dan efek samping domain tetap berlaku.
//
// Titik sambung untuk koordinator:
//   - ImporService.PurgeExpired(ctx) : panggil berkala dari penjadwal latar (baris pratinjau 72 jam/30 hari).
//   - umum.uploadPurposes belum memuat `import_file` (izin import.manage; berkas .xlsx/.csv ≤ 5 MB): tanpa itu
//     POST /v1/uploads menolak berkas impor. Impor sendiri sudah siap memakai unggahan berpurpose import_file.

// ImporService terisi oleh registerImpor (dipakai penjadwal & uji).
var ImporService *impor.Service

func init() {
	// URL unduhan template diverifikasi AdminToolsFileHandler: kunci tanda tangan harus sama dengan yang dibaca
	// registerAdminTools. Bila kosong, tetapkan kunci acak PROSES (sama seperti wire_laporan.go); tidak ada rahasia di repo.
	if os.Getenv("AFMS_FILE_SIGNING_KEY") == "" {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic("impor: crypto/rand gagal: " + err.Error())
		}
		_ = os.Setenv("AFMS_FILE_SIGNING_KEY", hex.EncodeToString(b[:]))
	}
}

func registerImpor(w wireDeps) {
	d := w.DB
	files := imporFiles{
		d:      d,
		store:  admintools.NewFileDB(d),
		signer: admintools.NewSigner([]byte(os.Getenv("AFMS_FILE_SIGNING_KEY")), os.Getenv("AFMS_PUBLIC_BASE_URL")),
	}
	kp := imporKandangPorts(d)
	svc := impor.NewService(impor.Deps{
		DB:      d,
		Ternak:  ternak.NewService(d, ternakPortsFor(d)), // port yang SAMA dengan handler ternak (lihat ternakPortsFor)
		Master:  masterdata.NewService(d),
		Kandang: kandang.NewService(kandang.Deps{DB: d, Livestock: kp.Livestock, Variance: kp.Variance, Placements: kp.Placements}),
		Files:   files,
	})
	ImporService = svc
	impor.NewHandler(svc).Register(w.Handle)
}

// imporKandangPorts memakai port yang sama dengan registerKandang (fake bersama bila FK lintas domain belum terpasang)
// TANPA menimpa kandangFakes (dipakai uji modul kandang).
func imporKandangPorts(d *db.DB) KandangPorts {
	var ports KandangPorts
	if v, ok := kandangFakes.Load(d); ok {
		m := v.(*kandangMemory)
		ports = KandangPorts{Livestock: m.Livestock, Variance: m.Variance, Placements: m.Placements}
	} else {
		m := &kandangMemory{Livestock: kandang.NewMemoryLivestock(), Variance: &kandang.MemoryVariance{}, Placements: kandang.MemoryPlacements{}}
		ports = KandangPorts{Livestock: m.Livestock, Variance: m.Variance, Placements: m.Placements}
	}
	if ateEnabled(d) {
		if kandangLivestockAdapter != nil {
			if l := kandangLivestockAdapter(d); l != nil {
				ports.Livestock = l
			}
		}
		ports.Variance = KandangVariance(d)
		ports.Placements = KandangPlacements(d)
	}
	return ports
}

// imporFiles menyambung port impor.Files ke modul umum (unggahan) dan admintools (berkas unduhan bertanda tangan).
type imporFiles struct {
	d      *db.DB
	store  *admintools.FileDB
	signer *admintools.Signer
}

func (f imporFiles) TakeUpload(ctx context.Context, farmID, userID, uploadID string) ([]byte, error) {
	svc := umum.Default()
	if svc == nil {
		return nil, errors.New("impor: modul umum belum dirakit")
	}
	up, err := umum.ClaimUpload(ctx, f.d.Q(ctx), farmID, userID, uploadID, "import_file")
	if err != nil {
		if errors.Is(err, umum.ErrUploadNotFound) {
			return nil, impor.ErrUploadNotFound
		}
		return nil, err
	}
	if up.Size > impor.MaxFileBytes {
		return nil, impor.ErrUploadTooLarge
	}
	_, rc, err := svc.OpenUpload(ctx, farmID, uploadID)
	if err != nil {
		return nil, impor.ErrUploadNotFound
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, impor.MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > impor.MaxFileBytes {
		return nil, impor.ErrUploadTooLarge
	}
	return data, nil
}

// ReleaseUpload melepas unggahan ke penyapu umum (PurgeUnattachedUploads menghapus berkas + baris yang tak dirujuk
// > 24 jam): attached_at dikosongkan dan created_at dimundurkan. Baris `imports.upload_id` sengaja bukan FK.
func (f imporFiles) ReleaseUpload(ctx context.Context, farmID, uploadID string) error {
	_, err := f.d.Q(ctx).Exec(ctx, `UPDATE uploads SET attached_at = NULL, created_at = now() - interval '25 hours'
		WHERE id = $1 AND farm_id = $2 AND purpose = 'import_file'`, uploadID, farmID)
	return err
}

func (f imporFiles) StoreDownload(ctx context.Context, farmID, userID, filename, contentType string, data []byte) (string, time.Time, error) {
	now := time.Now()
	key := id.New()
	if err := f.store.Put(ctx, &admintools.StoredFile{Key: key, FarmID: farmID, UserID: userID, Filename: filename, ContentType: contentType,
		Data: data, CreatedAt: now, ExpiresAt: now.Add(admintools.FileTTL)}); err != nil {
		return "", time.Time{}, err
	}
	u, exp := f.signer.URL(key, admintools.URLTTL)
	return u, exp, nil
}

func seedImpor(ctx context.Context, d *db.DB) error { return nil }
