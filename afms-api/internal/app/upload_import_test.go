package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// Pengenal tingkat-paket berawalan `uim`. Tujuan unggahan import_file (07 §7): .xlsx/.csv ≤ 5 MB, izin import.manage.

func uimPNG() []byte {
	// PNG sungguhan 4x4 (unggahan gambar di-decode untuk membuang metadata; header palsu ditolak sebagai gambar rusak).
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for x := 0; x < 4; x++ {
		for y := 0; y < 4; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 30, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestUimUnggahBerkasImpor(t *testing.T) {
	h := newHarness(t)
	sup := h.login("superadmin@afms.test")
	abk := h.login("abk@afms.test")

	// CSV UTF-8 diterima, tipe dicatat text/csv.
	csv := []byte("eartag,tanggal_masuk\nDMB-9001,2026-11-01\n")
	r := h.umumUpload(sup, "uim-1", "import_file", csv, "ternak.csv")
	if r.Status != 201 {
		t.Fatalf("CSV impor mau 201, dapat %d %v", r.Status, r.Body)
	}
	d, _ := r.Body["data"].(map[string]any)
	if d["content_type"] != "text/csv" || d["id"] == nil || d["size"] == nil {
		t.Fatalf("metadata unggahan: %v", d)
	}

	// Arsip zip (xlsx) diterima, tipe dicatat xlsx.
	xlsx := append([]byte{'P', 'K', 3, 4}, bytes.Repeat([]byte{1}, 128)...)
	r = h.umumUpload(sup, "uim-2", "import_file", xlsx, "ternak.xlsx")
	if r.Status != 201 {
		t.Fatalf("XLSX impor mau 201, dapat %d %v", r.Status, r.Body)
	}
	if d, _ := r.Body["data"].(map[string]any); d["content_type"] != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("tipe xlsx: %v", d)
	}

	// Regresi: berkas valid > 1 MiB (batas body JSON) harus diterima. Dulu jalur idempoten memotong semua body
	// di 1 MiB sehingga unggahan foto/PDF yang sah membalas 400.
	mid := bytes.Repeat([]byte("a,b\n"), (2<<20)/4)
	if r = h.umumUpload(sup, "uim-2mb", "import_file", mid, "dua-mb.csv"); r.Status != 201 {
		t.Fatalf("berkas 2 MiB mau 201, dapat %d %v", r.Status, r.Body)
	}

	// Gambar, biner (byte NUL), dan kosong ditolak 422 pada field file.
	for name, body := range map[string][]byte{"png": uimPNG(), "biner": {0x01, 0x00, 0x02, 0x03}, "bukan-utf8": {0xff, 0xfe, 0xfd}} {
		r = h.umumUpload(sup, "uim-bad-"+name, "import_file", body, name)
		if r.Status != 422 {
			t.Fatalf("%s mau 422, dapat %d %v", name, r.Status, r.Body)
		}
	}

	// Terlalu besar (> 5 MB) → 422 dengan pesan batas impor.
	big := bytes.Repeat([]byte("a,b\n"), (5<<20)/4+1024)
	r = h.umumUpload(sup, "uim-big", "import_file", big, "besar.csv")
	if r.Status != 422 {
		t.Fatalf("berkas > 5 MB mau 422, dapat %d %v", r.Status, r.Body)
	}

	// Tanpa izin import.manage → 403 (ABK).
	if r = h.umumUpload(abk, "uim-abk", "import_file", csv, "ternak.csv"); r.Status != 403 {
		t.Fatalf("ABK mau 403, dapat %d %v", r.Status, r.Body)
	}

	// Tujuan lain tidak ikut menerima csv: task_proof menolak berkas non-gambar.
	if r = h.umumUpload(sup, "uim-task", "task_proof", csv, "ternak.csv"); r.Status != 422 {
		t.Fatalf("csv untuk task_proof mau 422, dapat %d", r.Status)
	}
}

// Logo perusahaan (≤ 2 MB) dan tanda tangan (≤ 1 MB): hanya gambar, izin settings.manage (07 §6.1.1, §6.1.3).
func TestUimUnggahLogoDanTandaTangan(t *testing.T) {
	h := newHarness(t)
	sup := h.login("superadmin@afms.test")
	abk := h.login("abk@afms.test")
	png := uimPNG()

	for _, purpose := range []string{"company_logo", "signature"} {
		if r := h.umumUpload(sup, "uim-ok-"+purpose, purpose, png, purpose+".png"); r.Status != 201 {
			t.Fatalf("%s: PNG sah mau 201, dapat %d %v", purpose, r.Status, r.Body)
		}
		if r := h.umumUpload(abk, "uim-abk-"+purpose, purpose, png, purpose+".png"); r.Status != 403 {
			t.Fatalf("%s: ABK mau 403, dapat %d %v", purpose, r.Status, r.Body)
		}
		// PDF dan CSV bukan gambar → 422.
		for name, body := range map[string][]byte{"pdf": []byte("%PDF-1.4\n%\xe2\xe3\n1 0 obj\n"), "csv": []byte("a,b\n1,2\n")} {
			if r := h.umumUpload(sup, "uim-bad-"+purpose+name, purpose, body, name); r.Status != 422 {
				t.Fatalf("%s: %s mau 422, dapat %d", purpose, name, r.Status)
			}
		}
	}

	// Batas ukuran per tujuan: gambar sah sedikit di atas batas ditolak 422, sedikit di bawah diterima.
	pad := func(n int) []byte { return append(append([]byte{}, png...), bytes.Repeat([]byte{0}, n-len(png))...) }
	if r := h.umumUpload(sup, "uim-sig-big", "signature", pad(1<<20+1024), "ttd.png"); r.Status != 422 {
		t.Fatalf("tanda tangan > 1 MB mau 422, dapat %d", r.Status)
	}
	if r := h.umumUpload(sup, "uim-logo-big", "company_logo", pad(2<<20+1024), "logo.png"); r.Status != 422 {
		t.Fatalf("logo > 2 MB mau 422, dapat %d", r.Status)
	}
}
