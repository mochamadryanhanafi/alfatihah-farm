package app

import (
	"context"
	"time"

	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/rbac"
)

// Data contoh Penjualan (mengikuti dummy-data/05-penjualan). ID customer dan jasa = ID dummy; dokumen dibuat lewat
// service (nomor dari docseq) dengan baris jasa saja, sehingga seed hanya menyentuh tabel milik modul ini.
const (
	seedServiceAqiqah     = "01930000-0000-7000-8000-000000041301"
	seedServiceFertilizer = "01930000-0000-7000-8000-000000041302"
	seedCustPTAqiqah      = "01930000-0000-7000-8000-000000002002"
	seedCustBuTini        = "01930000-0000-7000-8000-000000002003"
	seedCustHadi          = "01930000-0000-7000-8000-000000002004"
	seedCustSate          = "01930000-0000-7000-8000-000000040001"
)

var seedCustomers = []struct {
	id, name, typ, company, phone, city, address string
	active                                       bool
}{
	{"01930000-0000-7000-8000-000000002006", "Bu Sarah", "retail", "", "0821-3333-0011", "Salatiga", "Jl. Contoh No. 20, Salatiga", true},
	{seedCustBuTini, "Bu Tini", "retail", "", "0821-3333-0007", "Boyolali", "Jl. Contoh No. 17, Boyolali", true},
	{"01930000-0000-7000-8000-000000040003", "Catering Amanah", "reseller", "", "0821-3333-0006", "Boyolali", "Jl. Contoh No. 16, Boyolali", true},
	{"01930000-0000-7000-8000-000000002001", "CV Daging Segar Jogja", "reseller", "CV Daging Segar Jogja", "0821-3333-0005", "Yogyakarta", "Jl. Contoh No. 14, Yogyakarta", true},
	{"01930000-0000-7000-8000-000000002005", "Pak Dian", "retail", "", "0821-3333-0010", "Boyolali", "Jl. Contoh No. 19, Boyolali", true},
	{seedCustHadi, "Pak Hadi Wijaya", "retail", "", "0821-3333-0004", "Klaten", "Jl. Contoh No. 13, Klaten", true},
	{seedCustPTAqiqah, "PT Aqiqah Berkah Nusantara", "corporate", "PT Aqiqah Berkah Nusantara", "0821-3333-0001", "Solo", "Jl. Contoh No. 10, Solo", true},
	{seedCustSate, "RM Sate Barokah", "reseller", "", "0821-3333-0002", "Boyolali", "Jl. Contoh No. 11, Boyolali", true},
	{"01930000-0000-7000-8000-000000040004", "Toko Pupuk Subur", "other", "", "0821-3333-0008", "Sragen", "Jl. Contoh No. 18, Sragen", false},
	{"01930000-0000-7000-8000-000000040002", "Yayasan Dompet Peduli", "institution", "Yayasan Dompet Peduli", "0821-3333-0003", "Semarang", "Jl. Contoh No. 12, Semarang", true},
}

// seedPenjualan mengisi customer, master jasa, dan beberapa dokumen contoh. Idempoten: dilewati bila customer contoh
// sudah ada. Berjalan di dalam transaksi SeedDev.
func seedPenjualan(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO sales_services (id, farm_id, code, kind, name, unit, default_price) VALUES
		($1, $3, 'JSA-001', 'aqiqah', 'Jasa Potong Aqiqah', 'ekor', 150000), ($2, $3, 'JSA-002', 'fertilizer', 'Pupuk Kandang (Kohe)', 'karung', 15000)
		ON CONFLICT (id) DO NOTHING`, seedServiceAqiqah, seedServiceFertilizer, DevFarmID); err != nil {
		return err
	}
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM customers WHERE id = $1)`, seedCustPTAqiqah).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	for _, c := range seedCustomers {
		if _, err := q.Exec(ctx, `INSERT INTO customers (id, farm_id, name, type, company, phone, whatsapp, address, city, is_active)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $6, $7, $8, $9) ON CONFLICT (id) DO NOTHING`,
			c.id, DevFarmID, c.name, c.typ, c.company, c.phone, c.address, c.city, c.active); err != nil {
			return err
		}
	}

	// Dokumen contoh lewat service (hanya baris jasa → tanpa port lintas domain).
	var userID string
	if err := q.QueryRow(ctx, `SELECT coalesce((SELECT id::text FROM users WHERE id = $1), '')`, "01930000-0000-7000-8000-0000000000a4").Scan(&userID); err != nil {
		return err
	}
	p := &auth.Principal{UserID: userID, Name: "Finance Contoh", FarmID: DevFarmID, Permissions: rbac.NewSet("*")}
	ctx = auth.WithPrincipal(ctx, p)
	svc := penjualan.NewService(d, penjualan.NoopPorts())
	day := func(back int) string {
		return httpx.FormatDate(time.Now().In(httpx.Jakarta).AddDate(0, 0, -back))
	}
	one := func(serviceID, qty string) *[]penjualan.ItemInput {
		return &[]penjualan.ItemInput{{Type: penjualan.ItemService, ServiceID: serviceID, Qty: qty}}
	}
	set := func(v string) penjualan.Opt[string] { return penjualan.Opt[string]{Set: true, Value: v} }

	// 1) Draft pupuk · 2) Diajukan aqiqah · 3) Diproses (dokumen terbit) lalu dibayar sebagian.
	if _, _, err := svc.CreateSalesOrder(ctx, p, penjualan.SOInput{Intent: penjualan.IntentSaveDraft, CustomerID: set(seedCustBuTini), OrderDate: set(day(0)),
		Items: one(seedServiceFertilizer, "20")}); err != nil {
		return err
	}
	if _, _, err := svc.CreateSalesOrder(ctx, p, penjualan.SOInput{Intent: penjualan.IntentPropose, CustomerID: set(seedCustHadi), OrderDate: set(day(0)),
		Items: one(seedServiceAqiqah, "2")}); err != nil {
		return err
	}
	so, _, err := svc.CreateSalesOrder(ctx, p, penjualan.SOInput{Intent: penjualan.IntentSubmit, CustomerID: set(seedCustPTAqiqah), OrderDate: set(day(1)),
		Items: one(seedServiceAqiqah, "4")})
	if err != nil {
		return err
	}
	inv := so.Flow.Invoice
	if inv != nil {
		amount := int64(200000)
		method := "transfer"
		if _, err := svc.CreatePayment(ctx, p, penjualan.PaymentInput{InvoiceID: inv.ID, Amount: &amount, Method: &method}); err != nil {
			return err
		}
	}
	// Surat jalan mandiri (baris manual) → pengiriman belum berangkat.
	manual := "Daging domba potong"
	w := int64(20000)
	_, err = svc.CreateDeliveryNote(ctx, p, penjualan.DNInput{Type: "meat_product", CustomerID: seedCustSate, Destination: "Jl. Contoh No. 11, Boyolali",
		Items: []penjualan.DNItemInput{{WeightG: &w, Qty: "1", Note: &manual}}})
	return err
}
