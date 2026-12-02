package expense_test

import (
	"context"
	"testing"
	"time"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

func TestPostSystemIdempotenDanVoid(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := id.New()
	if _, err := d.Pool().Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'F', 'F')`, farm); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	in := expense.SystemInput{FarmID: farm, Date: date, Group: "feed", Amount: 500_000, Description: "Pembelian stok", SourceRef: "stock-purchase-1"}

	err := d.InTx(ctx, func(ctx context.Context) error {
		id1, n1, err := expense.PostSystem(ctx, d.Q(ctx), in)
		if err != nil {
			return err
		}
		in.Amount = 650_000 // posting ulang = pembaruan, bukan baris baru
		id2, n2, err := expense.PostSystem(ctx, d.Q(ctx), in)
		if err != nil {
			return err
		}
		if id1 != id2 || n1 != n2 || n1 != "BIAYA-2026-11-0001" {
			t.Errorf("harus baris yang sama: %s/%s vs %s/%s", id1, n1, id2, n2)
		}
		_, n3, err := expense.PostSystem(ctx, d.Q(ctx), expense.SystemInput{FarmID: farm, Date: date, Group: "feed", Amount: 1, SourceRef: "stock-purchase-2"})
		if n3 != "BIAYA-2026-11-0002" {
			t.Errorf("nomor berikutnya mau 0002, dapat %s", n3)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	var amount int64
	var source, status string
	if err := d.Pool().QueryRow(ctx, `SELECT amount, source, status FROM expenses WHERE source_ref = 'stock-purchase-1'`).Scan(&amount, &source, &status); err != nil {
		t.Fatal(err)
	}
	if amount != 650_000 || source != "system" || status != "posted" {
		t.Fatalf("isi tidak sesuai: %d %s %s", amount, source, status)
	}

	if err := expense.VoidSystem(ctx, d.Pool(), farm, "stock-purchase-1", "Pembelian dibatalkan"); err != nil {
		t.Fatal(err)
	}
	_ = d.Pool().QueryRow(ctx, `SELECT status FROM expenses WHERE source_ref = 'stock-purchase-1'`).Scan(&status)
	if status != "void" {
		t.Fatalf("mau void, dapat %s", status)
	}

	// Kategori bawaan dibuat sekali untuk kelompok itu.
	var n int
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM expense_categories WHERE farm_id = $1 AND "group" = 'feed'`, farm).Scan(&n)
	if n != 1 {
		t.Fatalf("kategori bawaan mau 1, dapat %d", n)
	}

	if _, _, err := expense.PostSystem(ctx, d.Pool(), expense.SystemInput{FarmID: farm, Date: date, Group: "nope", Amount: 1, SourceRef: "x"}); err == nil {
		t.Fatal("kelompok tak dikenal harus ditolak")
	}
}
