package umum

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/rbac"
)

func principal(role string, perms ...string) *auth.Principal {
	return &auth.Principal{UserID: "01930000-0000-7000-8000-0000000000a1", FarmID: "01930000-0000-7000-8000-000000000001",
		RoleCode: role, Permissions: rbac.NewSet(perms...)}
}

// --- sanitasi gambar ---------------------------------------------------------------------

func testJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 200, A: 255})
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestStripJPEGMembuangEXIFdanKomentar(t *testing.T) {
	src := testJPEG(t)
	seg := func(marker byte, payload string) []byte {
		out := []byte{0xFF, marker, 0, 0}
		binary.BigEndian.PutUint16(out[2:], uint16(len(payload)+2))
		return append(out, payload...)
	}
	exif := seg(0xE1, "Exif\x00\x00GPSLatitude=-7.5")
	com := seg(0xFE, "kamera-rahasia")
	dirty := append([]byte{0xFF, 0xD8}, exif...)
	dirty = append(dirty, com...)
	dirty = append(dirty, src[2:]...)

	clean, err := stripMetadata("image/jpeg", dirty)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(clean, []byte("GPS")) || bytes.Contains(clean, []byte("Exif")) || bytes.Contains(clean, []byte("rahasia")) {
		t.Fatal("metadata masih ada")
	}
	if _, err := jpeg.Decode(bytes.NewReader(clean)); err != nil {
		t.Fatalf("hasil harus tetap JPEG valid: %v", err)
	}
	if _, err := stripMetadata("image/jpeg", dirty[:20]); err == nil {
		t.Fatal("JPEG terpotong harus ditolak")
	}
}

func pngChunk(typ string, data []byte) []byte {
	out := make([]byte, 8, 12+len(data))
	binary.BigEndian.PutUint32(out, uint32(len(data)))
	copy(out[4:], typ)
	out = append(out, data...)
	crc := crc32.ChecksumIEEE(append([]byte(typ), data...))
	return binary.BigEndian.AppendUint32(out, crc)
}

func TestStripPNGMembuangChunkTeks(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 3, 3))
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	src := b.Bytes()
	// sisipkan tEXt + eXIf setelah IHDR (8 sig + 25 IHDR)
	dirty := append([]byte{}, src[:33]...)
	dirty = append(dirty, pngChunk("tEXt", []byte("Comment\x00lokasi-rahasia"))...)
	dirty = append(dirty, pngChunk("eXIf", []byte("GPS-data"))...)
	dirty = append(dirty, src[33:]...)
	clean, err := stripMetadata("image/png", dirty)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(clean, []byte("rahasia")) || bytes.Contains(clean, []byte("GPS-data")) {
		t.Fatal("chunk metadata masih ada")
	}
	if _, err := png.Decode(bytes.NewReader(clean)); err != nil {
		t.Fatalf("hasil harus tetap PNG valid: %v", err)
	}
	if !bytes.Equal(clean, src) {
		t.Fatal("hasil harus identik dengan PNG asli tanpa metadata")
	}
}

func webpChunk(fourcc string, data []byte) []byte {
	out := append([]byte(fourcc), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(data)))
	out = append(out, data...)
	if len(data)%2 == 1 {
		out = append(out, 0)
	}
	return out
}

func testWebP(withMeta bool) []byte {
	flags := byte(0)
	if withMeta {
		flags = 0x0C
	}
	body := []byte("WEBP")
	body = append(body, webpChunk("VP8X", []byte{flags, 0, 0, 0, 1, 0, 0, 1, 0, 0})...)
	body = append(body, webpChunk("VP8 ", []byte{1, 2, 3, 4})...)
	if withMeta {
		body = append(body, webpChunk("EXIF", []byte("GPS!!"))...)
		body = append(body, webpChunk("XMP ", []byte("xmp"))...)
	}
	out := []byte("RIFF\x00\x00\x00\x00")
	out = append(out, body...)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8))
	return out
}

func TestStripWebP(t *testing.T) {
	if got := detectUpload(testWebP(true)); got != "image/webp" {
		t.Fatalf("tipe webp tidak terdeteksi: %q", got)
	}
	clean, err := stripMetadata("image/webp", testWebP(true))
	if err != nil {
		t.Fatal(err)
	}
	if want := testWebP(false); !bytes.Equal(clean, want) {
		t.Fatalf("hasil tidak sama dengan webp tanpa metadata:\n got %x\nwant %x", clean, want)
	}
	if _, err := stripMetadata("image/webp", testWebP(true)[:30]); err == nil {
		t.Fatal("WebP terpotong harus ditolak")
	}
}

func TestDetectUpload(t *testing.T) {
	cases := map[string]struct {
		in   []byte
		want string
	}{
		"jpeg": {testJPEG(t), "image/jpeg"},
		"pdf":  {[]byte("%PDF-1.4\n..."), "application/pdf"},
		"teks": {[]byte("halo dunia"), ""},
		"html": {[]byte("<html><script>alert(1)</script>"), ""},
		"gif":  {[]byte("GIF89a....."), ""},
		"svg":  {[]byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`), ""},
		"exe":  {[]byte("MZ\x90\x00\x03"), ""},
	}
	for name, c := range cases {
		if got := detectUpload(c.in); got != c.want {
			t.Errorf("%s: dapat %q, mau %q", name, got, c.want)
		}
	}
}

// --- penyimpanan ---------------------------------------------------------------------------

func TestLocalStorage(t *testing.T) {
	st, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if n, err := st.Put(ctx, "farm/2026/11/abc", strings.NewReader("isi")); err != nil || n != 3 {
		t.Fatalf("Put: %d %v", n, err)
	}
	rc, err := st.Open(ctx, "farm/2026/11/abc")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "isi" {
		t.Fatalf("isi: %q", b)
	}
	if err := st.Delete(ctx, "farm/2026/11/abc"); err != nil {
		t.Fatal(err)
	}
	if err := st.Delete(ctx, "farm/2026/11/abc"); err != nil {
		t.Fatalf("hapus ulang tidak boleh galat: %v", err)
	}
	if _, err := st.Open(ctx, "farm/2026/11/abc"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("mau ErrNotExist, dapat %v", err)
	}
	for _, bad := range []string{"", "../x", "a/../../x", "/abs", "a//b", "a\\b", "a/./b", "a\x00b"} {
		if _, err := st.Put(ctx, bad, strings.NewReader("x")); err == nil {
			t.Errorf("kunci %q harus ditolak", bad)
		}
	}
}

// --- format & validasi ------------------------------------------------------------------------

func TestFormat(t *testing.T) {
	for in, want := range map[int64]string{0: "Rp 0", 999: "Rp 999", 1000: "Rp 1.000", 5600000: "Rp 5.600.000", -1500: "-Rp 1.500"} {
		if got := FormatRupiah(in); got != want {
			t.Errorf("FormatRupiah(%d) = %q, mau %q", in, got, want)
		}
	}
	for in, want := range map[int64]string{38500: "38,5", 30000: "30,0", 38449: "38,4", 38450: "38,5", 0: "0,0", 950: "1,0"} {
		if got := FormatKg(in); got != want {
			t.Errorf("FormatKg(%d) = %q, mau %q", in, got, want)
		}
	}
}

func TestValidPhone(t *testing.T) {
	ok := []string{"0812 0000 0111", "081200001111", "+62 812 0000 0111", "12345678"}
	bad := []string{"1234567", "1234567890123456", "08-12-0000", "abc12345678", "0812+0000111", "(021) 5551234"}
	for _, s := range ok {
		if !validPhone(s) {
			t.Errorf("%q harus valid", s)
		}
	}
	for _, s := range bad {
		if validPhone(s) {
			t.Errorf("%q harus tidak valid", s)
		}
	}
}

// --- notifikasi: validasi & templat (tanpa basis data) ----------------------------------------------

func TestNotifyValidasi(t *testing.T) {
	farm := "01930000-0000-7000-8000-000000000001"
	cases := map[string]NotificationInput{
		"farm buruk":            {FarmID: "x", Type: "weight_anomaly", Title: "t", Message: "m"},
		"jenis buruk":           {FarmID: farm, Type: "Bobot", Title: "t", Message: "m"},
		"jenis baru tanpa izin": {FarmID: farm, Type: "task_assigned", Title: "t", Message: "m"},
		"severity buruk":        {FarmID: farm, Type: "weight_anomaly", Severity: "fatal", Title: "t", Message: "m"},
		"judul kosong":          {FarmID: farm, Type: "weight_anomaly", Message: "m"},
		"rupiah di judul":       {FarmID: farm, Type: "invoice_overdue", Title: "Sisa Rp 1.000", Message: "m"},
		"rupiah tanpa plain":    {FarmID: farm, Type: "invoice_overdue", Title: "t", Message: "sisa Rp 1.000"},
		"plain berisi rupiah":   {FarmID: farm, Type: "invoice_overdue", Title: "t", Message: "sisa Rp 1.000", MessagePlain: "sisa Rp 1.000"},
		"user buruk":            {FarmID: farm, Type: "weight_anomaly", Title: "t", Message: "m", UserID: "bukan-uuid"},
	}
	for name, in := range cases {
		if _, _, err := Notify(context.Background(), nil, in); err == nil {
			t.Errorf("%s: harus galat", name)
		}
	}
}

func TestStandardNotification(t *testing.T) {
	farm := "01930000-0000-7000-8000-000000000001"
	inv, err := StandardNotification(farm, "invoice_overdue", NotificationVars{EntityID: "i1", Number: "INV-2026-10-0019",
		Customer: "PT Aqiqah Berkah Nusantara", Outstanding: 5600000, DaysLate: 19})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Title != "Invoice jatuh tempo: INV-2026-10-0019" ||
		inv.Message != "PT Aqiqah Berkah Nusantara · sisa Rp 5.600.000 · terlambat 19 hari." ||
		inv.MessagePlain != "PT Aqiqah Berkah Nusantara · terlambat 19 hari." || inv.Target.Screen != "AFMS-510" {
		t.Fatalf("invoice_overdue: %+v", inv)
	}
	wa, _ := StandardNotification(farm, "weight_anomaly", NotificationVars{EntityID: "l1", Eartag: "DMB-0142", FromWeightG: 38500, ToWeightG: 30000})
	if wa.Message != "Bobot berubah dari 38,5 kg menjadi 30,0 kg. Mohon verifikasi." || wa.Target.Screen != "AFMS-102" || wa.Target.Params["tab"] != "weight" {
		t.Fatalf("weight_anomaly: %+v", wa)
	}
	fs, _ := StandardNotification(farm, "feed_stock_low", NotificationVars{Item: "CF", Stock: "300", Min: "500", Unit: "kg"})
	if fs.Message != "Stok 300 kg di bawah minimum 500 kg." || fs.Title != "Stok pakan menipis: CF" {
		t.Fatalf("feed_stock_low: %+v", fs)
	}
	pf, _ := StandardNotification(farm, "pen_almost_full", NotificationVars{Pen: "Kandang 2", Population: 28, Capacity: 30})
	if pf.Message != "Populasi 28 dari kapasitas 30 (93 %)." {
		t.Fatalf("pen_almost_full: %q", pf.Message)
	}
	d1, _ := StandardNotification(farm, "livestock_death", NotificationVars{Eartag: "DMB-0075", Cause: "kembung", LossEstimate: 3850000})
	if d1.Message != "Penyebab: kembung. Estimasi kerugian Rp 3.850.000." || d1.MessagePlain != "Penyebab: kembung." {
		t.Fatalf("livestock_death: %+v", d1)
	}
	d2, _ := StandardNotification(farm, "livestock_death", NotificationVars{Eartag: "DMB-0075", Cause: "kembung"})
	if d2.Message != "Penyebab: kembung." || d2.MessagePlain != "" {
		t.Fatalf("livestock_death tanpa estimasi: %+v", d2)
	}
	hv, _ := StandardNotification(farm, "handover_variance", NotificationVars{Pen: "Kandang 2", Variance: 1})
	if hv.TargetPermission != "handover.view" {
		t.Fatalf("handover_variance harus membatasi tujuan: %+v", hv)
	}
	if _, err := StandardNotification(farm, "tak-dikenal", NotificationVars{}); err == nil {
		t.Fatal("jenis tak dikenal harus galat")
	}
	// semua keluaran baku lolos validasi Notify (sebelum SQL): periksa lewat validasi yang sama
	for typ := range typeDefaults {
		in, err := StandardNotification(farm, typ, NotificationVars{EntityID: "x", Number: "N", Customer: "C", Eartag: "E", Item: "I", Pen: "P", Cause: "c", Symptoms: "s"})
		if err != nil || in.Title == "" || in.Message == "" || in.Target == nil {
			t.Errorf("%s: %+v %v", typ, in, err)
		}
	}
}

// --- menu (fungsi murni) -------------------------------------------------------------------------

func TestBuildMenuTanpaIzin(t *testing.T) {
	m := BuildMenu(principal("auditor"))
	if len(m.Groups) != 0 || len(m.Frequent) != 0 || len(m.Actions) != 0 || m.HasScan || m.BottomNav.Center != "none" || m.BottomNav.Slot4 != "none" {
		t.Fatalf("tanpa izin apa pun: %+v", m)
	}
}

func TestBuildMenuColdStorageButuhPeran(t *testing.T) {
	perms := []string{"dashboard.view", "inventory.*", "shipment.*"}
	cs := BuildMenu(principal("cold_storage", perms...))
	if strings.Join(cs.Actions, ",") != "manual_receipt,cold_storage,meat_products,shipments" || cs.HasScan || cs.BottomNav.Center != "actions" || cs.BottomNav.Slot4 != "none" {
		t.Fatalf("cold storage: %+v", cs)
	}
	other := BuildMenu(principal("farm_manager", perms...))
	if len(other.Actions) != 0 {
		t.Fatalf("aksi cold storage hanya untuk Tim Cold Storage: %v", other.Actions)
	}
}

// --- kerangka lookup ----------------------------------------------------------------------------

func TestLookupRegistri(t *testing.T) {
	reg := NewLookupRegistry()
	var got LookupQuery
	reg.Register("pens", LookupFunc{
		AnyPermission: []string{"farm.view", "transfer.manage"},
		FilterNames:   []string{"block_id"},
		Fn: func(_ context.Context, q LookupQuery) (LookupPage, error) {
			got = q
			label := "Kandang 2"
			return LookupPage{Items: []LookupItem{{ID: "x", Label: label}}, Total: 1, Meta: map[string]int{"k": 1}}, nil
		},
	})
	call := func(name, query string, p *auth.Principal) (int, map[string]any) {
		req := httptest.NewRequest("GET", "/v1/lookups/"+name+query, nil)
		req.SetPathValue("name", name)
		req = req.WithContext(auth.WithPrincipal(req.Context(), p))
		rec := httptest.NewRecorder()
		if err := reg.Handler()(rec, req); err != nil {
			return apperr.From(err).Status, nil
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body
	}

	farm := principal("abk", "transfer.manage") // izin kelola form pemakai saja → tetap boleh (salah satu)
	st, body := call("pens", "?q=%20kand%20&limit=5&ids=01930000-0000-7000-8000-000000000001&block_id=b1", farm)
	if st != 200 || got.Q != "kand" || got.Limit != 5 || len(got.IDs) != 1 || got.Filters["block_id"] != "b1" || got.FarmID != farm.FarmID {
		t.Fatalf("parameter tidak diteruskan: %d %+v", st, got)
	}
	if body["meta"] == nil || body["page"].(map[string]any)["total"].(float64) != 1 || body["page"].(map[string]any)["has_more"] != false {
		t.Fatalf("bentuk respons: %v", body)
	}
	if st, _ := call("pens", "", principal("abk", "task.view")); st != 403 {
		t.Fatalf("tanpa izin mau 403, dapat %d", st)
	}
	if st, _ := call("tak-ada", "", farm); st != 404 {
		t.Fatalf("lookup tak terdaftar mau 404, dapat %d", st)
	}
	for _, q := range []string{"?foo=1", "?limit=0", "?limit=101", "?limit=x", "?ids=bukan-uuid", "?exclude_ids=a,b", "?q=" + strings.Repeat("a", 65)} {
		if st, _ := call("pens", q, farm); st != 400 {
			t.Errorf("%s mau 400, dapat %d", q, st)
		}
	}
	ids := make([]string, 51)
	for i := range ids {
		ids[i] = "01930000-0000-7000-8000-000000000001"
	}
	if st, _ := call("pens", "?ids="+strings.Join(ids, ","), farm); st != 400 {
		t.Fatalf("ids > 50 mau 400, dapat %d", st)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("pendaftaran ganda harus panic")
			}
		}()
		reg.Register("pens", LookupFunc{Fn: nil})
	}()
	for _, bad := range []string{"Pens", "pens_x", "-a", "a--b", ""} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("nama %q harus ditolak", bad)
				}
			}()
			reg.Register(bad, LookupFunc{})
		}()
	}
	if n := reg.Names(); len(n) != 1 || n[0] != "pens" {
		t.Fatalf("Names: %v", n)
	}
}

// Foto bukti kematian memakai izin pelapor (mortality.manage), bukan livestock.manage: ABK mencatat kematian tanpa izin
// mengubah ternak. PDF dipakai sebagai masukan supaya permintaan yang lolos izin berhenti di validasi, sebelum database.
func TestIzinUnggahBuktiKematian(t *testing.T) {
	s := &Service{}
	pdf := []byte("%PDF-1.4\nx")
	status := func(purpose string, perms ...string) int {
		t.Helper()
		_, err := s.CreateUpload(context.Background(), principal("abk", perms...), UploadInput{Purpose: purpose, File: pdf, FileParts: 1})
		return apperr.From(err).Status
	}
	if got := status("mortality_proof", "mortality.manage"); got != 422 {
		t.Fatalf("mortality.manage: mau lolos izin lalu 422 untuk PDF, dapat %d", got)
	}
	if got := status("mortality_proof", "livestock.manage", "mortality.view"); got != 403 {
		t.Fatalf("tanpa mortality.manage: mau 403, dapat %d", got)
	}
	if got := status("livestock_document", "mortality.manage"); got != 403 {
		t.Fatalf("livestock_document tetap butuh livestock.manage: mau 403, dapat %d", got)
	}
}
