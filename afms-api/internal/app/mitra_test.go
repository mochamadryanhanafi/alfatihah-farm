package app

// Uji modul Mitra (tulis): 15 endpoint di wire_mitra.go. Memakai testdb.NewIntegration (FK lintas domain utuh =
// skema produksi) + aplikasi penuh (NewWithDB), sehingga ternak, invoice, dan biaya nyata ikut perhitungan settlement.
// Pengenal berawalan "mt".

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/mitra"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

var mtKeySeq atomic.Int64

func mtKey() map[string]string {
	return map[string]string{"Idempotency-Key": fmt.Sprintf("mt-%d-%d", time.Now().UnixNano(), mtKeySeq.Add(1))}
}

type mtEnv struct {
	t                *testing.T
	d                *db.DB
	h                *harness
	fi, mgr, abk, sa string
	nofin            string // partner.manage + settlement.* tanpa finance.view
	n                int
}

func newMtEnv(t *testing.T) *mtEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { penjualanPorts = nil })
	e := &mtEnv{t: t, d: d, h: &harness{t: t, app: a}}
	e.fi, e.mgr, e.abk, e.sa = e.h.login("finance@afms.test"), e.h.login("manager@afms.test"), e.h.login("abk@afms.test"), e.h.login("superadmin@afms.test")
	e.nofin = e.roleUser("mt_nofin", "mt-nofin@afms.test", "partner.view", "partner.manage", "settlement.view", "settlement.manage")
	return e
}

func (e *mtEnv) roleUser(code, email string, perms ...string) string {
	e.t.Helper()
	ctx := context.Background()
	p := e.d.Pool()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		e.t.Fatal(err)
	}
	var rid string
	if err := p.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true) RETURNING id`, id.New(), code).Scan(&rid); err != nil {
		e.t.Fatal(err)
	}
	for _, perm := range perms {
		e.sql(`INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, perm)
	}
	uid := id.New()
	e.sql(`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, code, email, hash)
	e.sql(`INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, rid)
	return e.h.login(email)
}

func (e *mtEnv) sql(q string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Pool().Exec(context.Background(), q, args...); err != nil {
		e.t.Fatalf("sql: %v\n%s", err, q)
	}
}

func (e *mtEnv) scalar(q string, args ...any) string {
	e.t.Helper()
	var s *string
	if err := e.d.Pool().QueryRow(context.Background(), q, args...).Scan(&s); err != nil {
		e.t.Fatalf("scalar: %v\n%s", err, q)
	}
	if s == nil {
		return ""
	}
	return *s
}

func (e *mtEnv) do(method, path, tok string, body any) resp {
	e.t.Helper()
	var hdr map[string]string
	if method == "POST" {
		hdr = mtKey()
	}
	return e.h.do(method, path, tok, body, hdr)
}

func (e *mtEnv) must(r resp, status int, what string) resp {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: mau %d, dapat %d: %v", what, status, r.Status, r.Body)
	}
	return r
}

// mtJ menelusuri JSON: kunci peta (string) atau indeks larik (int).
func mtJ(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = m[k]
		case int:
			a, ok := v.([]any)
			if !ok || k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

func mtS(v any, path ...any) string  { s, _ := mtJ(v, path...).(string); return s }
func mtF(v any, path ...any) float64 { f, _ := mtJ(v, path...).(float64); return f }

// mtFieldMsgs mengembalikan {field: pesan} dari galat 422.
func mtFieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	for _, f := range mtJ(r.Body, "error", "fields").([]any) {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}

func (e *mtEnv) wantField(r resp, status int, code, field, msg string) {
	e.t.Helper()
	if r.Status != status || errCode(r) != code {
		e.t.Fatalf("mau %d %s, dapat %d %s: %v", status, code, r.Status, errCode(r), r.Body)
	}
	if field == "" {
		return
	}
	got, ok := mtFieldMsgs(r)[field]
	if !ok || (msg != "" && got != msg) {
		e.t.Fatalf("field %q: mau %q, dapat %q (semua: %v)", field, msg, got, mtFieldMsgs(r))
	}
}

func mtDay(offset int) string {
	return httpx.FormatDate(time.Now().In(httpx.Jakarta).AddDate(0, 0, offset))
}

func (e *mtEnv) newPartner(name, scheme string) string {
	e.t.Helper()
	r := e.must(e.do("POST", "/v1/partners", e.fi, map[string]any{"name": name, "scheme": scheme}), 201, "buat mitra "+name)
	return mtS(r.Body, "data", "id")
}

func (e *mtEnv) livestock(partnerID, eartag string, entryOffset int) string {
	e.t.Helper()
	lid := id.New()
	e.sql(`INSERT INTO livestock (id, farm_id, eartag, sex, origin, partner_id, entry_date, initial_weight_g, last_weight_g, pen_id, status)
		VALUES ($1, $2, $3, 'male', 'partner_consignment', $4, $5, 30000, 32000, $6, 'active')`, lid, DevFarmID, eartag, partnerID, mtDay(entryOffset), seedPen1)
	return lid
}

func (e *mtEnv) ledgerBalance(partnerID string) float64 {
	e.t.Helper()
	r := e.must(e.do("GET", "/v1/partners/"+partnerID+"/ledger", e.fi, nil), 200, "ledger")
	return mtF(r.Body, "summary", "balance_amount")
}

func (e *mtEnv) partnerStatus(partnerID string) string {
	e.t.Helper()
	return mtS(e.must(e.do("GET", "/v1/partners/"+partnerID, e.fi, nil), 200, "detail mitra").Body, "data", "status")
}

// ---------------------------------------------------------------------------------------------------------

func TestMtRuteTerdaftar(t *testing.T) {
	e := newMtEnv(t)
	n := 0
	for _, rt := range designedRoutes {
		if strings.HasPrefix(rt.Handler, "partner.") {
			n++
			if !e.h.app.Router.Implemented(rt) {
				t.Errorf("rute %s %s (%s) masih stub 501", rt.Method, rt.Path, rt.Handler)
			}
		}
	}
	if n != 20 { // 5 baca (keuangan) + 15 tulis (mitra)
		t.Errorf("jumlah rute partner.* = %d, mau 20", n)
	}
}

func TestMtMitraCRUD(t *testing.T) {
	e := newMtEnv(t)
	body := map[string]any{"name": "Pak Mitra Baru", "scheme": "profit_sharing", "pic_name": "Budi", "phone": "0812-3456-7890", "email": "budi@example.id",
		"address": "Jl. Contoh 1", "notes": "Catatan", "bank_account": map[string]any{"bank_name": "BRI", "account_number": "0123-45-678", "account_holder": "Budi"}}
	r := e.must(e.do("POST", "/v1/partners", e.fi, body), 201, "buat mitra")
	pid := mtS(r.Body, "data", "id")
	if mtS(r.Body, "data", "code") != "MTR-004" || mtS(r.Body, "data", "status") != "active" || mtF(r.Body, "data", "version") != 1 ||
		mtS(r.Body, "data", "bank_account", "bank_name") != "BRI" || mtJ(r.Body, "data", "liability_amount") == nil {
		t.Fatalf("respons buat: %v", r.Body)
	}

	// Galat validasi: semua field sekaligus, pesan persis kontrak.
	r = e.do("POST", "/v1/partners", e.fi, map[string]any{})
	e.wantField(r, 422, "validation_failed", "name", "Nama mitra wajib diisi.")
	if mtFieldMsgs(r)["scheme"] != "Skema pembayaran wajib dipilih." {
		t.Fatalf("galat scheme: %v", mtFieldMsgs(r))
	}
	r = e.do("POST", "/v1/partners", e.fi, map[string]any{"name": "X", "scheme": "custody", "phone": "123", "email": "bukan-email", "pic_name": strings.Repeat("a", 101),
		"address": strings.Repeat("a", 301), "notes": strings.Repeat("a", 501), "bank_account": map[string]any{"account_number": "ABC"}})
	e.wantField(r, 422, "validation_failed", "phone", "Nomor telepon tidak valid.")
	for f, m := range map[string]string{"email": "Format email tidak valid.", "pic_name": "Nama PIC terlalu panjang.", "address": "Alamat terlalu panjang.",
		"notes": "Catatan terlalu panjang.", "bank_account.account_number": "Nomor rekening tidak valid."} {
		if mtFieldMsgs(r)[f] != m {
			t.Errorf("galat %s: %q", f, mtFieldMsgs(r)[f])
		}
	}
	e.wantField(e.do("POST", "/v1/partners", e.fi, map[string]any{"name": "X", "scheme": "lain"}), 422, "validation_failed", "scheme", "Skema pembayaran wajib dipilih.")

	// Nama ganda (tak peka huruf).
	e.wantField(e.do("POST", "/v1/partners", e.fi, map[string]any{"name": "pak mitra BARU", "scheme": "custody"}), 409, "duplicate", "", "")
	if r := e.do("POST", "/v1/partners", e.fi, map[string]any{"name": "pak mitra BARU", "scheme": "custody"}); mtS(r.Body, "error", "message") != "Nama mitra sudah dipakai." {
		t.Errorf("pesan duplikat: %v", r.Body)
	}

	// Izin: manajer (partner.view saja) dan ABK ditolak; tanpa token 401.
	e.wantField(e.do("POST", "/v1/partners", e.mgr, map[string]any{"name": "Y", "scheme": "custody"}), 403, "forbidden", "", "")
	e.wantField(e.do("POST", "/v1/partners", e.abk, map[string]any{"name": "Y", "scheme": "custody"}), 403, "forbidden", "", "")
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.abk, map[string]any{"version": 1}), 403, "forbidden", "", "")
	e.wantField(e.do("POST", "/v1/partners", "", map[string]any{"name": "Y", "scheme": "custody"}), 401, "unauthenticated", "", "")

	// Tanpa finance.view: bank_account tetap tampil (partner.manage), uang hilang dari respons.
	r = e.must(e.do("PATCH", "/v1/partners/"+pid, e.nofin, map[string]any{"version": 1, "pic_name": "Siti"}), 200, "ubah tanpa finance.view")
	if mtJ(r.Body, "data", "liability_amount") != nil || mtJ(r.Body, "data", "position", "liability_amount") != nil || mtJ(r.Body, "data", "bank_account") == nil {
		t.Fatalf("respons tanpa finance.view: %v", r.Body)
	}
	if mtF(r.Body, "data", "version") != 2 || mtS(r.Body, "data", "pic_name") != "Siti" {
		t.Fatalf("PATCH tidak menaikkan versi: %v", r.Body)
	}

	// PATCH: versi wajib / basi; bank_account null mengosongkan; nama ganda.
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"pic_name": "A"}), 422, "validation_failed", "version", "Field version wajib diisi.")
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 1, "pic_name": "A"}), 409, "stale_version", "", "")
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 2, "name": "Pak Yusuf"}), 409, "duplicate", "", "")
	r = e.must(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 2, "bank_account": nil, "phone": nil}), 200, "kosongkan rekening")
	if mtJ(r.Body, "data", "bank_account") != nil || mtJ(r.Body, "data", "phone") != nil || mtF(r.Body, "data", "version") != 3 {
		t.Fatalf("kosongkan: %v", r.Body)
	}
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 3, "status": "settled"}), 400, "bad_request", "", "") // status dihitung server
	e.wantField(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 3, "name": nil}), 422, "validation_failed", "name", "Nama mitra wajib diisi.")

	// Skema boleh berubah selama tak ada kontrak aktif; ditolak bila ada.
	r = e.must(e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 3, "scheme": "custody"}), 200, "ganti skema")
	if mtS(r.Body, "data", "scheme") != "custody" {
		t.Fatal("skema tidak berubah")
	}
	e.must(e.do("POST", "/v1/partners/"+pid+"/contracts", e.fi, map[string]any{"start_date": mtDay(-10), "end_date": mtDay(10)}), 201, "kontrak titip")
	r = e.do("PATCH", "/v1/partners/"+pid, e.fi, map[string]any{"version": 4, "scheme": "profit_sharing"})
	e.wantField(r, 409, "state_conflict", "", "")
	if mtS(r.Body, "error", "message") != "Skema tidak dapat diubah selama ada kontrak aktif." {
		t.Errorf("pesan skema: %v", r.Body)
	}

	// Idempoten: kunci sama → satu mitra saja, respons sama.
	key := map[string]string{"Idempotency-Key": "mt-idem-partner-1"}
	r1 := e.h.do("POST", "/v1/partners", e.fi, map[string]any{"name": "Mitra Idempoten", "scheme": "custody"}, key)
	r2 := e.h.do("POST", "/v1/partners", e.fi, map[string]any{"name": "Mitra Idempoten", "scheme": "custody"}, key)
	if r1.Status != 201 || r2.Status != 201 || mtS(r1.Body, "data", "id") != mtS(r2.Body, "data", "id") ||
		e.scalar(`SELECT count(*)::text FROM partners WHERE name = 'Mitra Idempoten'`) != "1" {
		t.Fatalf("idempotensi: %d %d %v", r1.Status, r2.Status, r2.Body)
	}

	// Konkurensi: nama sama dibuat paralel → tepat satu berhasil.
	var wg sync.WaitGroup
	var ok, dup atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.h.do("POST", "/v1/partners", e.fi, map[string]any{"name": "Mitra Balapan", "scheme": "custody"}, mtKey())
			switch {
			case r.Status == 201:
				ok.Add(1)
			case r.Status == 409 && errCode(r) == "duplicate":
				dup.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 1 || dup.Load() != 5 {
		t.Fatalf("balapan nama: sukses=%d duplikat=%d", ok.Load(), dup.Load())
	}
	// Nomor MTR unik walau dibuat paralel.
	if e.scalar(`SELECT count(DISTINCT code)::text FROM partners WHERE farm_id = $1`, DevFarmID) != e.scalar(`SELECT count(*)::text FROM partners WHERE farm_id = $1`, DevFarmID) {
		t.Fatal("kode mitra tidak unik")
	}
	// Audit tercatat.
	if e.scalar(`SELECT count(*)::text FROM audit_log WHERE action IN ('partner.create', 'partner.update') AND entity_id = $1`, pid) == "0" {
		t.Fatal("audit mitra tidak tercatat")
	}
}

func TestMtKontrak(t *testing.T) {
	e := newMtEnv(t)
	pid := e.newPartner("Mitra Kontrak", "profit_sharing")
	qid := e.newPartner("Mitra Titip", "custody")
	a1, a2, a3 := e.livestock(pid, "MT-A1", -30), e.livestock(pid, "MT-A2", -30), e.livestock(pid, "MT-A3", -30)
	b1 := e.livestock(qid, "MT-B1", -30)
	penName := e.scalar(`SELECT name FROM pens WHERE id = $1`, seedPen1)
	base := "/v1/partners/" + pid + "/contracts"
	ok := map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40}, "start_date": mtDay(-100), "end_date": mtDay(100), "livestock_ids": []string{a1, a2}}

	// Validasi.
	r := e.do("POST", base, e.fi, map[string]any{"scheme": "custody", "livestock_ids": []string{b1}})
	e.wantField(r, 422, "validation_failed", "scheme", "Skema kontrak harus sama dengan skema mitra.")
	for f, m := range map[string]string{"share_ratio": "Rasio bagi hasil harus berjumlah 100.", "start_date": "Tanggal mulai wajib diisi.",
		"livestock_ids.0": fmt.Sprintf("Ternak %s bukan milik mitra ini.", "MT-B1")} {
		if mtFieldMsgs(r)[f] != m {
			t.Errorf("galat %s: %q", f, mtFieldMsgs(r)[f])
		}
	}
	e.wantField(e.do("POST", base, e.fi, map[string]any{"share_ratio": map[string]any{"first": 70, "second": 20}, "start_date": mtDay(-1), "end_date": mtDay(-5)}),
		422, "validation_failed", "share_ratio", "Rasio bagi hasil harus berjumlah 100.")
	r = e.do("POST", base, e.fi, map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40}, "start_date": mtDay(-1), "end_date": mtDay(-5)})
	e.wantField(r, 422, "validation_failed", "end_date", "Tanggal akhir tidak boleh sebelum tanggal mulai.")
	e.wantField(e.do("POST", "/v1/partners/"+qid+"/contracts", e.fi, map[string]any{"share_ratio": map[string]any{"first": 50, "second": 50}, "start_date": mtDay(-1), "end_date": mtDay(5)}),
		422, "validation_failed", "share_ratio", "Skema titip ternak tidak memakai rasio.")
	e.wantField(e.do("POST", base, e.fi, map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40}, "start_date": mtDay(-1), "end_date": mtDay(5), "livestock_ids": []string{"bukan-uuid"}}),
		422, "validation_failed", "livestock_ids.0", "Ternak tidak ditemukan.")
	e.wantField(e.do("POST", base, e.mgr, ok), 403, "forbidden", "", "")
	e.wantField(e.do("POST", "/v1/partners/"+id.New()+"/contracts", e.fi, ok), 404, "not_found", "", "")

	// Sukses.
	r = e.must(e.do("POST", base, e.fi, ok), 201, "buat kontrak")
	cid := mtS(r.Body, "data", "id")
	yr := time.Now().In(httpx.Jakarta).Year()
	if !strings.HasPrefix(mtS(r.Body, "data", "number"), fmt.Sprintf("KTR-%d-", yr)) || mtS(r.Body, "data", "status") != "active" || mtF(r.Body, "data", "share_ratio", "first") != 60 ||
		mtF(r.Body, "data", "livestock_count") != 2 || mtF(r.Body, "data", "active_livestock_count") != 2 || mtS(r.Body, "data", "pen_names", 0) != penName || mtF(r.Body, "data", "version") != 1 {
		t.Fatalf("respons kontrak: %v", r.Body)
	}
	if yr == 2026 && mtS(r.Body, "data", "number") != "KTR-2026-0010" { // seed memakai KTR-2026-0001..0009
		t.Errorf("nomor lanjutan dari seed: %v", mtS(r.Body, "data", "number"))
	}
	// Ternak di kontrak aktif lain.
	r = e.do("POST", base, e.fi, map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40}, "start_date": mtDay(-1), "end_date": mtDay(5), "livestock_ids": []string{a1}})
	e.wantField(r, 422, "validation_failed", "livestock_ids.0", "Ternak MT-A1 sudah ada di kontrak aktif lain.")

	// Statistik: adaptor ternak (jendela tanggal) menghitung 3 ekor, pembungkus eksplisit menghitung 2.
	wrap := mitra.NewStatsLivestock(e.d, ateNewKeuangan(e.d))
	st, err := wrap.ContractStats(context.Background(), DevFarmID, []string{cid})
	if err != nil || st[cid].Total != 2 || st[cid].Active != 2 {
		t.Fatalf("StatsLivestock: %v %v", st, err)
	}

	// PATCH.
	pc := base + "/" + cid
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"end_date": mtDay(90)}), 422, "validation_failed", "version", "Field version wajib diisi.")
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 9, "end_date": mtDay(90)}), 409, "stale_version", "", "")
	r = e.must(e.do("PATCH", pc, e.fi, map[string]any{"version": 1, "end_date": mtDay(90), "note": "Perpanjangan", "add_livestock_ids": []string{a3}, "remove_livestock_ids": []string{a2}}), 200, "ubah kontrak")
	if mtF(r.Body, "data", "livestock_count") != 2 || mtF(r.Body, "data", "version") != 2 || mtS(r.Body, "data", "end_date") != mtDay(90) || mtS(r.Body, "data", "note") != "Perpanjangan" {
		t.Fatalf("PATCH kontrak: %v", r.Body)
	}
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "remove_livestock_ids": []string{a2}}), 422, "validation_failed", "remove_livestock_ids.0", "Ternak MT-A2 tidak ada di kontrak ini.")
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "end_date": mtDay(-200)}), 422, "validation_failed", "end_date", "Tanggal akhir tidak boleh sebelum tanggal mulai.")
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "add_livestock_ids": []string{b1}}), 422, "validation_failed", "add_livestock_ids.0", "Ternak MT-B1 bukan milik mitra ini.")
	e.must(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "share_ratio": map[string]any{"first": 50, "second": 50}}), 200, "ubah rasio")
	e.wantField(e.do("PATCH", pc, e.mgr, map[string]any{"version": 3, "note": "x"}), 403, "forbidden", "", "")
	e.wantField(e.do("PATCH", "/v1/partners/"+qid+"/contracts/"+cid, e.fi, map[string]any{"version": 3, "note": "x"}), 404, "not_found", "", "")

	// Selesai: A2 yang dilepas bebas dipakai kontrak lain; kontrak selesai tak bisa diubah.
	e.wantField(e.do("POST", pc+"/complete", e.fi, map[string]any{}), 422, "validation_failed", "version", "Field version wajib diisi.")
	r = e.must(e.do("POST", pc+"/complete", e.fi, map[string]any{"version": 3, "note": "Siklus selesai"}), 200, "selesaikan kontrak")
	if mtS(r.Body, "data", "status") != "completed" || mtF(r.Body, "data", "version") != 4 {
		t.Fatalf("selesai: %v", r.Body)
	}
	r = e.do("POST", pc+"/complete", e.fi, map[string]any{"version": 4})
	e.wantField(r, 409, "state_conflict", "", "")
	if mtS(r.Body, "error", "message") != "Kontrak sudah selesai." {
		t.Errorf("pesan selesai: %v", r.Body)
	}
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 4, "note": "x"}), 409, "state_conflict", "", "")
	// Semua kontrak selesai + saldo 0 → mitra "settled"; kontrak baru → kembali "active".
	if got := e.partnerStatus(pid); got != "settled" {
		t.Fatalf("status mitra setelah kontrak selesai = %q, mau settled", got)
	}
	e.must(e.do("POST", base, e.fi, map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40}, "start_date": mtDay(-1), "end_date": mtDay(50), "livestock_ids": []string{a1, a2}}), 201, "kontrak baru (ternak bebas)")
	if got := e.partnerStatus(pid); got != "active" {
		t.Fatalf("status mitra setelah kontrak baru = %q, mau active", got)
	}

	// Kontrak aktif dibatasi satu per ternak walau dua permintaan paralel (indeks unik parsial).
	pid2 := e.newPartner("Mitra Paralel", "custody")
	z := e.livestock(pid2, "MT-Z1", -5)
	var wg sync.WaitGroup
	var created atomic.Int32
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.h.do("POST", "/v1/partners/"+pid2+"/contracts", e.fi, map[string]any{"start_date": mtDay(-1), "end_date": mtDay(9), "livestock_ids": []string{z}}, mtKey()); r.Status == 201 {
				created.Add(1)
			}
		}()
	}
	wg.Wait()
	if created.Load() != 1 {
		t.Fatalf("kontrak paralel untuk satu ternak: %d berhasil, mau 1", created.Load())
	}
	if e.scalar(`SELECT count(DISTINCT number)::text FROM partner_contracts WHERE farm_id = $1`, DevFarmID) != e.scalar(`SELECT count(*)::text FROM partner_contracts WHERE farm_id = $1`, DevFarmID) {
		t.Fatal("nomor kontrak tidak unik")
	}
}

func TestMtKlaim(t *testing.T) {
	e := newMtEnv(t)
	pid := e.newPartner("Mitra Klaim", "custody")
	other := e.livestock(e.newPartner("Mitra Lain", "custody"), "MT-O1", -3)
	base := "/v1/partners/" + pid + "/claims"
	valid := map[string]any{"kind": "mortality", "direction": "increase", "amount": 1_500_000, "description": "Kematian ternak titipan"}

	// Validasi + izin.
	r := e.do("POST", base, e.fi, map[string]any{})
	e.wantField(r, 422, "validation_failed", "kind", "Jenis klaim wajib dipilih.")
	for f, m := range map[string]string{"direction": "Arah klaim wajib dipilih.", "amount": "Nominal wajib diisi dan lebih dari 0.", "description": "Keterangan wajib diisi."} {
		if mtFieldMsgs(r)[f] != m {
			t.Errorf("galat %s: %q", f, mtFieldMsgs(r)[f])
		}
	}
	e.wantField(e.do("POST", base, e.fi, map[string]any{"kind": "cost", "direction": "decrease", "amount": 5, "description": "x", "date": mtDay(3)}), 422, "validation_failed", "date", "Tanggal tidak boleh melewati hari ini.")
	e.wantField(e.do("POST", base, e.fi, map[string]any{"kind": "cost", "direction": "decrease", "amount": 5, "description": "x", "livestock_id": other}), 422, "validation_failed", "livestock_id", "Ternak bukan milik mitra ini.")
	e.wantField(e.do("POST", base, e.fi, map[string]any{"kind": "cost", "direction": "decrease", "amount": 5, "description": "x", "contract_id": id.New()}), 422, "validation_failed", "contract_id", "Kontrak tidak ditemukan.")
	e.wantField(e.do("POST", base, e.mgr, valid), 403, "forbidden", "", "")
	e.wantField(e.do("POST", base, e.abk, valid), 403, "forbidden", "", "")
	e.wantField(e.do("POST", base, e.nofin, valid), 403, "forbidden", "", "") // partner.manage tanpa finance.view

	r = e.must(e.do("POST", base, e.fi, valid), 201, "buat klaim")
	cl := mtS(r.Body, "data", "id")
	yr := time.Now().In(httpx.Jakarta).Year()
	if !strings.HasPrefix(mtS(r.Body, "data", "number"), fmt.Sprintf("KLM-%d-", yr)) || mtS(r.Body, "data", "status") != "open" || mtF(r.Body, "data", "amount") != 1_500_000 ||
		fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[edit resolve]" || mtF(r.Body, "data", "version") != 1 {
		t.Fatalf("respons klaim: %v", r.Body)
	}
	if yr == 2026 && mtS(r.Body, "data", "number") != "KLM-2026-0003" { // seed: KLM-2026-0001..0002
		t.Errorf("nomor klaim: %v", mtS(r.Body, "data", "number"))
	}

	// Daftar: 💰 hilang bagi yang tanpa finance.view; manajer boleh baca, ABK tidak.
	r = e.must(e.do("GET", base, e.mgr, nil), 200, "daftar klaim (manajer)")
	if mtJ(r.Body, "data", 0, "amount") != nil || mtJ(r.Body, "summary", "open_amount") != nil || mtF(r.Body, "summary", "open_count") != 1 {
		t.Fatalf("manajer menerima uang: %v", r.Body)
	}
	r = e.must(e.do("GET", base+"?status=open&kind=mortality", e.fi, nil), 200, "daftar klaim (finance)")
	if mtF(r.Body, "data", 0, "amount") != 1_500_000 || mtF(r.Body, "summary", "open_amount") != 1_500_000 || fmt.Sprint(mtJ(r.Body, "page", "total")) != "1" {
		t.Fatalf("daftar finance: %v", r.Body)
	}
	e.wantField(e.do("GET", base, e.abk, nil), 403, "forbidden", "", "")
	e.wantField(e.do("GET", base+"?status=zzz", e.fi, nil), 400, "bad_request", "", "")

	// PATCH: nominal/arah menuntut finance.view; field lain boleh.
	pc := base + "/" + cl
	e.wantField(e.do("PATCH", pc, e.nofin, map[string]any{"version": 1, "amount": 9}), 403, "forbidden", "", "")
	r = e.must(e.do("PATCH", pc, e.nofin, map[string]any{"version": 1, "description": "Kematian 2 ekor"}), 200, "ubah keterangan tanpa finance.view")
	if mtJ(r.Body, "data", "amount") != nil || mtS(r.Body, "data", "description") != "Kematian 2 ekor" || mtF(r.Body, "data", "version") != 2 {
		t.Fatalf("PATCH klaim tanpa finance.view: %v", r.Body)
	}
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 1, "amount": 9}), 409, "stale_version", "", "")
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "amount": 0}), 422, "validation_failed", "amount", "Nominal wajib diisi dan lebih dari 0.")
	r = e.must(e.do("PATCH", pc, e.fi, map[string]any{"version": 2, "amount": 2_000_000, "direction": "increase"}), 200, "ubah nominal")
	if mtF(r.Body, "data", "amount") != 2_000_000 {
		t.Fatalf("nominal: %v", r.Body)
	}

	// Resolve: izin settlement.manage + finance.view; reject butuh catatan; stale; approve → entri ledger.
	rs := pc + "/resolve"
	e.wantField(e.do("POST", rs, e.nofin, map[string]any{"decision": "approve", "version": 3}), 403, "forbidden", "", "")
	e.wantField(e.do("POST", rs, e.mgr, map[string]any{"decision": "approve", "version": 3}), 403, "forbidden", "", "")
	e.wantField(e.do("POST", rs, e.fi, map[string]any{"decision": "reject", "version": 3}), 422, "validation_failed", "note", "Catatan penolakan wajib diisi (minimal 5 karakter).")
	e.wantField(e.do("POST", rs, e.fi, map[string]any{"decision": "mungkin", "version": 3}), 422, "validation_failed", "decision", "")
	e.wantField(e.do("POST", rs, e.fi, map[string]any{"decision": "approve", "version": 1}), 409, "stale_version", "", "")
	if e.ledgerBalance(pid) != 0 {
		t.Fatal("ledger tidak nol sebelum klaim disetujui")
	}
	r = e.must(e.do("POST", rs, e.fi, map[string]any{"decision": "approve", "version": 3}), 200, "setujui klaim")
	if mtS(r.Body, "data", "status") != "approved" || mtS(r.Body, "data", "decided_by", "name") != "Finance Contoh" || mtJ(r.Body, "data", "decided_at") == nil ||
		fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("klaim disetujui: %v", r.Body)
	}
	if e.ledgerBalance(pid) != 2_000_000 {
		t.Fatalf("saldo ledger setelah klaim = %v, mau 2000000", e.ledgerBalance(pid))
	}
	lr := e.must(e.do("GET", "/v1/partners/"+pid+"/ledger", e.fi, nil), 200, "ledger")
	if mtS(lr.Body, "data", 0, "description") != "Klaim "+mtS(r.Body, "data", "number") || mtS(lr.Body, "data", 0, "direction") != "increase" {
		t.Fatalf("entri ledger klaim: %v", lr.Body)
	}
	r = e.do("POST", rs, e.fi, map[string]any{"decision": "approve", "version": 4})
	e.wantField(r, 409, "state_conflict", "", "")
	if mtS(r.Body, "error", "message") != "Klaim sudah diputuskan." {
		t.Errorf("pesan putus: %v", r.Body)
	}
	e.wantField(e.do("PATCH", pc, e.fi, map[string]any{"version": 4, "description": "x"}), 409, "state_conflict", "", "")

	// Tolak: tanpa entri ledger.
	c2 := mtS(e.must(e.do("POST", base, e.fi, map[string]any{"kind": "other", "direction": "decrease", "amount": 100_000, "description": "Koreksi"}), 201, "klaim 2").Body, "data", "id")
	r = e.must(e.do("POST", base+"/"+c2+"/resolve", e.fi, map[string]any{"decision": "reject", "note": "Tidak ada bukti.", "version": 1}), 200, "tolak klaim")
	if mtS(r.Body, "data", "status") != "rejected" || mtS(r.Body, "data", "decision_note") != "Tidak ada bukti." || e.ledgerBalance(pid) != 2_000_000 {
		t.Fatalf("tolak: %v / saldo %v", r.Body, e.ledgerBalance(pid))
	}

	// Periode bulan ini ditutup → setujui klaim = 422 period_closed; tidak ada entri ledger / status berubah.
	c3 := mtS(e.must(e.do("POST", base, e.fi, map[string]any{"kind": "cost", "direction": "increase", "amount": 50_000, "description": "Biaya"}), 201, "klaim 3").Body, "data", "id")
	now := time.Now().In(httpx.Jakarta)
	e.sql(`INSERT INTO accounting_periods (farm_id, year, month, status) VALUES ($1, $2, $3, 'closed') ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`, DevFarmID, now.Year(), int(now.Month()))
	r = e.do("POST", base+"/"+c3+"/resolve", e.fi, map[string]any{"decision": "approve", "version": 1})
	e.wantField(r, 422, "period_closed", "", "")
	if e.ledgerBalance(pid) != 2_000_000 || e.scalar(`SELECT status FROM partner_claims WHERE id = $1`, c3) != "open" {
		t.Fatal("period_closed meninggalkan efek samping")
	}
	e.sql(`UPDATE accounting_periods SET status = 'open' WHERE farm_id = $1`, DevFarmID)

	// Setujui paralel: satu menang, ledger satu entri.
	var wg sync.WaitGroup
	var won atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.h.do("POST", base+"/"+c3+"/resolve", e.fi, map[string]any{"decision": "approve", "version": 1}, mtKey()); r.Status == 200 {
				won.Add(1)
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 || e.ledgerBalance(pid) != 2_050_000 {
		t.Fatalf("setujui paralel: menang=%d saldo=%v", won.Load(), e.ledgerBalance(pid))
	}

	// Idempoten: ulang POST klaim dengan kunci sama → satu baris.
	key := map[string]string{"Idempotency-Key": "mt-idem-claim"}
	a := e.h.do("POST", base, e.fi, valid, key)
	b := e.h.do("POST", base, e.fi, valid, key)
	if a.Status != 201 || b.Status != 201 || mtS(a.Body, "data", "id") != mtS(b.Body, "data", "id") {
		t.Fatalf("idempotensi klaim: %v %v", a.Body, b.Body)
	}
}

// mtSettleEnv menyiapkan mitra bagi hasil 60:40 dengan kontrak berisi dua ternak, satu invoice (Rp 10.000.000),
// satu biaya (Rp 500.000) dan satu klaim disetujui (Rp 300.000).
type mtSettleEnv struct {
	*mtEnv
	pid, cid, claim string
	base            string
}

func newMtSettleEnv(t *testing.T) *mtSettleEnv {
	e := newMtEnv(t)
	s := &mtSettleEnv{mtEnv: e}
	s.pid = e.newPartner("Mitra Settlement", "profit_sharing")
	a1, a2 := e.livestock(s.pid, "MT-S1", -100), e.livestock(s.pid, "MT-S2", -100)
	r := e.must(e.do("POST", "/v1/partners/"+s.pid+"/contracts", e.fi, map[string]any{"share_ratio": map[string]any{"first": 60, "second": 40},
		"start_date": mtDay(-120), "end_date": mtDay(120), "livestock_ids": []string{a1, a2}}), 201, "kontrak")
	s.cid = mtS(r.Body, "data", "id")
	s.base = "/v1/partners/" + s.pid
	// Invoice nyata (FK utuh) berisi ternak a1: Rp 10.000.000 pada hari -45; invoice batal tidak dihitung.
	for i, st := range []string{"unpaid", "cancelled"} {
		inv := id.New()
		e.sql(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
			VALUES ($1, $2, $3, $4, $5, $6, $6, 10000000, 10000000, 'sepuluh juta rupiah', 'live')`, inv, DevFarmID, fmt.Sprintf("INV-MT-%d", i), st, seedCustHadi, mtDay(-45))
		e.sql(`INSERT INTO invoice_items (id, farm_id, invoice_id, seq, item_type, title, livestock_id, qty, unit, price_unit, unit_price, subtotal_amount)
			VALUES ($1, $2, $3, 1, 'livestock', 'Domba', $4, 1, 'ekor', 'head', 10000000, 10000000)`, id.New(), DevFarmID, inv, a1)
	}
	e.sql(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount, partner_id) VALUES ($1, $2, 'BIAYA-MT-1', $3, 'manual', $4, 500000, $5)`,
		id.New(), DevFarmID, mtDay(-40), DevCategoryOperational, s.pid)
	// Biaya kelompok "purchase" tidak ikut potongan.
	e.sql(`INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, 'Pembelian MT', 'purchase')`, "01930000-0000-7000-8000-0000000088f1", DevFarmID)
	e.sql(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount, partner_id) VALUES ($1, $2, 'BIAYA-MT-2', $3, 'manual', $4, 9000000, $5)`,
		id.New(), DevFarmID, mtDay(-40), "01930000-0000-7000-8000-0000000088f1", s.pid)
	cr := e.must(e.do("POST", s.base+"/claims", e.fi, map[string]any{"kind": "cost", "direction": "increase", "amount": 300000, "description": "Biaya vaksin", "contract_id": s.cid}), 201, "klaim")
	s.claim = mtS(cr.Body, "data", "id")
	e.must(e.do("POST", s.base+"/claims/"+s.claim+"/resolve", e.fi, map[string]any{"decision": "approve", "version": 1}), 200, "setujui klaim")
	return s
}

func (s *mtSettleEnv) body(from, to int, manual ...map[string]any) map[string]any {
	b := map[string]any{"contract_id": s.cid, "period_from": mtDay(from), "period_to": mtDay(to)}
	if len(manual) > 0 {
		b["manual_lines"] = manual
	}
	return b
}

func TestMtSettlementAlurPenuh(t *testing.T) {
	s := newMtSettleEnv(t)
	e := s.mtEnv
	bal0 := e.ledgerBalance(s.pid)
	if bal0 != 300000 {
		t.Fatalf("saldo awal (klaim) = %v", bal0)
	}

	// Preview: tanpa efek tulis; komposisi baris menurut rumus default.
	pv := e.must(e.do("POST", s.base+"/settlements/preview", e.fi, s.body(-60, -30, map[string]any{"description": "Insentif manual", "amount": 200000})), 200, "preview")
	lines := mtJ(pv.Body, "data", "lines").([]any)
	kinds := []string{}
	for _, l := range lines {
		kinds = append(kinds, mtS(l, "kind"))
	}
	if fmt.Sprint(kinds) != "[profit_share cost_deduction claim manual]" || mtF(pv.Body, "data", "net_amount") != 4_000_000 ||
		mtF(lines[0], "amount") != 4_000_000 || mtF(lines[1], "amount") != -500_000 || mtF(lines[2], "amount") != 300_000 || mtF(lines[3], "amount") != 200_000 ||
		mtS(lines[1], "description") != "Potongan biaya Operasional Kandang" {
		t.Fatalf("preview: %v", pv.Body)
	}
	if e.scalar(`SELECT count(*)::text FROM partner_settlements`) != "1" /* seed draft */ || e.scalar(`SELECT count(*)::text FROM partner_claims WHERE settlement_id IS NOT NULL`) != "0" {
		t.Fatal("preview menulis data")
	}

	// Validasi.
	r := e.do("POST", s.base+"/settlements", e.fi, map[string]any{"manual_lines": []map[string]any{{"description": "", "amount": 0}}})
	e.wantField(r, 422, "validation_failed", "contract_id", "Kontrak wajib dipilih.")
	if mtFieldMsgs(r)["period_from"] != "Periode settlement tidak valid." || mtFieldMsgs(r)["manual_lines.0.amount"] != "Nominal baris wajib diisi dan tidak boleh 0." {
		t.Errorf("galat validasi: %v", mtFieldMsgs(r))
	}
	e.wantField(e.do("POST", s.base+"/settlements", e.fi, s.body(-60, 5)), 422, "validation_failed", "period_to", "Periode settlement tidak valid.")      // melewati hari ini
	e.wantField(e.do("POST", s.base+"/settlements", e.fi, s.body(-200, -30)), 422, "validation_failed", "period_from", "Periode settlement tidak valid.") // di luar kontrak
	e.wantField(e.do("POST", s.base+"/settlements", e.fi, map[string]any{"contract_id": id.New(), "period_from": mtDay(-60), "period_to": mtDay(-30)}), 422, "validation_failed", "contract_id", "Kontrak tidak ditemukan.")

	// Izin: semua endpoint settlement menuntut finance.view; manajer/ABK tak punya settlement.*.
	for _, tok := range []string{e.nofin} {
		e.wantField(e.do("GET", s.base+"/settlements", tok, nil), 403, "forbidden", "", "")
		e.wantField(e.do("POST", s.base+"/settlements/preview", tok, s.body(-60, -30)), 403, "forbidden", "", "")
		e.wantField(e.do("POST", s.base+"/settlements", tok, s.body(-60, -30)), 403, "forbidden", "", "")
	}
	for _, tok := range []string{e.mgr, e.abk} {
		e.wantField(e.do("GET", s.base+"/settlements", tok, nil), 403, "forbidden", "", "")
		e.wantField(e.do("POST", s.base+"/settlements", tok, s.body(-60, -30)), 403, "forbidden", "", "")
	}

	// Buat draft; klaim ditandai terpakai; periode tumpang tindih ditolak.
	r = e.must(e.do("POST", s.base+"/settlements", e.fi, s.body(-60, -30, map[string]any{"description": "Insentif manual", "amount": 200000})), 201, "buat settlement")
	sid, ver := mtS(r.Body, "data", "id"), mtF(r.Body, "data", "version")
	now := time.Now().In(httpx.Jakarta)
	if !strings.HasPrefix(mtS(r.Body, "data", "number"), fmt.Sprintf("STL-%d-%02d-", now.Year(), int(now.Month()))) || mtS(r.Body, "data", "status") != "draft" ||
		mtF(r.Body, "data", "net_amount") != 4_000_000 || mtF(r.Body, "data", "outstanding_amount") != 4_000_000 || fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[approve cancel]" ||
		mtS(r.Body, "data", "contract", "id") != s.cid || len(mtJ(r.Body, "data", "lines").([]any)) != 4 {
		t.Fatalf("settlement dibuat: %v", r.Body)
	}
	if e.scalar(`SELECT settlement_id::text FROM partner_claims WHERE id = $1`, s.claim) != sid {
		t.Fatal("klaim tidak ditandai terpakai")
	}
	r = e.do("POST", s.base+"/settlements", e.fi, s.body(-40, -20))
	e.wantField(r, 409, "duplicate", "", "")
	if !strings.HasPrefix(mtS(r.Body, "error", "message"), "Periode tumpang tindih dengan settlement STL-") {
		t.Errorf("pesan tumpang tindih: %v", r.Body)
	}
	// Preview periode berikutnya: klaim yang sudah terpakai tidak muncul lagi.
	pv = e.must(e.do("POST", s.base+"/settlements/preview", e.fi, s.body(-29, -20)), 200, "preview periode berikut")
	if len(mtJ(pv.Body, "data", "lines").([]any)) != 0 {
		t.Fatalf("preview periode kosong: %v", pv.Body)
	}
	e.wantField(e.do("POST", s.base+"/settlements", e.fi, s.body(-29, -20)), 422, "validation_failed", "manual_lines", "")

	// Daftar & ringkasan.
	r = e.must(e.do("GET", s.base+"/settlements?status=draft", e.fi, nil), 200, "daftar settlement")
	if mtS(r.Body, "data", 0, "id") != sid || mtF(r.Body, "summary", "outstanding_amount") != 0 {
		t.Fatalf("daftar: %v", r.Body)
	}

	// Setujui: versi wajib/basi; ledger = net − klaim (klaim sudah ada di ledger) → saldo = net.
	ap := s.base + "/settlements/" + sid + "/approve"
	e.wantField(e.do("POST", ap, e.fi, map[string]any{}), 422, "validation_failed", "version", "Field version wajib diisi.")
	e.wantField(e.do("POST", ap, e.fi, map[string]any{"version": ver + 5}), 409, "stale_version", "", "")
	e.wantField(e.do("POST", ap, e.nofin, map[string]any{"version": ver}), 403, "forbidden", "", "")
	e.wantField(e.do("POST", ap, e.mgr, map[string]any{"version": ver}), 403, "forbidden", "", "")
	// Periode bulan ini ditutup → 422, tanpa efek.
	e.sql(`INSERT INTO accounting_periods (farm_id, year, month, status) VALUES ($1, $2, $3, 'closed') ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`, DevFarmID, now.Year(), int(now.Month()))
	e.wantField(e.do("POST", ap, e.fi, map[string]any{"version": ver}), 422, "period_closed", "", "")
	e.sql(`UPDATE accounting_periods SET status = 'open' WHERE farm_id = $1`, DevFarmID)
	if e.scalar(`SELECT status FROM partner_settlements WHERE id = $1`, sid) != "draft" || e.ledgerBalance(s.pid) != 300000 {
		t.Fatal("period_closed meninggalkan efek")
	}
	// Setujui paralel: tepat satu menang, ledger tepat satu entri settlement.
	var wg sync.WaitGroup
	var won atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.h.do("POST", ap, e.fi, map[string]any{"version": int(ver)}, mtKey()); r.Status == 200 {
				won.Add(1)
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatalf("setujui paralel: %d menang", won.Load())
	}
	if e.scalar(`SELECT count(*)::text FROM partner_ledger_entries WHERE source_ref = $1`, "settlement-approve-"+sid) != "1" {
		t.Fatal("entri ledger settlement tidak tepat satu")
	}
	if got := e.ledgerBalance(s.pid); got != 4_000_000 {
		t.Fatalf("saldo setelah disetujui = %v, mau 4000000 (= net, klaim tidak dihitung ganda)", got)
	}
	r = e.must(e.do("GET", s.base+"/settlements?status=approved", e.fi, nil), 200, "daftar approved")
	cur := mtJ(r.Body, "data", 0)
	if mtS(cur, "status") != "approved" || fmt.Sprint(mtJ(cur, "allowed_actions")) != "[pay cancel]" || mtF(cur, "outstanding_amount") != 4_000_000 || mtS(cur, "approved_by", "name") != "Finance Contoh" {
		t.Fatalf("settlement disetujui: %v", cur)
	}
	ver = mtF(cur, "version")
	e.wantField(e.do("POST", ap, e.fi, map[string]any{"version": int(ver)}), 409, "state_conflict", "", "") // sudah approved

	// Bayar: validasi, sebagian, melebihi sisa, lunas.
	py := s.base + "/settlements/" + sid + "/pay"
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(ver)}), 422, "validation_failed", "method", "Metode pembayaran wajib dipilih.")
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "cash", "amount": 0}), 422, "validation_failed", "amount", "Nominal wajib diisi dan lebih dari 0.")
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "cash", "amount": 100, "payment_date": mtDay(2)}), 422, "validation_failed", "payment_date", "")
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "cash", "amount": 5_000_000}), 422, "validation_failed", "amount", "Nominal melebihi sisa settlement.")
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(ver) + 3, "method": "cash", "amount": 100}), 409, "stale_version", "", "")
	r = e.must(e.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "transfer", "amount": 1_500_000, "reference_number": "TRF-001", "payment_date": mtDay(-1)}), 200, "bayar sebagian")
	if mtS(r.Body, "data", "status") != "approved" || mtF(r.Body, "data", "paid_amount") != 1_500_000 || mtF(r.Body, "data", "outstanding_amount") != 2_500_000 ||
		mtS(r.Body, "data", "payments", 0, "reference_number") != "TRF-001" || mtS(r.Body, "data", "payments", 0, "date") != mtDay(-1) || mtS(r.Body, "data", "payments", 0, "paid_by", "name") != "Finance Contoh" ||
		fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[pay]" {
		t.Fatalf("bayar sebagian: %v", r.Body)
	}
	if e.ledgerBalance(s.pid) != 2_500_000 {
		t.Fatalf("saldo setelah bayar sebagian = %v", e.ledgerBalance(s.pid))
	}
	// Batalkan setelah dibayar sebagian ditolak.
	cn := s.base + "/settlements/" + sid + "/cancel"
	r = e.do("POST", cn, e.fi, map[string]any{"reason": "Salah hitung", "version": int(mtF(r.Body, "data", "version"))})
	e.wantField(r, 409, "state_conflict", "", "")
	if mtS(r.Body, "error", "message") != "Settlement sudah dibayar sebagian. Tidak dapat dibatalkan." {
		t.Errorf("pesan batal: %v", r.Body)
	}
	ver = mtF(e.must(e.do("GET", s.base+"/settlements?status=approved", e.fi, nil), 200, "daftar approved").Body, "data", 0, "version")
	// Bayar paralel (versi sama): tepat satu pembayaran tercatat, saldo konsisten.
	won.Store(0)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r := e.h.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "cash", "amount": 500_000}, mtKey()); r.Status == 200 {
				won.Add(1)
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 || e.ledgerBalance(s.pid) != 2_000_000 {
		t.Fatalf("bayar paralel: menang=%d saldo=%v", won.Load(), e.ledgerBalance(s.pid))
	}
	ver = mtF(e.must(e.do("GET", s.base+"/settlements?status=approved", e.fi, nil), 200, "daftar approved").Body, "data", 0, "version")
	r = e.must(e.do("POST", py, e.fi, map[string]any{"version": int(ver), "method": "cash", "amount": 2_000_000}), 200, "lunasi")
	if mtS(r.Body, "data", "status") != "paid" || mtF(r.Body, "data", "outstanding_amount") != 0 || fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("lunas: %v", r.Body)
	}
	if got := e.ledgerBalance(s.pid); got != 0 {
		t.Fatalf("saldo setelah lunas = %v, mau 0 (konsistensi ledger)", got)
	}
	// Ringkasan: sisa seluruh settlement 0; jumlah pembayaran = net.
	lst := e.must(e.do("GET", s.base+"/settlements?status=paid", e.fi, nil), 200, "daftar paid")
	if mtF(lst.Body, "summary", "outstanding_amount") != 0 || len(mtJ(lst.Body, "data", 0, "payments").([]any)) != 3 {
		t.Fatalf("daftar paid: %v", lst.Body)
	}
	e.wantField(e.do("POST", py, e.fi, map[string]any{"version": int(mtF(r.Body, "data", "version")), "method": "cash", "amount": 1}), 409, "state_conflict", "", "")

	// Kontrak: settlement draft/approved menghalangi selesai; setelah paid, selesai → mitra settled (saldo 0).
	var kvn int
	fmt.Sscan(e.scalar(`SELECT version::text FROM partner_contracts WHERE id = $1`, s.cid), &kvn)
	r = e.do("PATCH", s.base+"/contracts/"+s.cid, e.fi, map[string]any{"version": kvn, "share_ratio": map[string]any{"first": 70, "second": 30}})
	e.wantField(r, 409, "state_conflict", "", "")
	if mtS(r.Body, "error", "message") != "Rasio tidak dapat diubah: sudah ada settlement." {
		t.Errorf("pesan rasio: %v", r.Body)
	}
	r = e.must(e.do("POST", s.base+"/contracts/"+s.cid+"/complete", e.fi, map[string]any{"version": kvn}), 200, "selesaikan kontrak")
	if e.partnerStatus(s.pid) != "settled" {
		t.Fatalf("status mitra = %s, mau settled", e.partnerStatus(s.pid))
	}
	// Ternak yang sudah masuk settlement tidak boleh dilepas (kontrak selesai → 409 lebih dulu); cek pada data langsung.
	if e.scalar(`SELECT count(*)::text FROM partner_settlement_livestock WHERE settlement_id = $1`, sid) != "2" {
		t.Fatal("snapshot ternak settlement tidak tercatat")
	}
}

func TestMtSettlementBatalDanLepasKlaim(t *testing.T) {
	s := newMtSettleEnv(t)
	e := s.mtEnv
	// Draft dibatalkan → klaim dilepas, preview menyertakannya lagi.
	r := e.must(e.do("POST", s.base+"/settlements", e.fi, s.body(-60, -30)), 201, "draft")
	sid, ver := mtS(r.Body, "data", "id"), int(mtF(r.Body, "data", "version"))
	cn := s.base + "/settlements/" + sid + "/cancel"
	e.wantField(e.do("POST", cn, e.fi, map[string]any{"version": ver}), 422, "validation_failed", "reason", "Alasan wajib diisi (minimal 5 karakter).")
	e.wantField(e.do("POST", cn, e.fi, map[string]any{"version": ver, "reason": "abc"}), 422, "validation_failed", "reason", "Alasan wajib diisi (minimal 5 karakter).")
	e.wantField(e.do("POST", cn, e.fi, map[string]any{"version": ver, "reason": strings.Repeat("a", 501)}), 422, "validation_failed", "reason", "Alasan maksimal 500 karakter.")
	e.wantField(e.do("POST", cn, e.mgr, map[string]any{"version": ver, "reason": "Salah periode"}), 403, "forbidden", "", "")
	r = e.must(e.do("POST", cn, e.fi, map[string]any{"version": ver, "reason": "Salah periode"}), 200, "batalkan draft")
	if mtS(r.Body, "data", "status") != "cancelled" || mtS(r.Body, "data", "cancellation", "reason") != "Salah periode" || mtS(r.Body, "data", "cancellation", "by", "name") != "Finance Contoh" ||
		fmt.Sprint(mtJ(r.Body, "data", "allowed_actions")) != "[]" || e.scalar(`SELECT coalesce(settlement_id::text, '-') FROM partner_claims WHERE id = $1`, s.claim) != "-" {
		t.Fatalf("batal draft: %v", r.Body)
	}
	e.wantField(e.do("POST", cn, e.fi, map[string]any{"version": ver + 1, "reason": "Salah periode"}), 409, "state_conflict", "", "") // sudah cancelled
	if e.ledgerBalance(s.pid) != 300000 {
		t.Fatal("batal draft mengubah ledger")
	}

	// Setelah dibatalkan, periode itu boleh dipakai lagi; setujui → batalkan: entri pembalik, saldo kembali.
	r = e.must(e.do("POST", s.base+"/settlements", e.fi, s.body(-60, -30, map[string]any{"description": "Selisih", "amount": -100000})), 201, "draft 2")
	sid2, ver2 := mtS(r.Body, "data", "id"), int(mtF(r.Body, "data", "version"))
	if mtF(r.Body, "data", "net_amount") != 4_000_000-500_000+300_000-100_000 {
		t.Fatalf("net: %v", r.Body)
	}
	e.must(e.do("POST", s.base+"/settlements/"+sid2+"/approve", e.fi, map[string]any{"version": ver2}), 200, "setujui 2")
	want := 300000.0 + (3_700_000 - 300_000)
	if e.ledgerBalance(s.pid) != want {
		t.Fatalf("saldo setelah setujui = %v, mau %v", e.ledgerBalance(s.pid), want)
	}
	r = e.must(e.do("GET", s.base+"/settlements?status=approved", e.fi, nil), 200, "approved")
	r = e.must(e.do("POST", s.base+"/settlements/"+sid2+"/cancel", e.fi, map[string]any{"version": int(mtF(r.Body, "data", 0, "version")), "reason": "Dibatalkan koreksi"}), 200, "batalkan approved")
	if mtS(r.Body, "data", "status") != "cancelled" || e.ledgerBalance(s.pid) != 300000 {
		t.Fatalf("batal approved: %v saldo %v", r.Body, e.ledgerBalance(s.pid))
	}
	lr := e.must(e.do("GET", "/v1/partners/"+s.pid+"/ledger", e.fi, nil), 200, "ledger")
	if !strings.HasPrefix(mtS(lr.Body, "data", 0, "description"), "Pembatalan settlement STL-") || mtS(lr.Body, "data", 0, "direction") != "decrease" {
		t.Fatalf("entri pembalik: %v", lr.Body)
	}
	if e.scalar(`SELECT coalesce(settlement_id::text, '-') FROM partner_claims WHERE id = $1`, s.claim) != "-" {
		t.Fatal("klaim tidak dilepas setelah batal")
	}

	// net ≤ 0 (mitra berutang): setujui menulis entri decrease dan langsung `paid` (tanpa sisa bayar).
	e.sql(`UPDATE partner_claims SET status = 'rejected' WHERE id = $1`, s.claim) // klaim tak ikut
	r = e.must(e.do("POST", s.base+"/settlements", e.fi, s.body(-29, -20, map[string]any{"description": "Potongan besar", "amount": -700000})), 201, "draft negatif")
	if mtF(r.Body, "data", "net_amount") != -700000 || mtF(r.Body, "data", "outstanding_amount") != 0 {
		t.Fatalf("net negatif: %v", r.Body)
	}
	r = e.must(e.do("POST", s.base+"/settlements/"+mtS(r.Body, "data", "id")+"/approve", e.fi, map[string]any{"version": int(mtF(r.Body, "data", "version"))}), 200, "setujui negatif")
	if mtS(r.Body, "data", "status") != "paid" || e.ledgerBalance(s.pid) != 300000-700000 {
		t.Fatalf("net negatif disetujui: %v saldo %v", r.Body, e.ledgerBalance(s.pid))
	}
}

func TestMtSettlementWarnings(t *testing.T) {
	e := newMtEnv(t)
	// Skema titip: tarif belum ada → peringatan, tanpa baris profit_share; kontrak tanpa ternak (bagi hasil) → peringatan lain.
	cp := e.newPartner("Mitra Titip Settle", "custody")
	r := e.must(e.do("POST", "/v1/partners/"+cp+"/contracts", e.fi, map[string]any{"start_date": mtDay(-50), "end_date": mtDay(50)}), 201, "kontrak titip")
	cc := mtS(r.Body, "data", "id")
	pv := e.must(e.do("POST", "/v1/partners/"+cp+"/settlements/preview", e.fi, map[string]any{"contract_id": cc, "period_from": mtDay(-40), "period_to": mtDay(-10)}), 200, "preview titip")
	if mtS(pv.Body, "data", "warnings", 0, "code") != "custody_rate_missing" || len(mtJ(pv.Body, "data", "lines").([]any)) != 0 {
		t.Fatalf("peringatan titip: %v", pv.Body)
	}
	pp := e.newPartner("Mitra Bagi Hasil Kosong", "profit_sharing")
	r = e.must(e.do("POST", "/v1/partners/"+pp+"/contracts", e.fi, map[string]any{"share_ratio": map[string]any{"first": 50, "second": 50}, "start_date": mtDay(-50), "end_date": mtDay(50)}), 201, "kontrak bagi hasil")
	pv = e.must(e.do("POST", "/v1/partners/"+pp+"/settlements/preview", e.fi, map[string]any{"contract_id": mtS(r.Body, "data", "id"), "period_from": mtDay(-40), "period_to": mtDay(-10)}), 200, "preview kosong")
	if mtS(pv.Body, "data", "warnings", 0, "code") != "no_livestock" {
		t.Fatalf("peringatan tanpa ternak: %v", pv.Body)
	}
}

func TestMtLingkupFarmDanSeed(t *testing.T) {
	e := newMtEnv(t)
	// Farm lain + mitra di dalamnya: semua rute tulis/daftar mitra → 404 (bukan 403) dari farm contoh.
	farm2, p2 := id.New(), id.New()
	e.sql(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, farm2)
	e.sql(`INSERT INTO partners (id, farm_id, code, name, scheme) VALUES ($1, $2, 'MTR-001', 'Mitra Farm Lain', 'custody')`, p2, farm2)
	e.sql(`INSERT INTO partner_contracts (id, farm_id, partner_id, number, scheme, start_date, end_date) VALUES ($1, $2, $3, 'KTR-2026-0001', 'custody', '2026-01-01', '2026-12-31')`, "01930000-0000-7000-8000-0000000088a1", farm2, p2)
	e.sql(`INSERT INTO partner_claims (id, farm_id, partner_id, number, kind, direction, amount, date, description) VALUES ($1, $2, $3, 'KLM-2026-0001', 'cost', 'increase', 1, '2026-01-02', 'x')`, "01930000-0000-7000-8000-0000000088a2", farm2, p2)
	e.sql(`INSERT INTO partner_settlements (id, farm_id, partner_id, contract_id, number, period_from, period_to, net_amount) VALUES ($1, $2, $3, $4, 'STL-2026-01-0001', '2026-01-01', '2026-01-31', 1)`,
		"01930000-0000-7000-8000-0000000088a3", farm2, p2, "01930000-0000-7000-8000-0000000088a1")
	b := "/v1/partners/" + p2
	kc, cl, st := "01930000-0000-7000-8000-0000000088a1", "01930000-0000-7000-8000-0000000088a2", "01930000-0000-7000-8000-0000000088a3"
	cases := []struct {
		m, path string
		body    any
	}{
		{"PATCH", b, map[string]any{"version": 1, "pic_name": "x"}},
		{"POST", b + "/contracts", map[string]any{"start_date": mtDay(-1), "end_date": mtDay(1)}},
		{"PATCH", b + "/contracts/" + kc, map[string]any{"version": 1, "note": "x"}},
		{"POST", b + "/contracts/" + kc + "/complete", map[string]any{"version": 1}},
		{"GET", b + "/claims", nil},
		{"POST", b + "/claims", map[string]any{"kind": "cost", "direction": "increase", "amount": 1, "description": "x"}},
		{"PATCH", b + "/claims/" + cl, map[string]any{"version": 1, "description": "y"}},
		{"POST", b + "/claims/" + cl + "/resolve", map[string]any{"decision": "approve", "version": 1}},
		{"GET", b + "/settlements", nil},
		{"POST", b + "/settlements/preview", map[string]any{"contract_id": kc, "period_from": "2026-01-01", "period_to": "2026-01-31"}},
		{"POST", b + "/settlements", map[string]any{"contract_id": kc, "period_from": "2026-01-01", "period_to": "2026-01-31"}},
		{"POST", b + "/settlements/" + st + "/approve", map[string]any{"version": 1}},
		{"POST", b + "/settlements/" + st + "/pay", map[string]any{"version": 1, "method": "cash", "amount": 1}},
		{"POST", b + "/settlements/" + st + "/cancel", map[string]any{"version": 1, "reason": "alasan"}},
	}
	for _, c := range cases {
		if r := e.do(c.m, c.path, e.fi, c.body); r.Status != 404 || errCode(r) != "not_found" {
			t.Errorf("%s %s: mau 404 not_found, dapat %d %s", c.m, c.path, r.Status, errCode(r))
		}
	}
	// Anak milik mitra lain di farm yang sama juga 404: kontrak/klaim/settlement seed Hasan lewat mitra Yusuf.
	yus := "/v1/partners/" + seedPartnerYusuf
	if r := e.do("PATCH", yus+"/contracts/01930000-0000-7000-8000-000000050353", e.fi, map[string]any{"version": 1, "note": "x"}); r.Status != 404 {
		t.Errorf("kontrak mitra lain: %d", r.Status)
	}
	if r := e.do("POST", yus+"/claims/"+seedMitraClaimOpen+"/resolve", e.fi, map[string]any{"decision": "approve", "version": 1}); r.Status != 404 {
		t.Errorf("klaim mitra lain: %d", r.Status)
	}
	if r := e.do("POST", yus+"/settlements/"+seedMitraSettlement+"/approve", e.fi, map[string]any{"version": 1}); r.Status != 404 {
		t.Errorf("settlement mitra lain: %d", r.Status)
	}

	// Seed dev: dua klaim, satu settlement draft pada Pak Hasan; saldo ledger milik seed keuangan tidak berubah.
	hb := "/v1/partners/" + seedPartnerHasan
	r := e.must(e.do("GET", hb+"/claims", e.fi, nil), 200, "klaim seed")
	if mtF(r.Body, "page", "total") != 2 || mtF(r.Body, "summary", "open_count") != 1 || mtF(r.Body, "summary", "open_amount") != 1_500_000 {
		t.Fatalf("klaim seed: %v", r.Body)
	}
	r = e.must(e.do("GET", hb+"/settlements", e.fi, nil), 200, "settlement seed")
	if mtF(r.Body, "page", "total") != 1 || mtS(r.Body, "data", 0, "number") != "STL-2026-11-0001" || mtS(r.Body, "data", 0, "contract", "number") != "KTR-2026-0007" {
		t.Fatalf("settlement seed: %v", r.Body)
	}
	if e.ledgerBalance(seedPartnerHasan) != 15_000_000 {
		t.Fatalf("saldo Hasan berubah oleh seed mitra: %v", e.ledgerBalance(seedPartnerHasan))
	}
	// Setujui klaim seed (kontrak non-eksplisit) dan settlement seed (draft) memakai versi sungguhan.
	e.must(e.do("POST", hb+"/claims/"+seedMitraClaimOpen+"/resolve", e.fi, map[string]any{"decision": "approve", "version": 1}), 200, "setujui klaim seed")
	e.must(e.do("POST", hb+"/settlements/"+seedMitraSettlement+"/approve", e.fi, map[string]any{"version": 1}), 200, "setujui settlement seed")
	if e.ledgerBalance(seedPartnerHasan) != 15_000_000-1_500_000+2_500_000 { // klaim seed = decrease
		t.Fatalf("saldo Hasan: %v", e.ledgerBalance(seedPartnerHasan))
	}
}
