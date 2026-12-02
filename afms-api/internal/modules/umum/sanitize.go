package umum

import (
	"bytes"
	"encoding/binary"
	"errors"
)

var errMalformedImage = errors.New("umum: berkas gambar rusak")

// stripMetadata membuang metadata (EXIF termasuk lokasi GPS, XMP, IPTC, komentar, teks PNG) dari gambar.
// Piksel tidak disentuh (tanpa encode ulang). Catatan: orientasi EXIF ikut terbuang — klien wajib memutar
// gambar sebelum mengunggah.
func stripMetadata(contentType string, data []byte) ([]byte, error) {
	switch contentType {
	case "image/jpeg":
		return stripJPEG(data)
	case "image/png":
		return stripPNG(data)
	case "image/webp":
		return stripWebP(data)
	}
	return data, nil
}

func stripJPEG(b []byte) ([]byte, error) {
	if len(b) < 4 || b[0] != 0xFF || b[1] != 0xD8 {
		return nil, errMalformedImage
	}
	out := make([]byte, 0, len(b))
	out = append(out, 0xFF, 0xD8)
	i := 2
	for i < len(b) {
		if b[i] != 0xFF {
			return nil, errMalformedImage
		}
		for i < len(b) && b[i] == 0xFF { // bantalan 0xFF
			i++
		}
		if i >= len(b) {
			return nil, errMalformedImage
		}
		m := b[i]
		i++
		switch {
		case m == 0xD9: // EOI
			out = append(out, 0xFF, 0xD9)
			return out, nil
		case m == 0x01 || (m >= 0xD0 && m <= 0xD7): // tanpa panjang
			out = append(out, 0xFF, m)
			continue
		}
		if i+2 > len(b) {
			return nil, errMalformedImage
		}
		l := int(binary.BigEndian.Uint16(b[i:]))
		if l < 2 || i+l > len(b) {
			return nil, errMalformedImage
		}
		seg := b[i+2 : i+l]
		drop := false
		switch {
		case m == 0xE1: // APP1: EXIF atau XMP
			drop = bytes.HasPrefix(seg, []byte("Exif\x00")) || bytes.HasPrefix(seg, []byte("http://ns.adobe.com/xap/"))
		case m == 0xED: // APP13: Photoshop/IPTC
			drop = true
		case m == 0xFE: // komentar
			drop = true
		}
		if !drop {
			out = append(out, 0xFF, m)
			out = append(out, b[i:i+l]...)
		}
		i += l
		if m == 0xDA { // SOS: sisanya data terkompresi sampai EOI — salin apa adanya
			out = append(out, b[i:]...)
			return out, nil
		}
	}
	return nil, errMalformedImage
}

var pngSig = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

func stripPNG(b []byte) ([]byte, error) {
	if len(b) < 8 || !bytes.Equal(b[:8], pngSig) {
		return nil, errMalformedImage
	}
	out := append(make([]byte, 0, len(b)), pngSig...)
	i := 8
	sawEnd := false
	for i < len(b) {
		if i+12 > len(b) {
			return nil, errMalformedImage
		}
		n := int(binary.BigEndian.Uint32(b[i:]))
		if n < 0 || i+12+n > len(b) {
			return nil, errMalformedImage
		}
		typ := string(b[i+4 : i+8])
		switch typ {
		case "eXIf", "tEXt", "iTXt", "zTXt", "tIME":
		default:
			out = append(out, b[i:i+12+n]...)
		}
		i += 12 + n
		if typ == "IEND" {
			sawEnd = true
			break
		}
	}
	if !sawEnd {
		return nil, errMalformedImage
	}
	return out, nil
}

func stripWebP(b []byte) ([]byte, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return nil, errMalformedImage
	}
	if declared := int(binary.LittleEndian.Uint32(b[4:])) + 8; declared > len(b) || declared < 12 {
		return nil, errMalformedImage // RIFF terpotong
	} else {
		b = b[:declared] // buang sampah setelah RIFF
	}
	out := append(make([]byte, 0, len(b)), b[:12]...)
	i := 12
	for i < len(b) {
		if i+8 > len(b) {
			return nil, errMalformedImage
		}
		fourcc := string(b[i : i+4])
		n := int(binary.LittleEndian.Uint32(b[i+4:]))
		end := i + 8 + n
		if n < 0 || end > len(b) {
			return nil, errMalformedImage
		}
		padded := end + n%2
		if padded > len(b) {
			padded = len(b)
		}
		switch fourcc {
		case "EXIF", "XMP ":
		case "VP8X":
			chunk := append([]byte(nil), b[i:padded]...)
			if n >= 1 {
				chunk[8] &^= 0x08 | 0x04 // bendera EXIF dan XMP
			}
			out = append(out, chunk...)
		default:
			out = append(out, b[i:padded]...)
		}
		i = padded
	}
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8))
	return out, nil
}
