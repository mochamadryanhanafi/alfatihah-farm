package app

import (
	"afms-api/internal/modules/tim"
)

// registerTim memasang modul Tim Kandang (AFMS-701 s.d. AFMS-712): Data ABK, Tugas, Perpindahan, Performa, Gaji
// + lookup jabatan/ABK/master tugas/kategori tugas.
//
// Port yang dirakit koordinator saat integrasi (ports.go di paket tim):
//   - tim.Places   → adaptor ke tabel kandang/blok; bawaan CachePlaces membaca cermin nama tim_place_refs.
//   - tim.FileURLs → URL bertanda tangan penyimpanan berkas; bawaan: tanpa URL (foto = null).
func registerTim(w wireDeps) {
	// Adaptor nyata (nama kandang/blok dari tabel pens/blocks, URL foto bertanda tangan) bila FK lintas domain
	// terpasang; uji modul terisolasi tetap memakai CachePlaces bawaan.
	var places tim.Places
	var files tim.FileURLs
	if ateEnabled(w.DB) {
		places = TimPlaces(w.DB)
		files = TimFileURLs()
	}
	svc := tim.NewService(w.DB, places, files)
	tim.NewHandler(svc).Register(w.Handle)
}
