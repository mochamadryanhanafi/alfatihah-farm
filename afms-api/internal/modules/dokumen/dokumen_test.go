package dokumen

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// qrDecode membaca kembali matriks: format → mask → buka mask → kata kode → periksa koreksi galat → muatan byte.
func qrDecode(t *testing.T, m *qrMatrix) []byte {
	t.Helper()
	n := m.size
	version := (n - 17) / 4
	b := newQRBuilder(version)
	b.drawFunctionPatterns()
	get := func(x, y int) int {
		if m.modules[y][x] {
			return 1
		}
		return 0
	}
	// Format salinan pertama dan kedua harus sama.
	var f1, f2 int
	for i := 0; i <= 5; i++ {
		f1 |= get(8, i) << uint(i)
	}
	f1 |= get(8, 7)<<6 | get(8, 8)<<7 | get(7, 8)<<8
	for i := 9; i < 15; i++ {
		f1 |= get(14-i, 8) << uint(i)
	}
	for i := 0; i < 8; i++ {
		f2 |= get(n-1-i, 8) << uint(i)
	}
	for i := 8; i < 15; i++ {
		f2 |= get(8, n-15+i) << uint(i)
	}
	if f1 != f2 {
		t.Fatalf("salinan format berbeda: %015b vs %015b", f1, f2)
	}
	data5 := (f1 ^ 0x5412) >> 10
	if data5>>3 != 0 {
		t.Fatalf("level koreksi galat bukan M: %b", data5)
	}
	mask := data5 & 7
	rem := data5
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	if (data5<<10|rem)^0x5412 != f1 {
		t.Fatalf("BCH format salah")
	}
	// Kata kode dibaca zig-zag dari kanan-bawah.
	var bits []int
	up := true
	for x := n - 1; x > 0; x -= 2 {
		if x == 6 {
			x--
		}
		for k := 0; k < n; k++ {
			y := k
			if up {
				y = n - 1 - k
			}
			for _, xx := range []int{x, x - 1} {
				if b.fn[y][xx] {
					continue
				}
				v := get(xx, y)
				if maskFn(mask, xx, y) {
					v ^= 1
				}
				bits = append(bits, v)
			}
		}
		up = !up
	}
	total := qrDataCW[version-1] + qrBlocks[version-1]*qrECCW[version-1]
	cw := make([]byte, total)
	for i := 0; i < total; i++ {
		for k := 0; k < 8; k++ {
			cw[i] = cw[i]<<1 | byte(bits[i*8+k])
		}
	}
	nb, ec := qrBlocks[version-1], qrECCW[version-1]
	per := qrDataCW[version-1] / nb
	blocks := make([][]byte, nb)
	ecs := make([][]byte, nb)
	pos := 0
	for i := 0; i < per; i++ {
		for j := 0; j < nb; j++ {
			blocks[j] = append(blocks[j], cw[pos])
			pos++
		}
	}
	for i := 0; i < ec; i++ {
		for j := 0; j < nb; j++ {
			ecs[j] = append(ecs[j], cw[pos])
			pos++
		}
	}
	var stream []byte
	for j := 0; j < nb; j++ {
		if !bytes.Equal(rsRemainder(blocks[j], ec), ecs[j]) {
			t.Fatalf("koreksi galat blok %d tidak cocok", j)
		}
		stream = append(stream, blocks[j]...)
	}
	// Mode 0100, panjang 8 bit, lalu byte (digeser 12 bit).
	if stream[0]>>4 != 0x4 {
		t.Fatalf("mode bukan byte: %x", stream[0])
	}
	length := int(stream[0]&0xF)<<4 | int(stream[1]>>4)
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		out[i] = stream[1+i]<<4 | stream[2+i]>>4
	}
	return out
}

func TestQRRoundtripSemuaVersi(t *testing.T) {
	for _, n := range []int{1, 5, 14, 15, 26, 27, 42, 43, 62, 63, 84, 85, 106} {
		payload := strings.Repeat("K2-A1/", 20)[:n]
		m, err := qrEncode([]byte(payload))
		if err != nil {
			t.Fatalf("panjang %d: %v", n, err)
		}
		if got := string(qrDecode(t, m)); got != payload {
			t.Fatalf("panjang %d: hasil %q", n, got)
		}
	}
	if _, err := qrEncode(make([]byte, 107)); err == nil {
		t.Fatal("payload 107 byte harus ditolak")
	}
}

func TestQRStruktur(t *testing.T) {
	m, err := qrEncode([]byte("KARKAS-2026-11-0001"))
	if err != nil {
		t.Fatal(err)
	}
	n := m.size
	// Pola pencari 7×7 di tiga pojok; pola waktu bergantian.
	for _, o := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
		for dy := 0; dy < 7; dy++ {
			for dx := 0; dx < 7; dx++ {
				d := max(abs(dx-3), abs(dy-3))
				if m.modules[o[1]+dy][o[0]+dx] != (d != 2) {
					t.Fatalf("pola pencari salah di %v (%d,%d)", o, dx, dy)
				}
			}
		}
	}
	for i := 8; i < n-8; i++ {
		if m.modules[6][i] != (i%2 == 0) || m.modules[i][6] != (i%2 == 0) {
			t.Fatalf("pola waktu salah di %d", i)
		}
	}
	if !m.modules[n-8][8] {
		t.Fatal("modul gelap hilang")
	}
}

func TestQRFormatPengetahuan(t *testing.T) {
	// Nilai baku ISO 18004: koreksi galat M + mask 0 → 101010000010010; mask 1 → 101000100100101.
	b := newQRBuilder(1)
	b.drawFormat(0)
	var got int
	for i := 0; i <= 5; i++ {
		if b.mod[i][8] {
			got |= 1 << uint(i)
		}
	}
	if b.mod[7][8] {
		got |= 1 << 6
	}
	if b.mod[8][8] {
		got |= 1 << 7
	}
	if b.mod[8][7] {
		got |= 1 << 8
	}
	for i := 9; i < 15; i++ {
		if b.mod[8][14-i] {
			got |= 1 << uint(i)
		}
	}
	if got != 0b101010000010010 {
		t.Fatalf("format M/mask0 = %015b", got)
	}
}

func TestRSKnownVector(t *testing.T) {
	// Contoh baku ISO 18004 (HELLO WORLD, 1-M): 16 kata data → 10 kata koreksi.
	data := []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}
	want := []byte{196, 35, 39, 119, 235, 215, 231, 226, 93, 23}
	if got := rsRemainder(data, 10); !bytes.Equal(got, want) {
		t.Fatalf("RS = %v, mau %v", got, want)
	}
}

// Keterangan biaya boleh 120 karakter: label dilipat, seluruh teks tercetak, tak ada baris yang menabrak nominal.
func TestTotalLabelPanjangDilipat(t *testing.T) {
	note := strings.TrimSpace(strings.Repeat("keterangan panjang ", 6))
	m := &docModel{kop: letterhead{name: "Farm Uji"}, title: "INVOICE", number: "INV-1",
		totals: []kv{{"Biaya lainnya (" + note + " akhir)", fmtRupiah(1250000)}, {"Grand Total", fmtRupiah(3850000)}}}
	pdf, pages := renderModel(m)
	s := string(pdf)
	if pages != 1 || !strings.Contains(s, "Biaya lainnya") || !strings.Contains(s, "akhir\\)") || !strings.Contains(s, "Rp 1.250.000") {
		t.Fatalf("label panjang tidak tercetak utuh (halaman %d)", pages)
	}
	if strings.Contains(s, note) {
		t.Fatal("label panjang seharusnya dilipat, bukan satu baris")
	}
}

func TestPDFStrukturDanTeks(t *testing.T) {
	m := &docModel{kop: letterhead{name: "Farm Uji", address: "Jl. Uji No. 1, Boyolali", phone: "0812", email: "uji@farm.test", city: "Boyolali",
		signName: "Penandatangan Uji"}, title: "INVOICE", subtitle: "Invoice Penjualan", number: "INV-2026-10-0019", badge: "LUNAS",
		headRight: []kv{{"No.", "INV-2026-10-0019"}, {"Tanggal", "13 Nov 2026"}},
		meta:      []kv{{"Termin pembayaran", "Tempo 30 hari\n(jatuh tempo 13 Des 2026)"}}, strong: map[string]bool{"Termin pembayaran": true}, party: []kv{{"Kepada", "Budi (Hamba) \\ ( )"}},
		cols:   []col{{"No", 30, false}, {"Deskripsi", 300, false}, {"Subtotal", 175.28, true}},
		foot:   []string{"", "Total", fmtRupiah(3850000)},
		totals: []kv{{"Grand Total", fmtRupiah(3850000)}}, words: "Tiga Juta Delapan Ratus Lima Puluh Ribu Rupiah",
		pay:       &payInfo{holder: "Farm Uji", account: "1234567890", bank: "Bank Uji", note: "Mohon cantumkan nomor invoice INV-2026-10-0019 pada berita transfer."},
		signPlace: true, signDate: time.Date(2026, 11, 13, 0, 0, 0, 0, jakarta), closing: "Terima kasih."}
	for i := 0; i < 80; i++ { // paksa banyak halaman
		m.rows = append(m.rows, []string{"1", strings.Repeat("kambing ", 12), fmtRupiah(int64(i) * 1000)})
	}
	pdf, pages := renderModel(m)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		t.Fatal("header/trailer PDF salah")
	}
	if pages < 2 {
		t.Fatalf("seharusnya multi-halaman, dapat %d", pages)
	}
	s := string(pdf)
	for _, want := range []string{"INV-2026-10-0019", "Rp 3.850.000", "Halaman 1 dari ", "\\(", "/Count ", "FARM UJI", "Jl. Uji No. 1, Boyolali",
		"TERBILANG", "Tiga Juta", "PEMBAYARAN MOHON DITRANSFER KE:", "1234567890", "Boyolali, 13 November 2026",
		"Hormat kami,", "Penandatangan Uji", "Terima kasih.", "/Helvetica-BoldOblique", "Invoice Penjualan", "Tempo 30 hari", "\\(jatuh"} {
		if !strings.Contains(s, want) {
			t.Fatalf("PDF tidak memuat %q", want)
		}
	}
	// Tabel xref: offset tiap objek menunjuk "N 0 obj".
	idx := bytes.LastIndex(pdf, []byte("startxref\n"))
	if idx < 0 {
		t.Fatal("startxref hilang")
	}
	var xrefPos int
	if _, err := fmt.Sscan(string(pdf[idx+10:]), &xrefPos); err != nil || !bytes.HasPrefix(pdf[xrefPos:], []byte("xref\n")) {
		t.Fatalf("startxref tidak menunjuk xref: %v", err)
	}
	lines := strings.Split(string(pdf[xrefPos:]), "\n")
	count := 0
	for _, ln := range lines[3:] {
		if !strings.HasSuffix(ln, " n ") {
			break
		}
		off, err := strconv.Atoi(ln[:10])
		if err != nil {
			t.Fatal(err)
		}
		count++
		if !bytes.HasPrefix(pdf[off:], []byte(strconv.Itoa(count)+" 0 obj")) {
			t.Fatalf("offset objek %d salah", count)
		}
	}
	if count != 6+2*pages {
		t.Fatalf("jumlah objek %d, mau %d", count, 6+2*pages)
	}
	// Deterministik.
	pdf2, _ := renderModel(m)
	if !bytes.Equal(pdf, pdf2) {
		t.Fatal("PDF tidak deterministik")
	}
}

func TestFormat(t *testing.T) {
	cases := map[string]string{
		fmtRupiah(0):             "Rp 0",
		fmtRupiah(999):           "Rp 999",
		fmtRupiah(1000):          "Rp 1.000",
		fmtRupiah(3850000):       "Rp 3.850.000",
		fmtKg(38500):             "38,5 kg",
		fmtKg(38000):             "38 kg",
		fmtKg(17250):             "17,25 kg",
		fmtQty("2.500"):          "2,5",
		fmtQty("3"):              "3",
		fmtMonth("2026-11"):      "November 2026",
		fileSafe("Budi Santoso"): "Budi-Santoso",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	if !code39Supported("KARKAS-2026-11-0001") || code39Supported("abc") || code39Supported("A*B") {
		t.Fatal("code39Supported salah")
	}
}
