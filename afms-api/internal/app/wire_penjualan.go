package app

import (
	"afms-api/internal/modules/penjualan"
)

// penjualanPorts adalah port lintas domain modul Penjualan (ternak, stok/karkas, pendapatan, notifikasi, berkas).
// Nil (bawaan) = "dunia kosong" (penjualan.NoopPorts): customer, jasa, baris custom/jasa, invoice, pembayaran, dan
// surat jalan berjalan penuh; baris ternak/produk/karkas ditolak karena sumbernya belum terhubung.
// TODO(integrasi): koordinator mengisi adaptor SQL/pemanggilan modul sebenarnya di sini (lihat laporan modul penjualan
// untuk daftar port + semantiknya). Uji internal/app/penjualan_test.go menggantinya dengan fake.
var penjualanPorts func() penjualan.Ports

// Dimiliki oleh agen modul "penjualan". 43 endpoint docs/endpoints/05-penjualan.md.
func registerPenjualan(w wireDeps) {
	ports := penjualan.Ports{}
	if penjualanPorts != nil {
		ports = penjualanPorts()
	}
	h := penjualan.NewHandler(penjualan.NewService(w.DB, ports))
	for _, b := range h.Bindings() {
		w.Handle(b.Method, b.Path, b.Fn)
	}
}
