package app

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
)

// Data contoh dev modul Ternak: kecil tapi koheren (12 ekor, 1 episode karantina, 1 catatan kesehatan).
// ID rujukan lintas domain (kandang, blok, supplier, mitra, pegawai) mengikuti dummy-data/_shared.json;
// ID milik modul ini memakai rentang 10000–19999 dummy-data/02-ternak. Seed hanya menyentuh tabel milik Ternak.

func tkSid(n int) string { return fmt.Sprintf("01930000-0000-7000-8000-%012d", n) }

type tkRef struct{ id, name string }

var (
	tkPens   = []tkRef{{tkSid(101), "Kandang 1"}, {tkSid(102), "Kandang 2"}, {tkSid(103), "Kandang 3"}}
	tkBlocks = []struct {
		id, pen, code string
		quarantine    bool
		capacity      int
	}{
		{tkSid(201), tkSid(101), "A1", false, 12}, {tkSid(202), tkSid(101), "A2", false, 12}, {tkSid(203), tkSid(101), "B1", false, 12}, {tkSid(204), tkSid(101), "B2", false, 12},
		{tkSid(211), tkSid(102), "A1", false, 12}, {tkSid(212), tkSid(102), "A2", false, 12}, {tkSid(213), tkSid(102), "B1", false, 12}, {tkSid(214), tkSid(102), "B2", false, 12},
		{tkSid(221), tkSid(103), "A1", false, 8}, {tkSid(222), tkSid(103), "A2", false, 8}, {tkSid(223), tkSid(103), "B1", false, 8}, {tkSid(224), tkSid(103), "B2", true, 8},
	}
	tkSuppliers = []tkRef{{tkSid(3001), "CV Sumber Ternak Makmur"}, {tkSid(3002), "CV Maju Berkah"}}
	tkPartners  = []tkRef{{tkSid(4001), "Pak Yusuf"}, {tkSid(4002), "Pak Hasan"}}
	tkEmployees = []tkRef{{tkSid(5001), "Dimas Aryanto"}, {tkSid(5002), "Eko Saputra"}, {tkSid(5003), "Fajar Nugroho"}, {tkSid(5004), "Galih Ramadhan"}, {tkSid(5005), "Hendra Kusuma"}}
	tkMedicines = []tkRef{{tkSid(10121), "B-Kompleks"}, {tkSid(20107), "B-Kompleks"}, {tkSid(10124), "Povidone Iodine"}}

	tkBreeds    = []tkRef{{tkSid(10101), "Garut"}, {tkSid(10102), "Ekor Gemuk"}, {tkSid(10103), "Dorper"}}
	tkTreatment = []tkRef{{tkSid(10111), "Pengobatan"}, {tkSid(10112), "Pemeriksaan"}, {tkSid(10113), "Health Clearance"}, {tkSid(10114), "Obat Cacing"},
		{tkSid(10115), "Potong Kuku"}, {tkSid(10116), "Vitamin"}, {tkSid(10117), "Vaksinasi"}}
	tkComplaints = []tkRef{{tkSid(10131), "Nafsu makan turun"}, {tkSid(10132), "Diare"}, {tkSid(10133), "Kembung"}, {tkSid(10134), "Batuk"},
		{tkSid(10135), "Pincang"}, {tkSid(10136), "Demam"}, {tkSid(10137), "Mata berair"}}

	// ternak contoh: eartag, kelamin, blok, bobot awal & terakhir (g) — dari _shared.json animals[0:12].
	tkAnimals = []struct {
		eartag, sex, pen, block string
		initial, last           int64
	}{
		{"DMB-0090", "female", tkSid(101), tkSid(201), 18000, 26000}, {"DMB-0091", "male", tkSid(101), tkSid(202), 25000, 31000},
		{"DMB-0092", "male", tkSid(101), tkSid(203), 18000, 36000}, {"DMB-0093", "female", tkSid(101), tkSid(204), 25000, 41000},
		{"DMB-0094", "male", tkSid(102), tkSid(211), 18000, 46000}, {"DMB-0095", "male", tkSid(102), tkSid(212), 25000, 29000},
		{"DMB-0096", "female", tkSid(102), tkSid(213), 18000, 34000}, {"DMB-0097", "male", tkSid(102), tkSid(214), 25000, 39000},
		{"DMB-0098", "male", tkSid(103), tkSid(221), 18000, 44000}, {"DMB-0099", "female", tkSid(103), tkSid(222), 25000, 27000},
		{"DMB-0100", "male", tkSid(103), tkSid(223), 18000, 32000}, {"DMB-0101", "male", tkSid(103), tkSid(224), 25000, 37000},
	}
)

func seedTernak(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID
	exec := func(sql string, args ...any) error {
		_, err := q.Exec(ctx, sql, args...)
		return err
	}
	for _, b := range tkBreeds {
		if err := exec(`INSERT INTO breeds (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, b.id, farm, b.name); err != nil {
			return err
		}
	}
	for i, t := range tkTreatment {
		if err := exec(`INSERT INTO treatment_types (id, farm_id, name, sort_order) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, t.id, farm, t.name, i); err != nil {
			return err
		}
	}
	for _, c := range tkComplaints {
		if err := exec(`INSERT INTO health_complaints (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, c.id, farm, c.name); err != nil {
			return err
		}
	}
	entry := time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC)
	routine := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	sick := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	for i, a := range tkAnimals {
		lid := tkSid(1001 + i)
		quarantined := a.block == tkSid(224)
		supplier := tkSuppliers[i%2]
		officer := tkEmployees[i%len(tkEmployees)]
		if err := exec(`INSERT INTO livestock (id, farm_id, eartag, sex, breed_id, status, condition, origin, supplier_id, entry_date, initial_weight_g,
				last_weight_g, last_weighed_on, pen_id, block_id, located_since, is_quarantined)
			VALUES ($1, $2, $3, $4, $5, 'active', $6, 'purchase', $7, $8, $9, $10, $11, $12, $13, $8, false) ON CONFLICT DO NOTHING`,
			lid, farm, a.eartag, a.sex, tkBreeds[i%3].id, map[bool]string{true: "sick", false: "healthy"}[quarantined], supplier.id, entry, a.initial, a.last, routine,
			a.pen, a.block); err != nil {
			return err
		}
		if err := exec(`INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_id, officer_name, seq_at, created_at)
			VALUES ($1, $2, $3, $4, 'initial', $5, $6, $7, $4::date::timestamptz, $4::date::timestamptz) ON CONFLICT DO NOTHING`, tkSid(12001+i), farm, lid, entry, a.initial, officer.id, officer.name); err != nil {
			return err
		}
		if err := exec(`INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_id, officer_name, seq_at, created_at)
			VALUES ($1, $2, $3, $4, 'routine', $5, $6, $7, $4::date::timestamptz, $4::date::timestamptz) ON CONFLICT DO NOTHING`, tkSid(12101+i), farm, lid, routine, a.last, officer.id, officer.name); err != nil {
			return err
		}
		if err := exec(`INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, to_pen_id, to_block_id) VALUES ($1, $2, $3, 'intake', $4, $5, $6) ON CONFLICT DO NOTHING`,
			tkSid(11101+i), farm, lid, entry, a.pen, a.block); err != nil {
			return err
		}
		if err := exec(`INSERT INTO livestock_intakes (id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name, placement_pen_id, placement_block_id)
			VALUES ($1, $2, $3, $4, $5, 'purchase', $6, $7, $8, $9) ON CONFLICT DO NOTHING`, tkSid(11001+i), farm, lid, entry, a.initial, supplier.id, supplier.name, a.pen, a.block); err != nil {
			return err
		}
		if quarantined {
			// DMB-0101: sakit, masuk karantina dari B1 (blok asal) ke B2 (blok karantina) pada 9 Nov 2026.
			if err := exec(`INSERT INTO quarantines (id, farm_id, livestock_id, status, source, quarantine_pen_id, quarantine_block_id, origin_pen_id, origin_block_id,
					start_date, complaint, officer_id, officer_name)
				VALUES ($1, $2, $3, 'active', 'health_record', $4, $5, $4, $6, $7, 'Nafsu makan turun', $8, $9) ON CONFLICT DO NOTHING`,
				tkSid(10501), farm, lid, a.pen, a.block, tkSid(223), sick, officer.id, officer.name); err != nil {
				return err
			}
			if err := exec(`UPDATE livestock SET is_quarantined = true, active_quarantine_id = $2, located_since = $3 WHERE id = $1 AND NOT is_quarantined`, lid, tkSid(10501), sick); err != nil {
				return err
			}
			if err := exec(`INSERT INTO health_records (id, farm_id, livestock_id, date, treatment_type_id, complaint, action, medicine_item_id, medicine_name, dose, result_notes,
					officer_id, officer_name, status_after, quarantine_id, recorded_by_name, created_at)
				VALUES ($1, $2, $3, $4, $5, 'Nafsu makan turun', 'Suntik vitamin', $6, 'B-Kompleks', '2 ml', 'Dipantau ulang besok pagi.', $7, $8, 'quarantine', $9, $8, $4::date::timestamptz) ON CONFLICT DO NOTHING`,
				tkSid(10426), farm, lid, sick, tkSid(10111), tkSid(20107), officer.id, officer.name, tkSid(10501)); err != nil {
				return err
			}
			if err := exec(`INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, from_pen_id, from_block_id, to_pen_id, to_block_id) VALUES ($1, $2, $3, 'transfer_in', $4, $5, $6, $5, $7) ON CONFLICT DO NOTHING`,
				tkSid(11139), farm, lid, sick, a.pen, tkSid(223), a.block); err != nil {
				return err
			}
		}
	}
	return nil
}
