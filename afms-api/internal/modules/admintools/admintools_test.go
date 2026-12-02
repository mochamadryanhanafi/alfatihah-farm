package admintools

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/auth"
)

func TestParsePeriod(t *testing.T) {
	for in, ok := range map[string]bool{"2026-10": true, "2026-1": false, "2026-13": false, "2026-00": false, "1999-12": false, "": false, "2026-10-01": false} {
		if _, _, got := ParsePeriod(in); got != ok {
			t.Errorf("ParsePeriod(%q) = %v, mau %v", in, got, ok)
		}
	}
	if FormatPeriod(2026, 3) != "2026-03" {
		t.Fatal("FormatPeriod")
	}
}

func TestSafeCell(t *testing.T) {
	cases := map[string]string{
		"biasa": "biasa", "": "", "=1+1": "'=1+1", "@SUM(A1)": "'@SUM(A1)", "-5000": "-5000", "+12.5": "+12.5",
		"-cmd|calc": "'-cmd|calc", "\tx": "'\tx", "a=b": "a=b",
	}
	for in, want := range cases {
		if got := safeCell(in); got != want {
			t.Errorf("safeCell(%q) = %q, mau %q", in, got, want)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	src := TableSource{Cols: []string{"A", "B"}, Rows: [][]string{{"1", "x,y"}, {"2"}}}
	b, n, err := WriteFile(context.Background(), src, FormatCSV)
	if err != nil || n != 2 {
		t.Fatalf("%v %d", err, n)
	}
	if got := string(b); got != "\xEF\xBB\xBFA,B\n1,\"x,y\"\n2,\n" {
		t.Fatalf("csv: %q", got)
	}
}

func TestWriteXLSX(t *testing.T) {
	src := TableSource{Cols: []string{"Kode", "Nominal"}, Rows: [][]string{{"007", "1500"}, {"a<b&\x01c", "-20.5"}}}
	b, n, err := WriteFile(context.Background(), src, FormatXLSX)
	if err != nil || n != 2 {
		t.Fatalf("%v %d", err, n)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		body, _ := io.ReadAll(rc)
		rc.Close()
		names[f.Name] = string(body)
	}
	for _, need := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/worksheets/sheet1.xml"} {
		if _, ok := names[need]; !ok {
			t.Fatalf("bagian %s hilang", need)
		}
	}
	s := names["xl/worksheets/sheet1.xml"]
	// "007" tetap teks (nol di depan), angka murni numerik, karakter kontrol dibuang, XML di-escape.
	for _, frag := range []string{`t="inlineStr"><is><t xml:space="preserve">007<`, `<v>1500</v>`, `<v>-20.5</v>`, `a&lt;b&amp;c`} {
		if !strings.Contains(s, frag) {
			t.Errorf("lembar tak memuat %q: %s", frag, s)
		}
	}
	if colName(0) != "A" || colName(25) != "Z" || colName(26) != "AA" || colName(701) != "ZZ" || colName(702) != "AAA" {
		t.Fatal("colName")
	}
}

func TestWriteFilePDFTidakDidukung(t *testing.T) {
	if _, _, err := WriteFile(context.Background(), TableSource{}, FormatPDF); err == nil {
		t.Fatal("pdf harus ditolak penulis generik")
	}
}

type dummyExporter struct{ res string }

func (d dummyExporter) Resource() string       { return d.res }
func (d dummyExporter) ViewPermission() string { return "x.view" }
func (d dummyExporter) FilterNames() []string  { return nil }
func (d dummyExporter) Open(context.Context, *auth.Principal, ExportRequest) (Source, error) {
	return TableSource{}, nil
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(dummyExporter{"expenses"})
	r.Register(dummyExporter{"invoices"})
	if r.Get("expenses") == nil || r.Get("payments") != nil {
		t.Fatal("Get")
	}
	if got := strings.Join(r.Resources(), ","); got != "expenses,invoices" {
		t.Fatalf("Resources: %s", got)
	}
	mustPanic := func(name string, f func()) {
		defer func() {
			if recover() == nil {
				t.Errorf("%s harus panic", name)
			}
		}()
		f()
	}
	mustPanic("duplikat", func() { r.Register(dummyExporter{"expenses"}) })
	mustPanic("resource tak dikenal", func() { r.Register(dummyExporter{"ngawur"}) })
}

func TestSignerVerify(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	s := NewSigner([]byte("rahasia-uji"), "https://api.example.com/")
	s.SetClock(func() time.Time { return now })
	u, exp := s.URL("kunci/abc", URLTTL)
	if !strings.HasPrefix(u, "https://api.example.com/files/kunci%2Fabc?") || !exp.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("url: %s %v", u, exp)
	}
	sig := s.mac("kunci/abc", exp.Unix())
	if !s.Verify("kunci/abc", exp.Unix(), sig) {
		t.Fatal("tanda tangan sah ditolak")
	}
	if s.Verify("kunci/lain", exp.Unix(), sig) || s.Verify("kunci/abc", exp.Unix()+1, sig) || s.Verify("kunci/abc", exp.Unix(), sig+"0") {
		t.Fatal("tanda tangan palsu diterima")
	}
	s.SetClock(func() time.Time { return now.Add(6 * time.Minute) })
	if s.Verify("kunci/abc", exp.Unix(), sig) {
		t.Fatal("tanda tangan kedaluwarsa diterima")
	}
	other := NewSigner([]byte("kunci-lain"), "")
	other.SetClock(func() time.Time { return now })
	if other.Verify("kunci/abc", exp.Unix(), sig) {
		t.Fatal("kunci berbeda harus gagal")
	}
}

func TestJobEffective(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Minute), now.Add(time.Hour)
	long := now.Add(-16 * time.Minute)
	res := &JobResult{FileKey: "k"}
	cases := []struct {
		name string
		j    Job
		want string
		keep bool
	}{
		{"queued", Job{Status: JobQueued}, JobQueued, false},
		{"running baru", Job{Status: JobRunning, StartedAt: &past}, JobRunning, false},
		{"running macet", Job{Status: JobRunning, StartedAt: &long}, JobFailed, false},
		{"succeeded", Job{Status: JobSucceeded, ExpiresAt: &future, Result: res}, JobSucceeded, true},
		{"succeeded lewat", Job{Status: JobSucceeded, ExpiresAt: &past, Result: res}, JobExpired, false},
		{"failed", Job{Status: JobFailed, ErrCode: "internal", ErrMsg: "x"}, JobFailed, false},
	}
	for _, c := range cases {
		st, r, _, _ := c.j.Effective(now)
		if st != c.want || (r != nil) != c.keep {
			t.Errorf("%s: status %s result %v", c.name, st, r)
		}
	}
}

func TestPeriodAllowedActions(t *testing.T) {
	p := &auth.Principal{}
	if got := PeriodAllowedActions(p, &Period{Status: PeriodClosed, Year: 2026, Month: 10}, ym(2026, 10)); len(got) != 0 {
		t.Fatalf("tanpa izin: %v", got) // Principal tanpa izin
	}
}
