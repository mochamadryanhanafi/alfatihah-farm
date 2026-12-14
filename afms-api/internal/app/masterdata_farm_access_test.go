package app

import (
	"testing"
)

// Farm baru dari Master Data langsung muncul di daftar farm pembuatnya (role sama), tidak di daftar pengguna lain.
func TestMdFarmBaruLangsungBisaDiaksesPembuat(t *testing.T) {
	e := mdNew(t)
	r := e.mdWrite("POST", "/v1/master-data/farms", e.super, map[string]any{"name": "Farm Kedua Uji", "short_name": "Kedua"})
	if r.Status != 201 {
		t.Fatalf("buat farm: %d %v", r.Status, r.Body)
	}
	newID, _ := mdData(t, r)["id"].(string)

	has := func(token string) bool {
		for _, f := range mdRows(t, e.do("GET", "/v1/farms", token, nil, nil)) {
			if f.(map[string]any)["id"] == newID {
				return true
			}
		}
		return false
	}
	if !has(e.super) {
		t.Fatal("pembuat harus langsung menjadi anggota farm baru")
	}
	if has(e.manager) || has(e.abk) {
		t.Fatal("pengguna lain tidak boleh otomatis mendapat akses farm baru")
	}
	// Role di farm baru = role di farm aktif (bukan eskalasi).
	var same bool
	if err := e.app.DB.Pool().QueryRow(t.Context(), `SELECT (SELECT role_id FROM farm_members m JOIN users u ON u.id = m.user_id
		WHERE u.email = 'superadmin@afms.test' AND m.farm_id = $1) =
		(SELECT role_id FROM farm_members m JOIN users u ON u.id = m.user_id WHERE u.email = 'superadmin@afms.test' AND m.farm_id = $2)`,
		newID, DevFarmID).Scan(&same); err != nil {
		t.Fatal(err)
	}
	if !same {
		t.Fatal("role di farm baru harus sama dengan role di farm aktif")
	}
}
