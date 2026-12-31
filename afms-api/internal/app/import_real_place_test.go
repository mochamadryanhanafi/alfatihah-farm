package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

// Tabel blok Bondowoso sebenarnya dengan 111 ternak uji: satu dikarantina (ditahan), satu sudah punya blok (dihitung, tidak dipindah),
// dua tersisa tanpa blok; diulang tidak mengubah apa pun.
func TestImportRealPlaceBondowoso(t *testing.T) {
	blocks, err := ParseImportRealBlocksCSV("../../../data-real/staging/blocks-bondowoso.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseImportRealPlaceCSV("../../../data-real/staging/placements-bondowoso.csv")
	if err != nil {
		t.Fatal(err)
	}
	// Skema persis produksi: layanan mutasi memakai data ternak nyata hanya bila FK lintas domain terpasang.
	d := testdb.NewIntegration(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Bootstrap(ctx, d, bootInput()); err != nil {
		t.Fatal(err)
	}
	var farmID string
	if err := d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&farmID); err != nil {
		t.Fatal(err)
	}
	const actor, pen = "admin@example.org", "Kandang Bondowoso"
	var animals []ImportRealLivestockRow
	for i := 1; i <= 111; i++ {
		tag := fmt.Sprintf("BD%03d", i)
		animals = append(animals, ImportRealLivestockRow{Row: tag, EartagRaw: tag, Eartag: tag, EntryDate: "2026-06-30", Sex: []string{"male", "female"}[i%2],
			Origin: "purchase", PenAwal: pen, PenTerkini: pen, Condition: "healthy", InitialWeightG: 10000, LastWeightG: 12000})
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, animals, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealPlace(ctx, d, farmID, actor, rows, false); err == nil {
		t.Fatal("blok belum ada harus ditolak")
	}
	if _, err := ImportRealBlocks(ctx, d, farmID, blocks, true); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Pool().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Ditahan: BD001 dikarantina. BD002 sudah punya blok I → tidak dipindah dan ikut dihitung di blok itu.
	exec(`UPDATE livestock SET is_quarantined = true WHERE farm_id = $1 AND eartag = 'BD001'`, farmID)
	exec(`UPDATE livestock SET block_id = (SELECT b.id FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE p.farm_id = $1 AND p.name = $2 AND b.name = 'I')
		WHERE farm_id = $1 AND eartag = 'BD002'`, farmID, pen)
	count := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := d.Pool().QueryRow(ctx, sql, append([]any{farmID}, args...)...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	dry, err := ImportRealPlace(ctx, d, farmID, actor, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	// 111 − 1 karantina − 1 sudah di blok = 109 tersedia; dibutuhkan 108 − 1 = 107 → sisa 2.
	if dry.Committed || dry.Placed != 107 || len(dry.Blocks) != 10 || len(dry.Held) != 1 || len(dry.Unplaced) != 2 || len(dry.Short) != 0 {
		t.Fatalf("pratinjau: %+v", dry)
	}
	if n := count(`SELECT count(*) FROM transfers WHERE farm_id = $1`); n != 0 {
		t.Fatalf("pratinjau menulis %d mutasi", n)
	}

	rep, err := ImportRealPlace(ctx, d, farmID, actor, rows, true)
	if err != nil || !rep.Committed {
		t.Fatalf("commit: %+v %v", rep, err)
	}
	for _, r := range rows {
		if n := count(`SELECT count(*) FROM livestock l JOIN blocks b ON b.id = l.block_id JOIN pens p ON p.id = b.pen_id
			WHERE l.farm_id = $1 AND p.name = $2 AND b.name = $3 AND l.pen_id = p.id AND l.status = 'active'`, r.Pen, r.Block); n != r.Count {
			t.Errorf("blok %s: %d ekor, mau %d", r.Block, n, r.Count)
		}
	}
	if n := count(`SELECT count(*) FROM livestock_movements m JOIN transfers t ON t.id = m.transfer_id WHERE m.farm_id = $1 AND t.reason_note = $2
		AND m.from_pen_id = m.to_pen_id AND m.from_block_id IS NULL`, placeReasonNote); n != 107 {
		t.Errorf("riwayat lokasi: %d, mau 107", n)
	}
	if n := count(`SELECT count(*) FROM livestock WHERE farm_id = $1 AND eartag = 'BD001' AND is_quarantined AND block_id IS NULL`); n != 1 {
		t.Error("ternak karantina tidak boleh disentuh")
	}

	again, err := ImportRealPlace(ctx, d, farmID, actor, rows, true)
	if err != nil || again.Placed != 0 {
		t.Fatalf("ulang: %+v %v", again, err)
	}
	// Jumlah melebihi kapasitas (mis. kapasitas versi lama) → ditolak dengan pesan jelas, bukan dipecah diam-diam.
	if _, err := ImportRealPlace(ctx, d, farmID, actor, []ImportRealPlaceRow{{pen, "A", 31}}, false); err == nil {
		t.Error("jumlah melebihi kapasitas harus ditolak")
	}
}

func TestParseImportRealPlaceCSVDitolak(t *testing.T) {
	for _, s := range []string{"kandang,blok,jumlah\n", "pen,block,count\nK,A,0\n", "pen,block,count\nK,,3\n", "pen,block,count\nK,A,3\nk,a,4\n"} {
		p := filepath.Join(t.TempDir(), "x.csv")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ParseImportRealPlaceCSV(p); err == nil {
			t.Errorf("harus ditolak: %q", s)
		}
	}
}
