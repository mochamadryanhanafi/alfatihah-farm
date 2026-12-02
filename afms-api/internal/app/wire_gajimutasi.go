package app

import (
	"context"

	"afms-api/internal/modules/gajimutasi"
	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/tim"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "gajimutasi": orkestrator tulis lintas domain di sekitar Tim/Kandang.
//
//   - Gaji tulis (payroll.Create/Update/Cancel, employee.UpdateSalary): memakai tim.Service (berkas baru
//     payroll_write.go/handler_gaji.go di paket tim); biaya gaji diposting/dibalik lewat expense.PostSystem/VoidSystem.
//   - Mutasi lama (transfer.Receive/Complete): paket gajimutasi, port kandang.Livestock yang sama dengan modul Kandang.
func registerGajiMutasi(w wireDeps) {
	// Tim: adaptor nyata bila FK lintas domain terpasang (sama dengan registerTim); uji modul terisolasi memakai bawaan.
	var places tim.Places
	var files tim.FileURLs
	if ateEnabled(w.DB) {
		places = TimPlaces(w.DB)
		files = TimFileURLs()
	}
	tim.NewHandler(tim.NewService(w.DB, places, files)).RegisterGaji(w.Handle)

	gajimutasi.NewHandler(gajimutasi.NewService(w.DB, gmLivestock(w.DB))).Register(w.Handle)
}

// gmLivestock memilih port Ternak yang SAMA dengan yang dipakai registerKandang: adaptor nyata bila FK lintas domain
// terpasang, selain itu fake memori milik modul Kandang untuk basis data ini (uji terisolasi).
func gmLivestock(d *db.DB) kandang.Livestock {
	if ateEnabled(d) && kandangLivestockAdapter != nil {
		if l := kandangLivestockAdapter(d); l != nil {
			return l
		}
	}
	if m, ok := kandangFakes.Load(d); ok {
		return m.(*kandangMemory).Livestock
	}
	return kandang.NewMemoryLivestock()
}

// seedGajiMutasi sengaja kosong: slip gaji dan mutasi Dikirim contoh akan mengubah hitungan data dev yang sudah
// diasersi uji modul lain (kandidat mutasi, bulan gaji tersedia). Uji membuat datanya sendiri.
func seedGajiMutasi(ctx context.Context, d *db.DB) error { return nil }
