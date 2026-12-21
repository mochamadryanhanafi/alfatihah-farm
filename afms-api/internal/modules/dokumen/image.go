package dokumen

import (
	"bytes"
	"compress/zlib"
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // logo JPEG
	_ "image/png"  // logo PNG
)

// LogoLoader membaca isi berkas unggahan logo milik farm (port; dirakit di internal/app dari modul umum).
// Galat/nil = dokumen dicetak tanpa logo.
type LogoLoader func(ctx context.Context, farmID, uploadID string) ([]byte, error)

// pdfImage adalah gambar siap tanam: RGB 8-bit terkompresi Flate, ditambah alpha (SMask) bila ada transparansi.
type pdfImage struct {
	w, h  int
	rgb   []byte // zlib
	alpha []byte // zlib; nil = buram penuh
}

// logoMaxPx: sisi terpanjang logo setelah diperkecil (±180 dpi pada lebar cetak 2 cm–5 cm; berkas tetap kecil).
const logoMaxPx = 360

// decodeLogo mengubah PNG/JPEG menjadi pdfImage. Format lain (mis. WebP) → galat; dokumen tetap dicetak tanpa logo.
func decodeLogo(b []byte) (*pdfImage, error) {
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("dokumen: logo tidak dapat dibaca: %w", err)
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return nil, fmt.Errorf("dokumen: logo kosong")
	}
	w, h := sw, sh
	if max(w, h) > logoMaxPx {
		if w >= h {
			w, h = logoMaxPx, max(1, sh*logoMaxPx/sw)
		} else {
			w, h = max(1, sw*logoMaxPx/sh), logoMaxPx
		}
	}
	rgbRaw := make([]byte, 0, w*h*3)
	aRaw := make([]byte, 0, w*h)
	opaque := true
	// Perkecil dengan rata-rata kotak (box filter) dalam ruang warna premultiplied; hasil di-unpremultiply.
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, max((y+1)*sh/h, y*sh/h+1)
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, max((x+1)*sw/w, x*sw/w+1)
			var r, g, bl, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := src.At(sb.Min.X+xx, sb.Min.Y+yy).RGBA() // 16-bit, premultiplied
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			r, g, bl, a = r/n, g/n, bl/n, a/n
			if a < 0xffff {
				opaque = false
			}
			if a > 0 {
				r, g, bl = r*0xffff/a, g*0xffff/a, bl*0xffff/a
			} else {
				r, g, bl = 0xffff, 0xffff, 0xffff // piksel transparan penuh: putih (tak terlihat karena SMask)
			}
			rgbRaw = append(rgbRaw, byte(r>>8), byte(g>>8), byte(bl>>8))
			aRaw = append(aRaw, byte(a>>8))
		}
	}
	img := &pdfImage{w: w, h: h, rgb: deflate(rgbRaw)}
	if !opaque {
		img.alpha = deflate(aRaw)
	}
	return img, nil
}

func deflate(b []byte) []byte {
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	_, _ = zw.Write(b)
	_ = zw.Close()
	return buf.Bytes()
}
