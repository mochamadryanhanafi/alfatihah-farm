package app

import (
	"context"
	"errors"
	"testing"

	"afms-api/internal/modules/keuangan"
)

// kgSeedInvoiceRevenues menambah pendapatan-invoice contoh untuk uji keuangan. Tidak ada di seed dev karena
// revenues.invoice_id berkunci asing ke invoices (0900); pada testdb.New FK itu dilepas sehingga aman di sini.
func kgSeedInvoiceRevenues(t *testing.T, h *harness) {
	t.Helper()
	ctx := context.Background()
	q := h.app.DB.Q(ctx)
	for _, r := range []keuangan.RevenueInput{
		{Date: seedDate(2026, 11, 8), SourceRef: "seed-invoice-7", InvoiceID: "01930000-0000-7000-8000-000000040504", InvoiceNumber: "INV-2026-11-0007",
			PartyName: "Yayasan Dompet Peduli", CategoryName: "Penjualan domba", Description: "Domba 7 ekor",
			Lines: []keuangan.RevenueLine{{PenID: seedPen1, ProductGroup: "live_animal", Amount: 14_000_000}}},
		{Date: seedDate(2026, 11, 12), SourceRef: "seed-invoice-9", InvoiceID: "01930000-0000-7000-8000-000000040502", InvoiceNumber: "INV-2026-11-0009",
			PartyName: "RM Sate Barokah", CategoryName: "Penjualan domba", Description: "Paket sate",
			Lines: []keuangan.RevenueLine{{PenID: seedPen2, ProductGroup: "meat_cut", Amount: 3_200_000}}},
		{Date: seedDate(2026, 11, 12), SourceRef: "seed-invoice-10", InvoiceID: "01930000-0000-7000-8000-000000040501", InvoiceNumber: "INV-2026-11-0010",
			PartyName: "PT Aqiqah Berkah Nusantara", CategoryName: "Jasa aqiqah", Description: "Jasa potong aqiqah",
			Lines: []keuangan.RevenueLine{{ProductGroup: "service", Amount: 600_000}}},
		{Date: seedDate(2026, 11, 5), SourceRef: "seed-invoice-5", InvoiceID: "01930000-0000-7000-8000-000000040506", InvoiceNumber: "INV-2026-11-0005",
			PartyName: "Pak Hadi Wijaya", CategoryName: "Penjualan karkas",
			Lines: []keuangan.RevenueLine{{ProductGroup: "carcass", Amount: 2_750_000}}},
	} {
		r.FarmID = DevFarmID
		if _, _, err := keuangan.PostRevenue(ctx, q, r); err != nil && !errors.Is(err, keuangan.ErrRevenueVoided) {
			t.Fatal(err)
		}
	}
	// Invoice INV-2026-11-0005 dibatalkan → pendapatannya void (tetap tampil, tidak dihitung).
	if err := keuangan.VoidRevenue(ctx, q, DevFarmID, "seed-invoice-5", "Invoice dibatalkan"); err != nil {
		t.Fatal(err)
	}
}
