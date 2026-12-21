package dokumen

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func TestDecodeLogo(t *testing.T) {
	// PNG transparan 800×400 → diperkecil ke 360×180, dengan SMask.
	src := image.NewNRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			if x < 400 {
				src.Set(x, y, color.NRGBA{0xb8, 0x4a, 0x62, 0xff})
			}
		}
	}
	var pb bytes.Buffer
	if err := png.Encode(&pb, src); err != nil {
		t.Fatal(err)
	}
	img, err := decodeLogo(pb.Bytes())
	if err != nil || img.w != 360 || img.h != 180 || img.alpha == nil || len(img.rgb) == 0 {
		t.Fatalf("PNG transparan: %+v, %v", img, err)
	}
	// JPEG buram → tanpa SMask, ukuran asli bila kecil.
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 40, 20)), nil); err != nil {
		t.Fatal(err)
	}
	if img, err := decodeLogo(jb.Bytes()); err != nil || img.w != 40 || img.h != 20 || img.alpha != nil {
		t.Fatalf("JPEG: %+v, %v", img, err)
	}
	// Bukan PNG/JPEG (mis. WebP) → galat; dokumen dicetak tanpa logo.
	if _, err := decodeLogo([]byte("RIFF\x00\x00\x00\x00WEBPVP8 ")); err == nil {
		t.Fatal("WebP/berkas asing mestinya galat")
	}

	// Tertanam di PDF: sumber daya /Im1 di halaman, objek gambar + SMask, digambar di kop.
	m := &docModel{kop: letterhead{name: "Farm Logo"}, title: "INVOICE", number: "INV-1", logo: img}
	m.logo, _ = decodeLogo(pb.Bytes())
	pdf, pages := renderModel(m)
	s := string(pdf)
	for _, w := range []string{"/XObject << /Im1 9 0 R >>", "/Subtype /Image /Width 360 /Height 180", "/SMask 10 0 R", "/ColorSpace /DeviceGray", "/Im1 Do"} {
		if !strings.Contains(s, w) {
			t.Fatalf("PDF tidak memuat %q", w)
		}
	}
	if pages != 1 || !strings.Contains(s, "trailer\n<< /Size 11 ") {
		t.Fatalf("jumlah objek salah (halaman %d)", pages)
	}
}
