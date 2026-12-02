package expense

import (
	"context"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Rujukan Postgres untuk validasi alokasi biaya (port Refs). Tabelnya milik domain lain (supplier/kandang: 0100,
// ternak: 0200, produk: 0300, mitra: 0500) tetapi biaya adalah modul inti yang memang menyimpan kolom
// rujukannya (expenses.supplier_id, …, FK di 0900); pembacaan di sini hanya SELECT berlingkup farm.
// Semua ikut transaksi permintaan (d.Q(ctx)); mengembalikan nil, nil bila tidak ada / bukan milik farm / nonaktif.

func (p *Postgres) ref(ctx context.Context, sql, farmID, refID string) (*Ref, error) {
	if !id.Valid(refID) { // bukan uuid → tak mungkin ada (hindari galat konversi tipe)
		return nil, nil
	}
	var r Ref
	if err := p.d.Q(ctx).QueryRow(ctx, sql, farmID, refID).Scan(&r.ID, &r.Name); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

// Supplier: supplier aktif milik farm.
func (p *Postgres) Supplier(ctx context.Context, farmID, refID string) (*Ref, error) {
	return p.ref(ctx, `SELECT id::text, name FROM suppliers WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, refID)
}

// Pen: kandang aktif milik farm.
func (p *Postgres) Pen(ctx context.Context, farmID, refID string) (*Ref, error) {
	return p.ref(ctx, `SELECT id::text, name FROM pens WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, refID)
}

// Partner: mitra milik farm. Mitra yang sudah selesai (settled) tetap boleh menerima alokasi biaya
// (biaya susulan atas ternaknya masih mungkin), jadi tidak disaring menurut status.
func (p *Postgres) Partner(ctx context.Context, farmID, refID string) (*Ref, error) {
	return p.ref(ctx, `SELECT id::text, name FROM partners WHERE farm_id = $1 AND id = $2`, farmID, refID)
}

// Product: jenis produk aktif milik farm.
func (p *Postgres) Product(ctx context.Context, farmID, refID string) (*Ref, error) {
	return p.ref(ctx, `SELECT id::text, name FROM product_types WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, refID)
}

// LivestockByEartag mencari ternak menurut eartag (persis; pemanggil sudah membuat huruf besar). Status apa pun:
// biaya boleh dialokasikan ke ternak yang sudah keluar. Pen/Partner = kandang dan mitra ternak saat ini, dipakai
// Service untuk mengisi alokasi kosong secara otomatis.
func (p *Postgres) LivestockByEartag(ctx context.Context, farmID, eartag string) (*LivestockRef, error) {
	var (
		l                                      LivestockRef
		penID, penName, partnerID, partnerName *string
	)
	err := p.d.Q(ctx).QueryRow(ctx, `
		SELECT l.id::text, l.eartag, l.pen_id::text, pn.name, l.partner_id::text, pt.name
		FROM livestock l
		LEFT JOIN pens pn ON pn.id = l.pen_id
		LEFT JOIN partners pt ON pt.id = l.partner_id
		WHERE l.farm_id = $1 AND l.eartag = $2`, farmID, eartag).Scan(&l.ID, &l.Eartag, &penID, &penName, &partnerID, &partnerName)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if penID != nil {
		l.Pen = &Ref{ID: *penID}
		if penName != nil {
			l.Pen.Name = *penName
		}
	}
	if partnerID != nil {
		l.Partner = &Ref{ID: *partnerID}
		if partnerName != nil {
			l.Partner.Name = *partnerName
		}
	}
	return &l, nil
}
