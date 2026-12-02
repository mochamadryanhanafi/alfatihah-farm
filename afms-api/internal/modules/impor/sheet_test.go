package impor

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestXLSXRoundtrip(t *testing.T) {
	rows := [][]string{{"Eartag!", "Bobot (kg)!", "Catatan"}, {"DMB-1", "38,5", "a & b <c>"}, {"DMB-2", "", "baris dengan  spasi"}}
	b, err := writeXLSX([]xlsxSheet{{Name: "Data", Rows: rows}, {Name: "Petunjuk", Rows: [][]string{{"abaikan"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if !isXLSX(b) {
		t.Fatal("bukan zip")
	}
	got, err := readSheet(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1].Num != 2 || got[1].Cells[2] != "a & b <c>" || got[2].Cells[1] != "" || got[0].Cells[0] != "Eartag!" {
		t.Fatalf("roundtrip: %+v", got)
	}
}

// Excel asli: shared strings, sel angka, tanggal serial, sel kosong di tengah, baris tanpa atribut r.
func TestXLSXBuatanExcel(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(n, c string) {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte(c))
	}
	add("xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId7"/></sheets></workbook>`)
	add("xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId7" Type="x" Target="worksheets/data.xml"/></Relationships>`)
	add("xl/sharedStrings.xml", `<sst><si><t>Eartag</t></si><si><r><t>Tanggal </t></r><r><t>Masuk</t></r></si><si><t>X-1</t></si></sst>`)
	add("xl/worksheets/data.xml", `<worksheet><sheetData>
		<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="D1" t="inlineStr"><is><t>Harga</t></is></c></row>
		<row r="3"><c r="A3" t="s"><v>2</v></c><c r="B3"><v>46352</v></c><c r="C3"><v>2.5E6</v></c><c r="D3" t="b"><v>1</v></c></row>
		<row><c t="str"><v>rumus</v></c></row>
	</sheetData></worksheet>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	rows, err := readSheet(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Cells[1] != "Tanggal Masuk" || rows[0].Cells[3] != "Harga" || rows[0].Cells[2] != "" {
		t.Fatalf("baris 1: %+v", rows)
	}
	if rows[1].Num != 3 || rows[1].Cells[0] != "X-1" || rows[1].Cells[2] != "2500000" || rows[1].Cells[3] != "TRUE" {
		t.Fatalf("baris 3: %+v", rows[1])
	}
	if iso, ok := parseDateCell(rows[1].Cells[1]); !ok || iso != "2026-11-26" {
		t.Fatalf("serial tanggal 46352: %q %v", iso, ok)
	}
	if rows[2].Num != 4 || rows[2].Cells[0] != "rumus" {
		t.Fatalf("baris tanpa r: %+v", rows[2])
	}
}

func TestBacaBerkasRusak(t *testing.T) {
	for _, b := range [][]byte{[]byte("PK\x03\x04potong"), {0, 1, 2}} {
		if _, err := readSheet(b); err == nil {
			t.Errorf("%q harus galat", b)
		}
	}
	// zip sah tanpa workbook
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("lain.txt")
	_, _ = w.Write([]byte("x"))
	_ = zw.Close()
	if _, err := readSheet(buf.Bytes()); err == nil {
		t.Error("zip tanpa workbook harus galat")
	}
}

func TestCSVPemisahDanBOM(t *testing.T) {
	rows, err := readSheet([]byte("\xef\xbb\xbfa;b;c\r\n1;\"x;y\";3\r\n\r\n4;5;6\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Cells[0] != "a" || rows[1].Cells[1] != "x;y" || rows[2].Num != 4 {
		t.Fatalf("%+v", rows)
	}
	rows, _ = readSheet([]byte("a\tb\n1\t2\n"))
	if len(rows) != 2 || rows[1].Cells[1] != "2" {
		t.Fatalf("tab: %+v", rows)
	}
}

func TestParseAngkaDanTanggal(t *testing.T) {
	kg := map[string]int64{"38,5": 38500, "38.5": 38500, "1.234,5": 1234500, "1,234.5": 1234500, "30": 30000, "30 kg": 30000, "0,05": 50}
	for in, want := range kg {
		if g, ok := parseKgToGram(in); !ok || g != want {
			t.Errorf("kg %q = %d %v, mau %d", in, g, ok, want)
		}
	}
	for _, in := range []string{"", "abc", "0", "-3", "1e400", "NaN"} {
		if _, ok := parseKgToGram(in); ok {
			t.Errorf("kg %q harus ditolak", in)
		}
	}
	money := map[string]int64{"2500000": 2500000, "Rp 2.500.000": 2500000, "2,500,000.00": 2500000, "2.500.000,00": 2500000, "2.500": 2500, "1500000.5": 1500001, "Rp1.000.000,-": 1000000}
	for in, want := range money {
		if g, ok := parseMoney(in); !ok || g != want {
			t.Errorf("rupiah %q = %d %v, mau %d", in, g, ok, want)
		}
	}
	for _, in := range []string{"", "mahal", "-5"} {
		if _, ok := parseMoney(in); ok {
			t.Errorf("rupiah %q harus ditolak", in)
		}
	}
	dates := map[string]string{"2026-11-13": "2026-11-13", "13/11/2026": "2026-11-13", "13-11-2026": "2026-11-13", "13 Nov 2026": "2026-11-13", "1 Agustus 2026": "2026-08-01",
		"2026/11/13": "2026-11-13", "2026-11-13T10:42:00": "2026-11-13", "46338": "2026-11-12"}
	for in, want := range dates {
		if g, ok := parseDateCell(in); !ok || g != want {
			t.Errorf("tanggal %q = %q %v, mau %q", in, g, ok, want)
		}
	}
	for _, in := range []string{"", "31/02/2026", "13 Foo 2026", "kemarin", "2026-13-01", "12"} {
		if _, ok := parseDateCell(in); ok {
			t.Errorf("tanggal %q harus ditolak", in)
		}
	}
	if v, ok := parseTimeCell("8:5"); !ok || v != "08:05" {
		t.Errorf("waktu %q", v)
	}
	if v, ok := parseTimeCell("0,5"); !ok || v != "12:00" {
		t.Errorf("waktu pecahan %q", v)
	}
	if _, ok := parseTimeCell("25:00"); ok {
		t.Error("25:00 harus ditolak")
	}
	if b, ok := parseBool("Ya"); !ok || !b {
		t.Error("Ya")
	}
	if _, ok := parseBool("mungkin"); ok {
		t.Error("mungkin")
	}
}

func TestPencocokanHeader(t *testing.T) {
	cols := intakeColumns()
	idx, missing := mapHeader([]string{"EARTAG!", "Kelamin *", "asal", "Tanggal Masuk", "Bobot Awal (kg)", "kandang", "Harga Beli (Rp)", "tak dikenal"}, cols)
	if len(missing) != 0 || len(idx) != 7 || idx[6].Key != "purchase_price" {
		t.Fatalf("idx=%v missing=%v", idx, missing)
	}
	_, missing = mapHeader([]string{"eartag"}, cols)
	var keys []string
	for _, m := range missing {
		keys = append(keys, m.Key)
	}
	if strings.Join(keys, ",") != "sex,origin,entry_date,initial_weight_kg,pen" {
		t.Fatalf("missing=%v", keys)
	}
	// kunci ATAU label; kolom ganda: yang pertama menang
	idx, _ = mapHeader([]string{"initial_weight_kg", "Bobot Awal"}, cols)
	if len(idx) != 1 {
		t.Fatalf("kolom ganda: %v", idx)
	}
}

func TestRowErrsKeras(t *testing.T) {
	if _, hard := rowErrs(strings.NewReader("x").UnreadByte()); hard == nil {
		t.Error("galat non-apperr harus keras")
	}
}
