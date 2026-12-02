package tim

import (
	"context"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// Places adalah port ke domain Kandang: nama dan keabsahan kandang/blok. Modul ini hanya menyimpan
// uuid kandang/blok; nama dan validasi datang dari port ini. Semua metode ikut transaksi permintaan
// (ctx dikirim apa adanya) dan hanya membaca.
//
// Adaptor bawaan (CachePlaces) membaca cermin nama di tabel tim_place_refs milik modul ini;
// koordinator boleh menggantinya dengan adaptor yang membaca tabel kandang sebenarnya.
type Places interface {
	// Pen mengembalikan kandang milik farm; nil, nil bila tidak ada.
	Pen(ctx context.Context, farmID, penID string) (*Ref, error)
	// Block mengembalikan blok milik farm yang berada di kandang penID; nil, nil bila tidak ada
	// atau blok bukan milik kandang itu.
	Block(ctx context.Context, farmID, penID, blockID string) (*Ref, error)
	// Names mengembalikan nama (id → nama) untuk kandang dan/atau blok. ID yang tak dikenal dilewati.
	Names(ctx context.Context, farmID string, ids []string) (map[string]string, error)
	// Search mengembalikan ID kandang/blok yang namanya memuat q (tanpa huruf besar/kecil).
	Search(ctx context.Context, farmID, q string) ([]string, error)
}

// FileURLs adalah port ke penyimpanan berkas (uploads inti): membuat URL bertanda tangan berumur pendek
// (≤ 5 menit, API-CONVENTIONS §9) untuk satu unggahan. Mengembalikan "" bila tidak dapat dibuat
// (field menjadi null). Hanya membaca; tidak mengubah state.
type FileURLs interface {
	SignedURL(ctx context.Context, uploadID, storageKey string, ttl time.Duration) (string, error)
}

// noFileURLs adalah adaptor bawaan bila penyimpanan berkas belum dirakit: tidak ada URL.
type noFileURLs struct{}

// NoFileURLs mengembalikan FileURLs yang selalu kosong (foto tampil sebagai null).
func NoFileURLs() FileURLs { return noFileURLs{} }

func (noFileURLs) SignedURL(context.Context, string, string, time.Duration) (string, error) {
	return "", nil
}

// CachePlaces memenuhi Places dari tabel tim_place_refs.
type CachePlaces struct{ d *db.DB }

// NewCachePlaces membuat adaptor bawaan.
func NewCachePlaces(d *db.DB) *CachePlaces { return &CachePlaces{d: d} }

func (c *CachePlaces) Pen(ctx context.Context, farmID, penID string) (*Ref, error) {
	return c.one(ctx, `SELECT id::text, name FROM tim_place_refs WHERE farm_id = $1 AND id = $2 AND kind = 'pen'`, farmID, penID)
}

func (c *CachePlaces) Block(ctx context.Context, farmID, penID, blockID string) (*Ref, error) {
	return c.one(ctx, `SELECT id::text, name FROM tim_place_refs WHERE farm_id = $1 AND id = $2 AND kind = 'block' AND pen_id = $3`, farmID, blockID, penID)
}

func (c *CachePlaces) one(ctx context.Context, sql string, args ...any) (*Ref, error) {
	var r Ref
	if err := c.d.Q(ctx).QueryRow(ctx, sql, args...).Scan(&r.ID, &r.Name); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func (c *CachePlaces) Names(ctx context.Context, farmID string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := c.d.Q(ctx).Query(ctx, `SELECT id::text, name FROM tim_place_refs WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func (c *CachePlaces) Search(ctx context.Context, farmID, q string) ([]string, error) {
	rows, err := c.d.Q(ctx).Query(ctx, `SELECT id::text FROM tim_place_refs WHERE farm_id = $1 AND name ILIKE $2`, farmID, "%"+escapeLike(q)+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
