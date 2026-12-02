package laporan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/httpx"
)

func TestCatalogInvarian(t *testing.T) {
	defs := Catalog()
	if len(defs) != 44 {
		t.Fatalf("katalog harus 44 laporan, dapat %d", len(defs))
	}
	want := map[string]int{"livestock": 11, "operations": 12, "slaughter_warehouse": 7, "sales_finance": 10, "partner": 2, "control": 2}
	got := map[string]int{}
	ids := map[string]bool{}
	titles := map[string]bool{}
	ph := regexp.MustCompile(`\$(\d+)`)
	for _, d := range defs {
		got[d.Group]++
		if ids[d.ID] || titles[d.Title] {
			t.Errorf("ID/judul ganda: %s / %s", d.ID, d.Title)
		}
		ids[d.ID], titles[d.Title] = true, true
		if d.Description == "" || d.SQL == "" || len(d.Columns) == 0 || len(d.KPIs) == 0 {
			t.Errorf("%s: definisi tidak lengkap", d.ID)
		}
		cols := map[string]bool{}
		for _, c := range d.Columns {
			if cols[c.Key] || c.Width <= 0 {
				t.Errorf("%s: kolom %q ganda/lebar 0", d.ID, c.Key)
			}
			cols[c.Key] = true
			if c.Type == TStatus && len(c.Options) == 0 {
				t.Errorf("%s: kolom status %q tanpa opsi", d.ID, c.Key)
			}
		}
		for _, k := range d.Totals {
			if !cols[k] {
				t.Errorf("%s: total merujuk kolom tak ada %q", d.ID, k)
			}
		}
		max := 0
		for _, m := range ph.FindAllStringSubmatch(d.SQL, -1) {
			n, _ := strconv.Atoi(m[1])
			if n > max {
				max = n
			}
		}
		if max > 4+len(d.Filters) {
			t.Errorf("%s: SQL merujuk $%d tetapi hanya %d saringan", d.ID, max, len(d.Filters))
		}
		for _, f := range d.Filters {
			switch f.Type {
			case "select":
				if len(f.Options) == 0 {
					t.Errorf("%s: saringan select %q tanpa opsi", d.ID, f.Key)
				}
			case "lookup":
				if f.Lookup == "" {
					t.Errorf("%s: saringan lookup %q tanpa nama lookup", d.ID, f.Key)
				}
			}
		}
	}
	for g, n := range want {
		if got[g] != n {
			t.Errorf("kelompok %s: mau %d dapat %d", g, n, got[g])
		}
	}
}

func TestResolveRange(t *testing.T) {
	s := &Service{now: func() time.Time { return time.Date(2026, 11, 13, 9, 0, 0, 0, httpx.Jakarta) }}
	cases := []struct{ period, from, to, wf, wt string }{
		{"", "", "", "2026-11-01", "2026-11-13"},
		{"today", "", "", "2026-11-13", "2026-11-13"},
		{"this_week", "", "", "2026-11-09", "2026-11-13"},
		{"this_year", "", "", "2026-01-01", "2026-11-13"},
		{"custom", "2026-10-01", "2026-10-31", "2026-10-01", "2026-10-31"},
	}
	for _, c := range cases {
		r, err := s.resolveRange(c.period, c.from, c.to, true)
		if err != nil || httpx.FormatDate(r.From) != c.wf || httpx.FormatDate(r.To) != c.wt {
			t.Errorf("%q: %v %v", c.period, r, err)
		}
	}
	if r, err := s.resolveRange("all", "", "", true); err != nil || r.Valid {
		t.Errorf("all: %v %v", r, err)
	}
	for _, bad := range [][3]string{{"custom", "", ""}, {"custom", "2026-02-01", "2026-01-01"}, {"kemarin", "", ""}} {
		if _, err := s.resolveRange(bad[0], bad[1], bad[2], true); err == nil {
			t.Errorf("%v seharusnya galat", bad)
		}
	}
}

func TestParseFilters(t *testing.T) {
	d := Catalog()[2] // livestock-entries
	if _, err := parseFilters(d, map[string]string{"nope": "x"}); err == nil {
		t.Error("kunci asing harus ditolak")
	}
	if _, err := parseFilters(d, map[string]string{"origin": "xx"}); err == nil {
		t.Error("nilai select tidak valid harus ditolak")
	}
	if _, err := parseFilters(d, map[string]string{"supplier_id": "bukan-uuid"}); err == nil {
		t.Error("lookup non-UUID harus ditolak")
	}
	fv, err := parseFilters(d, map[string]string{"origin": "purchase", "pen_id": ""})
	if err != nil || fv["origin"] != "purchase" || len(fv) != 1 {
		t.Errorf("fv=%v err=%v", fv, err)
	}
}

func TestSafeCellDanKoersi(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "@x": "'@x", "+cmd": "'+cmd", "-5": "-5", "-abc": "'-abc", "biasa": "biasa"} {
		if got := safeCell(in); got != want {
			t.Errorf("safeCell(%q)=%q mau %q", in, got, want)
		}
	}
	if v := coerce(float64(36500), TWeight); v != int64(36500) {
		t.Errorf("coerce weight: %v", v)
	}
	if v := coerce(12.3456, TNumber); v != 12.346 {
		t.Errorf("coerce number: %v", v)
	}
	if v := coerce(time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), TDate); v != "2026-11-03" {
		t.Errorf("coerce date: %v", v)
	}
	if thousands(1234567) != "1.234.567" || decID(36.5, 1) != "36,5" || dateID("2026-08-03") != "3 Agt 2026" {
		t.Error("format Indonesia salah")
	}
}

func sampleDataset() *dataset {
	d := &Def{ID: "x", Title: "Laporan Uji — Contoh"}
	cols := []Column{
		col("name", "Nama", TText, 150), col("date", "Tanggal", TDate, 100), money("amt", "Jumlah", 100), col("w", "Bobot", TWeight, 100),
		statusCol("st", "Status", 100, opt("a", "Aktif", toneSuccess)), col("ok", "Ya", TBoolean, 60), col("at", "Waktu", TDateTime, 140),
	}
	rows := [][]any{
		{"=SUM(A1)", "2026-11-03", int64(1500000), int64(36500), "a", true, "2026-11-03T10:42:00+07:00"},
		{"Sapi (kurung) \\ ok", "2026-11-04", nil, int64(-200), "a", false, nil},
	}
	return &dataset{def: d, cols: cols, rows: rows, totals: []any{nil, nil, int64(1500000), int64(36300), nil, nil, nil},
		rng: Range{From: time.Date(2026, 11, 1, 0, 0, 0, 0, httpx.Jakarta), To: time.Date(2026, 11, 13, 0, 0, 0, 0, httpx.Jakarta), Valid: true}}
}

func TestWriterCSV(t *testing.T) {
	var b bytes.Buffer
	if err := writeCSV(&b, sampleDataset()); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("\xEF\xBB\xBF")) {
		t.Error("CSV harus ber-BOM")
	}
	recs, err := csv.NewReader(bytes.NewReader(b.Bytes()[3:])).ReadAll()
	if err != nil || len(recs) != 3 {
		t.Fatalf("recs=%v err=%v", recs, err)
	}
	if recs[1][0] != "'=SUM(A1)" || recs[1][2] != "1500000" || recs[1][3] != "36.5" || recs[1][4] != "Aktif" || recs[1][5] != "Ya" {
		t.Errorf("baris 1: %v", recs[1])
	}
	if recs[2][2] != "" || recs[2][3] != "-0.2" {
		t.Errorf("baris 2: %v", recs[2])
	}
}

func TestWriterXLSX(t *testing.T) {
	var b bytes.Buffer
	if err := writeXLSX(&b, sampleDataset()); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		// Semua bagian harus XML yang well-formed.
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			if _, err := dec.Token(); err != nil {
				if err != io.EOF {
					t.Fatalf("%s bukan XML valid: %v", f.Name, err)
				}
				break
			}
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			s := string(data)
			if !strings.Contains(s, "<v>1500000</v>") || !strings.Contains(s, "<v>36.5</v>") {
				t.Errorf("isi sheet: %s", s)
			}
			if !strings.Contains(s, "'=SUM(A1)") || !strings.Contains(s, ">Total<") {
				t.Errorf("sel rumus harus dinetralkan & ada baris Total: %s", s)
			}
		}
	}
	for _, n := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml"} {
		if !names[n] {
			t.Errorf("bagian %s tidak ada", n)
		}
	}
}

func TestWriterPDF(t *testing.T) {
	ds := sampleDataset()
	for i := 0; i < 80; i++ { // memaksa >1 halaman
		ds.rows = append(ds.rows, []any{"Baris " + strconv.Itoa(i), "2026-11-05", int64(i * 1000), int64(i), "a", true, nil})
	}
	var b bytes.Buffer
	if err := writePDF(&b, ds, time.Date(2026, 11, 13, 10, 42, 0, 0, httpx.Jakarta)); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	if !strings.HasPrefix(s, "%PDF-1.4") || !strings.HasSuffix(strings.TrimSpace(s), "%%EOF") {
		t.Fatal("kerangka PDF salah")
	}
	pages := strings.Count(s, "/Type /Page ")
	if pages < 2 {
		t.Errorf("harus >1 halaman, dapat %d", pages)
	}
	// Tabel xref harus menunjuk ke "N 0 obj" yang benar.
	idx := strings.Index(s, "startxref\n")
	off, _ := strconv.Atoi(strings.Fields(s[idx+len("startxref\n"):])[0])
	if !strings.HasPrefix(s[off:], "xref\n") {
		t.Fatalf("startxref salah: %q", s[off:off+10])
	}
	lines := strings.Split(s[off:], "\n")
	n, _ := strconv.Atoi(strings.Fields(lines[1])[1])
	for i := 1; i < n; i++ {
		o, _ := strconv.Atoi(strings.Fields(lines[2+i])[0])
		if !strings.HasPrefix(s[o:], strconv.Itoa(i)+" 0 obj") {
			t.Fatalf("offset objek %d salah", i)
		}
	}
	if !strings.Contains(s, "Halaman 1 dari") || !strings.Contains(s, "Laporan Uji \x97 Contoh") {
		t.Error("judul/footer tidak ada (WinAnsi)")
	}
}
