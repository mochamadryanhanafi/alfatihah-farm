package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runImportRealSales: `api import-real-sales` — menulis 20 invoice penjualan ternak HIDUP (data-real/staging/
// sales-*.csv) ke farm PRODUKSI: customer, invoice+baris, kwitansi+pembayaran (invoice lunas), ternak baru
// berstatus sold_alive + catatan Ternak Keluar. Prasyarat: `import-real-livestock` sudah/tidak perlu dijalankan
// dulu (domain terpisah, tidak saling bergantung). Sama seperti import-real-livestock: dry-run bawaan,
// AFMS_IMPORT_FARM_ID wajib, AFMS_CONFIRM_IMPORT_REAL=yes + "--commit" baru menulis.
//
// Nomor invoice/kwitansi/pembayaran/keluar dibuat SERVER (docseq); nomor asli farm (IJ-…) disimpan di
// invoices.customer_po. Karkas/produk daging TIDAK termasuk (domain pemotongan, menyusul terpisah).
func runImportRealSales(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	if farmID == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID kosong — isi dengan id farm produksi tujuan.")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_IMPORT_REAL") != "yes" {
		fmt.Fprintln(os.Stderr, "import-real-sales --commit menulis data nyata ke farm produksi.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_IMPORT_REAL=yes bila Anda sudah memeriksa laporan dry-run.")
		return 2
	}
	invCsv := os.Getenv("AFMS_IMPORT_SALES_INVOICE_CSV")
	if invCsv == "" {
		invCsv = "data-real/staging/sales-invoices.csv"
	}
	itemCsv := os.Getenv("AFMS_IMPORT_SALES_LIVESTOCK_CSV")
	if itemCsv == "" {
		itemCsv = "data-real/staging/sales-livestock.csv"
	}

	headers, err := app.ParseImportRealSalesInvoiceCSV(invCsv)
	if err != nil {
		slog.Error("gagal membaca CSV header invoice", "path", invCsv, "err", err)
		return 1
	}
	items, err := app.ParseImportRealSalesLivestockCSV(itemCsv)
	if err != nil {
		slog.Error("gagal membaca CSV baris ternak", "path", itemCsv, "err", err)
		return 1
	}

	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()

	rep, err := app.ImportRealSalesLivestock(ctx, a.DB, farmID, headers, items, commit)
	if err != nil {
		slog.Error("import-real-sales gagal", "err", err)
		return 1
	}

	mode := "DRY-RUN (belum menulis apa pun)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== import-real-sales — %s ===\n", mode)
	fmt.Printf("Total invoice (CSV)       : %d\n", rep.TotalInvoices)
	fmt.Printf("Invoice akan/sudah ditulis: %d (%d ekor)\n", rep.InvoicesInserted, rep.ItemsInserted)
	fmt.Printf("Invoice dilewati          : %d %v\n", len(rep.SkippedInvoice), rep.SkippedInvoice)
	fmt.Printf("Invoice dilewati (eartag sudah ada): %d\n", len(rep.SkippedExistingLs))
	for _, s := range rep.SkippedExistingLs {
		fmt.Println("  -", s)
	}
	fmt.Printf("Customer baru   : %d %v\n", len(rep.CustomersCreated), rep.CustomersCreated)
	fmt.Printf("Ras baru        : %d %v\n", len(rep.BreedsCreated), rep.BreedsCreated)
	fmt.Printf("Supplier baru   : %d %v\n", len(rep.SuppliersCreated), rep.SuppliersCreated)
	fmt.Printf("Kandang baru    : %d %v\n", len(rep.PensCreated), rep.PensCreated)
	fmt.Printf("Blok baru       : %d (kapasitas provisional = 1 ekor, PERIKSA & PERBAIKI di web)\n", len(rep.BlocksCreated))
	if !rep.Committed {
		fmt.Println("\nIni baru pratinjau. Jalankan ulang dengan argumen \"--commit\" + AFMS_CONFIRM_IMPORT_REAL=yes untuk benar-benar menulis.")
	}
	return 0
}
