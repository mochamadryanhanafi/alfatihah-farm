package app

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/admintools"
	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
	"afms-api/internal/platform/rbac"
)

// --- pembantu ---------------------------------------------------------------------

var idemCounter atomic.Int64

// post mengirim POST dengan Idempotency-Key unik.
func (h *harness) post(path, token string, body any) resp {
	h.t.Helper()
	return h.do("POST", path, token, body, map[string]string{"Idempotency-Key": fmt.Sprintf("at-%d", idemCounter.Add(1))})
}

func atData(r resp) map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func errMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

func atFieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}

func want(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %q, dapat %d %q: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

// monthsAgo mengembalikan bulan n bulan sebelum bulan berjalan (zona Jakarta): kunci "YYYY-MM" dan tanggal 15 bulan itu.
func monthsAgo(n int) (key, date string) {
	now := time.Now().In(httpx.Jakarta)
	t := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, httpx.Jakarta).AddDate(0, -n, 0)
	return t.Format("2006-01"), t.Format("2006-01") + "-15"
}

// makeUser membuat peran + akun uji dengan izin tertentu di farm dev; mengembalikan token.
func (h *harness) makeUser(code string, perms ...string) (userID, token string) {
	h.t.Helper()
	ctx := context.Background()
	q := h.app.DB.Pool()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		h.t.Fatal(err)
	}
	roleID, uid := id.New(), id.New()
	email := code + "@afms.test"
	steps := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true)`, []any{roleID, code}},
		{`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, []any{uid, "Uji " + code, email, hash}},
		{`INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, []any{DevFarmID, uid, roleID}},
	}
	for _, s := range steps {
		if _, err := q.Exec(ctx, s.sql, s.args...); err != nil {
			h.t.Fatal(err)
		}
	}
	for _, p := range perms {
		if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, roleID, p); err != nil {
			h.t.Fatal(err)
		}
	}
	return uid, h.login(email)
}

// grantFinanceAdjust memberi peran finance dev izin period.adjust (belum ada di matriks dev).
func (h *harness) grantFinanceAdjust() {
	h.t.Helper()
	if _, err := h.app.DB.Pool().Exec(context.Background(),
		`INSERT INTO role_permissions (role_id, permission) SELECT id, 'period.adjust' FROM roles WHERE code = 'finance' ON CONFLICT DO NOTHING`); err != nil {
		h.t.Fatal(err)
	}
}

type fakeWarnings struct{ n int }

func (f *fakeWarnings) Warnings(context.Context, string, time.Time, time.Time) ([]admintools.WarningCount, error) {
	return []admintools.WarningCount{{Code: "draft_sales_orders", Count: f.n}}, nil
}

func withWarnings(t *testing.T, n int) {
	t.Helper()
	old := AdminToolsWarnings
	AdminToolsWarnings = []admintools.WarningSource{&fakeWarnings{n: n}}
	t.Cleanup(func() { AdminToolsWarnings = old })
}

// postExpense mencatat biaya via API (finance) pada tanggal tertentu; mengembalikan id dan nomor.
func (h *harness) postExpense(tok, date string, amount int64) (string, string) {
	h.t.Helper()
	r := h.post("/v1/expenses", tok, map[string]any{"date": date, "category_id": DevCategoryOperational, "amount": amount, "description": "uji"})
	want(h.t, r, 201, "")
	d := atData(r)
	return d["id"].(string), d["number"].(string)
}

func (h *harness) closePeriod(tok, key string) resp {
	return h.post("/v1/accounting-periods", tok, map[string]any{"period": key, "acknowledge_warnings": true})
}

// --- rute -------------------------------------------------------------------------

func TestAdminToolsSemuaRuteTerdaftar(t *testing.T) {
	h := newHarness(t)
	handlers := map[string]bool{"period.": true, "adjustment.": true, "exporter.Create": true, "report.ExportAsync": true, "job.Get": true}
	n := 0
	for _, rt := range designedRoutes {
		match := false
		for p := range handlers {
			if strings.HasPrefix(rt.Handler, p) {
				match = true
			}
		}
		if !match {
			continue
		}
		n++
		if !h.app.Router.Implemented(rt) {
			t.Errorf("%s (%s) belum punya handler nyata", rt.Key(), rt.Handler)
		}
	}
	if n != 12 {
		t.Fatalf("mau 12 endpoint admintools pada desain, ditemukan %d", n)
	}
}

// --- periode ----------------------------------------------------------------------

func TestPeriodePreviewDanTutup(t *testing.T) {
	withWarnings(t, 3)
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	mgr := h.login("manager@afms.test")
	abk := h.login("abk@afms.test")
	oct, octDate := monthsAgo(1)
	cur, _ := monthsAgo(0)

	// Izin: manager/abk tanpa period.manage → 403 (preview & tutup); daftar butuh period.view.
	for _, tok := range []string{mgr, abk} {
		want(t, h.do("GET", "/v1/accounting-periods/preview?period="+oct, tok, nil, nil), 403, "forbidden")
		want(t, h.post("/v1/accounting-periods", tok, map[string]any{"period": oct}), 403, "forbidden")
		want(t, h.do("GET", "/v1/accounting-periods", tok, nil, nil), 403, "forbidden")
	}

	// Preview.
	r := h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil)
	want(t, r, 200, "")
	d := atData(r)
	ws := d["warnings"].([]any)
	if d["period"] != oct || d["can_close"] != true || len(ws) != 1 || ws[0].(map[string]any)["message"] != "3 sales order masih draft pada periode ini." ||
		ws[0].(map[string]any)["count"].(float64) != 3 || ws[0].(map[string]any)["code"] != "draft_sales_orders" {
		t.Fatalf("preview tidak sesuai: %v", d)
	}
	r = h.do("GET", "/v1/accounting-periods/preview?period="+cur, fin, nil, nil)
	if d := atData(r); d["can_close"] != false || d["reason_code"] != "not_ended" {
		t.Fatalf("bulan berjalan mau not_ended: %v", d)
	}
	r = h.do("GET", "/v1/accounting-periods/preview?period=2026-13", fin, nil, nil)
	want(t, r, 422, "validation_failed")
	if errMsg(r) != "Periode tidak valid." {
		t.Fatalf("pesan: %s", errMsg(r))
	}

	// Validasi tutup: semua galat sekaligus.
	r = h.post("/v1/accounting-periods", fin, map[string]any{"period": cur, "note": strings.Repeat("x", 501)})
	want(t, r, 422, "validation_failed")
	m := atFieldMsgs(r)
	if m["period"] != "Periode yang belum berakhir tidak dapat ditutup." || m["note"] != "Catatan maksimal 500 karakter." {
		t.Fatalf("pesan validasi: %v", m)
	}
	r = h.post("/v1/accounting-periods", fin, map[string]any{"period": "oktober"})
	if atFieldMsgs(r)["period"] != "Periode tidak valid." {
		t.Fatalf("period salah bentuk: %v", r.Body)
	}
	// Peringatan belum dikonfirmasi.
	r = h.post("/v1/accounting-periods", fin, map[string]any{"period": oct})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["acknowledge_warnings"] != "Ada 1 peringatan. Centang konfirmasi untuk melanjutkan." {
		t.Fatalf("ack: %v", r.Body)
	}

	// Tutup (201) + replay idempoten.
	key := map[string]string{"Idempotency-Key": "tutup-1"}
	body := map[string]any{"period": oct, "note": "  Tutup buku  ", "acknowledge_warnings": true}
	r = h.do("POST", "/v1/accounting-periods", fin, body, key)
	want(t, r, 201, "")
	d = atData(r)
	if d["period"] != oct || d["status"] != "closed" || d["note"] != "Tutup buku" || d["version"].(float64) < 2 ||
		d["date_from"] != oct+"-01" || d["closed_by"].(map[string]any)["name"] != "Finance Contoh" {
		t.Fatalf("periode tidak sesuai: %v", d)
	}
	if acts := d["allowed_actions"].([]any); len(acts) != 1 || acts[0] != "reopen" {
		t.Fatalf("allowed_actions: %v", acts)
	}
	periodID := d["id"].(string)
	r2 := h.do("POST", "/v1/accounting-periods", fin, body, key)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || atData(r2)["id"] != periodID {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	// Tutup lagi → 409.
	r = h.closePeriod(fin, oct)
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Periode sudah ditutup." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	// Preview periode tertutup.
	if d := atData(h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil)); d["can_close"] != false || d["reason_code"] != "already_closed" {
		t.Fatalf("already_closed: %v", d)
	}

	// Efek lintas modul: biaya bertanggal di periode tertutup ditolak.
	r = h.post("/v1/expenses", fin, map[string]any{"date": octDate, "category_id": DevCategoryOperational, "amount": 1000})
	want(t, r, 422, "period_closed")

	// Daftar + ringkasan.
	r = h.do("GET", "/v1/accounting-periods", fin, nil, nil)
	want(t, r, 200, "")
	items := r.Body["data"].([]any)
	sum := r.Body["summary"].(map[string]any)
	if len(items) != 2 || items[0].(map[string]any)["period"] != oct || items[1].(map[string]any)["period"] != "2026-05" {
		t.Fatalf("daftar mau [%s, 2026-05]: %v", oct, items)
	}
	if sum["closed_count"].(float64) != 2 || sum["last_closed_period"] != oct {
		t.Fatalf("ringkasan: %v", sum)
	}
	if acts := items[1].(map[string]any)["allowed_actions"].([]any); len(acts) != 0 {
		t.Fatalf("periode Mei bukan yang terakhir: tak boleh reopen, dapat %v", acts)
	}
	// Saringan + paging.
	r = h.do("GET", "/v1/accounting-periods?limit=1", fin, nil, nil)
	pg := r.Body["page"].(map[string]any)
	if len(r.Body["data"].([]any)) != 1 || pg["has_more"] != true || pg["total"].(float64) != 2 || pg["next_cursor"] == nil {
		t.Fatalf("paging: %v", r.Body)
	}
	r = h.do("GET", "/v1/accounting-periods?limit=1&cursor="+url.QueryEscape(pg["next_cursor"].(string)), fin, nil, nil)
	if it := r.Body["data"].([]any); len(it) != 1 || it[0].(map[string]any)["period"] != "2026-05" || r.Body["page"].(map[string]any)["has_more"] != false {
		t.Fatalf("halaman 2: %v", r.Body)
	}
	if r := h.do("GET", "/v1/accounting-periods?status=open", fin, nil, nil); len(r.Body["data"].([]any)) != 0 {
		t.Fatalf("status=open mau kosong: %v", r.Body)
	}
	want(t, h.do("GET", "/v1/accounting-periods?status=aneh", fin, nil, nil), 400, "bad_request")
	if r := h.do("GET", "/v1/accounting-periods?q=2026-05&year=2026&sort=period", fin, nil, nil); len(r.Body["data"].([]any)) != 1 {
		t.Fatalf("q+year: %v", r.Body)
	}

	// Audit tercatat (tanpa nominal).
	var n int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'period.close' AND entity_id = $1`, periodID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit close: %d %v", n, err)
	}
}

func TestPeriodeBukaKembali(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	oct, _ := monthsAgo(1)
	sep, _ := monthsAgo(2)

	idOf := func(key string) (string, float64) {
		r := h.do("GET", "/v1/accounting-periods?q="+key, fin, nil, nil)
		it := r.Body["data"].([]any)
		if len(it) != 1 {
			t.Fatalf("periode %s tak ditemukan: %v", key, r.Body)
		}
		d := it[0].(map[string]any)
		return d["id"].(string), d["version"].(float64)
	}
	want(t, h.closePeriod(fin, sep), 201, "")
	want(t, h.closePeriod(fin, oct), 201, "")
	sepID, sepVer := idOf(sep)
	octID, octVer := idOf(oct)

	// Validasi: alasan & version.
	r := h.post("/v1/accounting-periods/"+octID+"/reopen", fin, map[string]any{"reason": "ya"})
	want(t, r, 422, "validation_failed")
	m := atFieldMsgs(r)
	if m["reason"] != "Alasan wajib diisi (minimal 5 karakter)." || m["version"] != "Field version wajib diisi." {
		t.Fatalf("validasi: %v", m)
	}
	r = h.post("/v1/accounting-periods/"+octID+"/reopen", fin, map[string]any{"reason": strings.Repeat("a", 501), "version": octVer})
	if atFieldMsgs(r)["reason"] != "Alasan maksimal 500 karakter." {
		t.Fatalf("too_long: %v", r.Body)
	}
	// Ada periode sesudahnya yang closed.
	r = h.post("/v1/accounting-periods/"+sepID+"/reopen", fin, map[string]any{"reason": "Koreksi September", "version": sepVer})
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Buka kembali periode setelahnya terlebih dahulu." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	// Daftar: hanya yang terakhir yang boleh reopen.
	for _, it := range h.do("GET", "/v1/accounting-periods", fin, nil, nil).Body["data"].([]any) {
		d := it.(map[string]any)
		wantReopen := d["period"] == oct
		if got := len(d["allowed_actions"].([]any)) == 1; got != wantReopen {
			t.Fatalf("allowed_actions %v salah: %v", d["period"], d["allowed_actions"])
		}
	}
	// Versi basi.
	want(t, h.post("/v1/accounting-periods/"+octID+"/reopen", fin, map[string]any{"reason": "Koreksi Oktober", "version": 99}), 409, "stale_version")
	// Tidak ada / farm lain → 404.
	want(t, h.post("/v1/accounting-periods/"+id.New()+"/reopen", fin, map[string]any{"reason": "Koreksi Oktober", "version": 1}), 404, "not_found")
	otherFarm := id.New()
	foreign := id.New()
	pool := h.app.DB.Pool()
	if _, err := pool.Exec(context.Background(), `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, otherFarm); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `INSERT INTO accounting_periods (farm_id, year, month, status, closed_at, id) VALUES ($1, 2026, 1, 'closed', now(), $2)`, otherFarm, foreign); err != nil {
		t.Fatal(err)
	}
	want(t, h.post("/v1/accounting-periods/"+foreign+"/reopen", fin, map[string]any{"reason": "Koreksi farm lain", "version": 1}), 404, "not_found")

	// Buka kembali Oktober → open; lalu September; transaksi bisa diposting lagi.
	r = h.post("/v1/accounting-periods/"+octID+"/reopen", fin, map[string]any{"reason": "  Koreksi Oktober  ", "version": octVer})
	want(t, r, 200, "")
	d := atData(r)
	if d["status"] != "open" || d["reopen_reason"] != "Koreksi Oktober" || d["reopened_by"].(map[string]any)["name"] != "Finance Contoh" ||
		d["reopened_at"] == nil || len(d["allowed_actions"].([]any)) != 0 {
		t.Fatalf("reopen: %v", d)
	}
	want(t, h.post("/v1/accounting-periods/"+octID+"/reopen", fin, map[string]any{"reason": "Koreksi lagi", "version": d["version"]}), 409, "state_conflict")
	h.postExpense(fin, oct+"-10", 5000) // periode terbuka lagi

	_, sepVer = idOf(sep)
	want(t, h.post("/v1/accounting-periods/"+sepID+"/reopen", fin, map[string]any{"reason": "Koreksi September", "version": sepVer}), 200, "")

	// Tutup ulang periode yang dibuka kembali → 200 (baris sama), bukan 201.
	r = h.closePeriod(fin, oct)
	want(t, r, 200, "")
	if atData(r)["id"] != octID || atData(r)["reopen_reason"] != "Koreksi Oktober" {
		t.Fatalf("tutup ulang: %v", atData(r))
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action IN ('period.close', 'period.reopen')`).Scan(&n); err != nil || n != 5 {
		t.Fatalf("audit mau 5 (3 tutup + 2 buka), dapat %d %v", n, err)
	}
}

// Konkurensi (1): transaksi yang sedang memposting menahan penutupan; penutupan menunggu lalu berhasil.
func TestPeriodeKonkurensiPostingMenahanPenutupan(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	oct, octDate := monthsAgo(1)
	date, _ := httpx.ParseDate(octDate)
	d := h.app.DB
	// Baris periode terbuka sudah ada (Preview menyiapkannya).
	want(t, h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil), 200, "")

	locked, release := make(chan struct{}), make(chan struct{})
	posterDone := make(chan error, 1)
	go func() {
		posterDone <- d.InTx(context.Background(), func(ctx context.Context) error {
			closed, err := period.IsClosed(ctx, d.Q(ctx), DevFarmID, date) // FOR SHARE
			if err != nil || closed {
				return fmt.Errorf("periode seharusnya terbuka: %v %v", closed, err)
			}
			close(locked)
			<-release
			_, _, err = expense.PostSystem(ctx, d.Q(ctx), expense.SystemInput{FarmID: DevFarmID, Date: date, Group: "operational", Amount: 7000, SourceRef: "uji-konkurensi-1"})
			return err
		})
	}()
	<-locked
	closeDone := make(chan resp, 1)
	go func() { closeDone <- h.closePeriod(fin, oct) }()
	select {
	case r := <-closeDone:
		t.Fatalf("penutupan tidak boleh selesai selagi posting menahan kunci: %d", r.Status)
	case <-time.After(500 * time.Millisecond):
	}
	close(release)
	if err := <-posterDone; err != nil {
		t.Fatal(err)
	}
	r := <-closeDone
	want(t, r, 201, "")
	var n int
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE source_ref = 'uji-konkurensi-1'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("posting yang lebih dulu memegang kunci harus tetap tercatat: %d %v", n, err)
	}
}

// Konkurensi (2): penutupan yang memegang kunci menahan posting; posting sesudahnya melihat closed (tidak lolos).
func TestPeriodeKonkurensiPenutupanMenahanPosting(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	oct, octDate := monthsAgo(1)
	d := h.app.DB
	want(t, h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil), 200, "")

	svc := admintools.NewPeriodService(d, admintools.NewPeriodStore(d), nil)
	p := &auth.Principal{UserID: "01930000-0000-7000-8000-0000000000a4", Name: "Finance Contoh", FarmID: DevFarmID, Permissions: rbac.NewSet("*")}
	locked, release := make(chan struct{}), make(chan struct{})
	closerDone := make(chan error, 1)
	go func() {
		closerDone <- d.InTx(context.Background(), func(ctx context.Context) error {
			if _, _, err := svc.Close(ctx, p, admintools.CloseInput{Period: oct}); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked
	posterDone := make(chan resp, 1)
	go func() {
		posterDone <- h.post("/v1/expenses", fin, map[string]any{"date": octDate, "category_id": DevCategoryOperational, "amount": 9000})
	}()
	select {
	case r := <-posterDone:
		t.Fatalf("posting tidak boleh selesai selagi penutupan memegang kunci: %d %v", r.Status, r.Body)
	case <-time.After(500 * time.Millisecond):
	}
	close(release)
	if err := <-closerDone; err != nil {
		t.Fatal(err)
	}
	r := <-posterDone
	want(t, r, 422, "period_closed")
	var n int
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE date = $1 AND amount = 9000`, octDate).Scan(&n); err != nil || n != 0 {
		t.Fatalf("tidak boleh ada posting yang lolos: %d %v", n, err)
	}
}

// Konkurensi (3): banyak posting paralel melawan satu penutupan; setelah penutupan selesai tidak ada yang lolos.
func TestPeriodeKonkurensiAcak(t *testing.T) {
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	oct, octDate := monthsAgo(1)
	want(t, h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil), 200, "")

	const posters = 24
	var wg sync.WaitGroup
	var ok, closedErr, other atomic.Int64
	start := make(chan struct{})
	for i := 0; i < posters; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if i == posters/2 {
				if r := h.closePeriod(fin, oct); r.Status != 201 {
					other.Add(1)
				}
				return
			}
			switch r := h.post("/v1/expenses", fin, map[string]any{"date": octDate, "category_id": DevCategoryOperational, "amount": 100 + i}); {
			case r.Status == 201:
				ok.Add(1)
			case r.Status == 422 && errCode(r) == "period_closed":
				closedErr.Add(1)
			default:
				other.Add(1)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if other.Load() != 0 {
		t.Fatalf("respons tak terduga: %d", other.Load())
	}
	// Selesai: semua posting berikutnya harus ditolak.
	for i := 0; i < 5; i++ {
		want(t, h.post("/v1/expenses", fin, map[string]any{"date": octDate, "category_id": DevCategoryOperational, "amount": 500 + i}), 422, "period_closed")
	}
	var leaked, total int
	pool := h.app.DB.Pool()
	// Yang lolos hanya yang transaksinya bermula SEBELUM penutupan; tak ada yang dibuat sesudah closed_at.
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM expenses e JOIN accounting_periods ap
		ON ap.farm_id = e.farm_id AND ap.year = extract(year FROM e.date) AND ap.month = extract(month FROM e.date)
		WHERE e.date = $1 AND e.created_at > ap.closed_at`, octDate).Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("ada posting lolos sesudah penutupan: %d %v", leaked, err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE date = $1`, octDate).Scan(&total); err != nil || int64(total) != ok.Load() {
		t.Fatalf("jumlah biaya %d harus sama dengan posting sukses %d (%v)", total, ok.Load(), err)
	}
	t.Logf("sukses=%d ditolak=%d", ok.Load(), closedErr.Load())
}

// --- Adjustment -------------------------------------------------------------------

func TestAdjustmentAlurLengkap(t *testing.T) {
	h := newHarness(t)
	h.grantFinanceAdjust()
	fin := h.login("finance@afms.test")
	sa := h.login("superadmin@afms.test")
	mgr := h.login("manager@afms.test")
	oct, octDate := monthsAgo(1)
	expID, expNo := h.postExpense(fin, octDate, 750000)
	today := time.Now().In(httpx.Jakarta).Format("2006-01-02")

	// Sebelum periode ditutup: sumber bukan di periode closed.
	body := map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": -250000, "reason": "Nominal salah catat"}
	r := h.post("/v1/adjustments", fin, body)
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["source_id"] != "Dokumen sumber tidak berada di periode yang ditutup. Ubah langsung." {
		t.Fatalf("pesan: %v", r.Body)
	}
	want(t, h.closePeriod(fin, oct), 201, "")

	// Validasi: semua galat sekaligus.
	r = h.post("/v1/adjustments", fin, map[string]any{"amount_delta": 0, "reason": "x", "description": strings.Repeat("d", 201)})
	want(t, r, 422, "validation_failed")
	m := atFieldMsgs(r)
	if m["kind"] != "Jenis adjustment wajib dipilih." || m["source_id"] != "Dokumen sumber wajib dipilih." ||
		m["amount_delta"] != "Nominal koreksi tidak boleh 0." || m["reason"] != "Alasan wajib diisi (minimal 5 karakter)." ||
		m["description"] != "Keterangan maksimal 200 karakter." {
		t.Fatalf("validasi: %v", m)
	}
	// Sumber tidak ada → 404; kategori tidak ada; tanggal efektif di periode closed.
	want(t, h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": id.New(), "amount_delta": 1, "reason": "Alasan uji"}), 404, "not_found")
	r = h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 5, "reason": "Alasan uji", "category_id": id.New()})
	if atFieldMsgs(r)["category_id"] != "Kategori tidak ditemukan." {
		t.Fatalf("kategori: %v", r.Body)
	}
	r = h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 5, "reason": "Alasan uji", "effective_date": octDate})
	want(t, r, 422, "period_closed")
	if errMsg(r) != "Tanggal efektif harus di periode yang masih terbuka." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	// Jenis pendapatan: port Keuangan kini terpasang (adapters_exporters) → pendapatan tak dikenal = 404.
	want(t, h.post("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": id.New(), "amount_delta": 5, "reason": "Alasan uji"}), 404, "not_found")

	// Ajukan.
	key := map[string]string{"Idempotency-Key": "adj-1"}
	r = h.do("POST", "/v1/adjustments", fin, body, key)
	want(t, r, 201, "")
	a := atData(r)
	adjID := a["id"].(string)
	if a["status"] != "pending" || a["amount_delta"].(float64) != -250000 || a["effective_date"] != today || a["source_period"] != oct ||
		a["source"].(map[string]any)["number"] != expNo || a["source"].(map[string]any)["type"] != "expense" ||
		a["category"].(map[string]any)["name"] != "Operasional Kandang" || a["requested_by"].(map[string]any)["name"] != "Finance Contoh" ||
		!strings.HasPrefix(a["number"].(string), "ADJ-") || a["result"] != nil {
		t.Fatalf("adjustment: %v", a)
	}
	if acts := a["allowed_actions"].([]any); len(acts) != 0 { // finance tak punya period.approve
		t.Fatalf("allowed_actions pengaju: %v", acts)
	}
	if r2 := h.do("POST", "/v1/adjustments", fin, body, key); r2.Header.Get("Idempotent-Replayed") != "true" || atData(r2)["id"] != adjID {
		t.Fatalf("replay idempoten gagal")
	}
	// Mengajukan tidak mengubah angka apa pun.
	var cnt int
	pool := h.app.DB.Pool()
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE source = 'system'`).Scan(&cnt); err != nil || cnt != 0 {
		t.Fatalf("pengajuan tidak boleh membuat biaya: %d %v", cnt, err)
	}

	want(t, h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 2000, "reason": "Pengajuan kedua"}), 201, "")
	// Daftar & detail; filter; ringkasan.
	r = h.do("GET", "/v1/adjustments?status=pending&period="+oct, fin, nil, nil)
	want(t, r, 200, "")
	if len(r.Body["data"].([]any)) != 2 || r.Body["summary"].(map[string]any)["pending_count"].(float64) != 2 { // + seed
		t.Fatalf("daftar: %v", r.Body)
	}
	if len(h.do("GET", "/v1/adjustments?q="+expNo, fin, nil, nil).Body["data"].([]any)) != 2 {
		t.Fatal("q nomor sumber")
	}
	want(t, h.do("GET", "/v1/adjustments?kind=aneh", fin, nil, nil), 400, "bad_request")
	want(t, h.do("GET", "/v1/adjustments?period=oktober", fin, nil, nil), 400, "bad_request")
	r = h.do("GET", "/v1/adjustments?limit=1", fin, nil, nil)
	pg := r.Body["page"].(map[string]any)
	if pg["has_more"] != true || pg["total"].(float64) != 2 {
		t.Fatalf("paging: %v", r.Body)
	}
	r2 := h.do("GET", "/v1/adjustments?limit=1&cursor="+url.QueryEscape(pg["next_cursor"].(string)), fin, nil, nil)
	if len(r2.Body["data"].([]any)) != 1 || r2.Body["data"].([]any)[0].(map[string]any)["id"] == r.Body["data"].([]any)[0].(map[string]any)["id"] ||
		r2.Body["page"].(map[string]any)["has_more"] != false {
		t.Fatalf("halaman 2: %v", r2.Body)
	}
	want(t, h.do("GET", "/v1/adjustments/"+adjID, fin, nil, nil), 200, "")
	want(t, h.do("GET", "/v1/adjustments/"+id.New(), fin, nil, nil), 404, "not_found")
	// Peran tanpa period.view → 403; period.view tanpa finance.view → 403 (isinya uang).
	want(t, h.do("GET", "/v1/adjustments", mgr, nil, nil), 403, "forbidden")
	_, noMoney := h.makeUser("tanpa_uang", "period.view", "period.adjust")
	want(t, h.do("GET", "/v1/adjustments", noMoney, nil, nil), 403, "forbidden")
	want(t, h.do("GET", "/v1/adjustments/"+adjID, noMoney, nil, nil), 403, "forbidden")
	want(t, h.post("/v1/adjustments", noMoney, body), 403, "forbidden")

	// Pengaju tidak boleh memutuskan sendiri: super admin mengajukan, lalu menyetujui sendiri → 403.
	r = h.post("/v1/adjustments", sa, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 1000, "reason": "Uji pemisahan tugas"})
	want(t, r, 201, "")
	selfID := atData(r)["id"].(string)
	r = h.post("/v1/adjustments/"+selfID+"/approve", sa, map[string]any{"version": 1})
	want(t, r, 403, "forbidden")
	if errMsg(r) != "Pengaju tidak dapat menyetujui atau menolak adjustment sendiri." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	want(t, h.post("/v1/adjustments/"+selfID+"/reject", sa, map[string]any{"note": "Tolak sendiri", "version": 1}), 403, "forbidden")
	// Finance tak punya period.approve (router).
	want(t, h.post("/v1/adjustments/"+adjID+"/approve", fin, map[string]any{"version": 1}), 403, "forbidden")

	// Detail untuk penyetuju memuat approve/reject.
	if acts := atData(h.do("GET", "/v1/adjustments/"+adjID, sa, nil, nil))["allowed_actions"].([]any); len(acts) != 2 {
		t.Fatalf("allowed_actions penyetuju: %v", acts)
	}
	// Validasi persetujuan.
	r = h.post("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"note": strings.Repeat("n", 301)})
	want(t, r, 422, "validation_failed")
	if m := atFieldMsgs(r); m["note"] != "Catatan maksimal 300 karakter." || m["version"] != "Field version wajib diisi." {
		t.Fatalf("validasi approve: %v", m)
	}
	want(t, h.post("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"version": 9}), 409, "stale_version")

	// Setujui: entri Biaya koreksi (negatif, system) tercipta.
	r = h.post("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"note": "Sesuai nota", "version": 1})
	want(t, r, 200, "")
	a = atData(r)
	res, _ := a["result"].(map[string]any)
	if a["status"] != "approved" || a["decided_by"].(map[string]any)["name"] != "Super Admin Contoh" || a["decision_note"] != "Sesuai nota" ||
		res == nil || res["type"] != "expense" || !strings.HasPrefix(res["number"].(string), "BIAYA-") || len(a["allowed_actions"].([]any)) != 0 {
		t.Fatalf("approve: %v", a)
	}
	var amt int64
	var src, ref, status, date string
	if err := pool.QueryRow(context.Background(), `SELECT amount, source, source_ref, status, to_char(date, 'YYYY-MM-DD') FROM expenses WHERE id = $1`, res["id"]).Scan(&amt, &src, &ref, &status, &date); err != nil {
		t.Fatal(err)
	}
	if amt != -250000 || src != "system" || status != "posted" || date != today || ref != "adjustment-"+a["number"].(string) {
		t.Fatalf("entri koreksi: %d %s %s %s %s", amt, src, status, date, ref)
	}
	// Biaya asli tidak berubah.
	if err := pool.QueryRow(context.Background(), `SELECT amount FROM expenses WHERE id = $1`, expID).Scan(&amt); err != nil || amt != 750000 {
		t.Fatalf("biaya sumber berubah: %d %v", amt, err)
	}
	// Putuskan lagi → 409; Biaya manual tetap tak bisa bernilai <= 0 lewat API.
	want(t, h.post("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"version": 2}), 409, "state_conflict")
	r = h.post("/v1/adjustments/"+adjID+"/reject", sa, map[string]any{"note": "Terlambat menolak", "version": 2})
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Adjustment sudah diputuskan." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	want(t, h.post("/v1/expenses", fin, map[string]any{"date": today, "category_id": DevCategoryOperational, "amount": -5}), 422, "validation_failed")

	// Tolak: catatan wajib; tidak ada entri.
	r = h.post("/v1/adjustments/"+selfID+"/reject", fin, map[string]any{"note": "Tolak", "version": 1}) // finance tanpa approve → 403 router
	want(t, r, 403, "forbidden")
	// Ajukan lagi oleh finance, tolak oleh super admin.
	r = h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 4000, "reason": "Uji penolakan"})
	rejID := atData(r)["id"].(string)
	r = h.post("/v1/adjustments/"+rejID+"/reject", sa, map[string]any{"version": 1})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["note"] != "Alasan wajib diisi (minimal 5 karakter)." {
		t.Fatalf("note wajib: %v", r.Body)
	}
	r = h.post("/v1/adjustments/"+rejID+"/reject", sa, map[string]any{"note": "Tidak sesuai bukti", "version": 1})
	want(t, r, 200, "")
	if d := atData(r); d["status"] != "rejected" || d["result"] != nil || d["decision_note"] != "Tidak sesuai bukti" {
		t.Fatalf("reject: %v", d)
	}
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE source = 'system'`).Scan(&cnt); err != nil || cnt != 1 {
		t.Fatalf("hanya satu entri koreksi: %d %v", cnt, err)
	}

	// Saat disetujui, tanggal efektif sudah di periode closed → 422 period_closed (tanggal efektif diubah langsung di DB
	// untuk meniru periode yang ditutup setelah pengajuan).
	r = h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 3000, "reason": "Uji tutup periode"})
	lateID := atData(r)["id"].(string)
	if _, err := pool.Exec(context.Background(), `UPDATE adjustments SET effective_date = $2 WHERE id = $1`, lateID, octDate); err != nil {
		t.Fatal(err)
	}
	r = h.post("/v1/adjustments/"+lateID+"/approve", sa, map[string]any{"version": 1})
	want(t, r, 422, "period_closed")
	if d := atData(h.do("GET", "/v1/adjustments/"+lateID, sa, nil, nil)); d["status"] != "pending" {
		t.Fatalf("galat harus membatalkan seluruh efek: %v", d)
	}

	// Audit: tanpa nominal mentah.
	var changes string
	if err := pool.QueryRow(context.Background(), `SELECT changes::text FROM audit_log WHERE action = 'adjustment.approve' AND entity_id = $1`, adjID).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(changes, "250000") {
		t.Fatalf("audit memuat nominal mentah: %s", changes)
	}
	// Lingkup farm: adjustment farm lain → 404.
	other := id.New()
	if _, err := pool.Exec(context.Background(), `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, other); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE adjustments SET farm_id = $2 WHERE id = $1`, rejID, other); err != nil {
		t.Fatal(err)
	}
	want(t, h.do("GET", "/v1/adjustments/"+rejID, sa, nil, nil), 404, "not_found")
}

// Persetujuan ganda serentak: tepat satu yang berhasil, tepat satu entri koreksi.
func TestAdjustmentPersetujuanSerentak(t *testing.T) {
	h := newHarness(t)
	h.grantFinanceAdjust()
	fin := h.login("finance@afms.test")
	sa := h.login("superadmin@afms.test")
	_, appr := h.makeUser("penyetuju2", "period.approve", "finance.view", "period.view")
	oct, octDate := monthsAgo(1)
	expID, _ := h.postExpense(fin, octDate, 100000)
	want(t, h.closePeriod(fin, oct), 201, "")
	r := h.post("/v1/adjustments", fin, map[string]any{"kind": "expense_correction", "source_id": expID, "amount_delta": 1234, "reason": "Uji serentak"})
	adjID := atData(r)["id"].(string)

	var wg sync.WaitGroup
	var okN, conflict atomic.Int64
	for _, tok := range []string{sa, appr, sa, appr} {
		wg.Add(1)
		go func(tok string) {
			defer wg.Done()
			switch r := h.post("/v1/adjustments/"+adjID+"/approve", tok, map[string]any{"version": 1}); r.Status {
			case 200:
				okN.Add(1)
			case 409:
				conflict.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}(tok)
	}
	wg.Wait()
	var n int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM expenses WHERE source = 'system'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if okN.Load() != 1 || conflict.Load() != 3 || n != 1 {
		t.Fatalf("ok=%d konflik=%d entri=%d (mau 1/3/1)", okN.Load(), conflict.Load(), n)
	}
}

// Port RevenueCorrection (diisi domain Keuangan nanti): adjustment pendapatan memakai port.
type fakeRevenue struct {
	posted []admintools.RevenueCorrectionInput
	date   time.Time
}

func (f *fakeRevenue) Source(_ context.Context, _ string, revenueID string) (*admintools.SourceDoc, error) {
	return &admintools.SourceDoc{ID: revenueID, Number: "PEND-2026-01-0001", Date: f.date, CategoryID: "01930000-0000-7000-8000-0000000000e1", CategoryName: "Penjualan Ternak"}, nil
}
func (f *fakeRevenue) Category(context.Context, string, string) (*admintools.Ref, error) {
	return nil, nil
}
func (f *fakeRevenue) Post(_ context.Context, in admintools.RevenueCorrectionInput) (admintools.Ref, error) {
	f.posted = append(f.posted, in)
	return admintools.Ref{ID: id.New(), Name: "PEND-KOREKSI-1"}, nil
}

func TestAdjustmentPendapatanLewatPort(t *testing.T) {
	_, octDate := monthsAgo(1)
	d, _ := httpx.ParseDate(octDate)
	fake := &fakeRevenue{date: d}
	old := AdminToolsRevenue
	AdminToolsRevenue = fake
	t.Cleanup(func() { AdminToolsRevenue = old })
	h := newHarness(t)
	h.grantFinanceAdjust()
	fin, sa := h.login("finance@afms.test"), h.login("superadmin@afms.test")
	oct, _ := monthsAgo(1)
	want(t, h.closePeriod(fin, oct), 201, "")
	r := h.post("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": id.New(), "amount_delta": 55000, "reason": "Koreksi pendapatan"})
	want(t, r, 201, "")
	adjID := atData(r)["id"].(string)
	if atData(r)["source"].(map[string]any)["type"] != "revenue" || atData(r)["category"].(map[string]any)["name"] != "Penjualan Ternak" {
		t.Fatalf("sumber: %v", atData(r))
	}
	r = h.post("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"version": 1})
	want(t, r, 200, "")
	if len(fake.posted) != 1 || fake.posted[0].AmountDelta != 55000 || !strings.HasPrefix(fake.posted[0].SourceRef, "adjustment-ADJ-") ||
		atData(r)["result"].(map[string]any)["number"] != "PEND-KOREKSI-1" || atData(r)["result"].(map[string]any)["type"] != "revenue" {
		t.Fatalf("port: %+v %v", fake.posted, atData(r))
	}
}

// --- ekspor & pekerjaan latar ------------------------------------------------------

// fakeExporter meniru exporter domain Keuangan (resource "expenses").
type fakeExporter struct {
	mu      sync.Mutex
	rows    int  // jumlah baris yang dilaporkan Count
	failing bool // Each gagal
}

var (
	testExporter = &fakeExporter{rows: 3}
)

func (f *fakeExporter) Resource() string       { return "expenses" }
func (f *fakeExporter) ViewPermission() string { return "finance.view" }
func (f *fakeExporter) FilterNames() []string  { return []string{"category_id", "q"} }
func (f *fakeExporter) Open(_ context.Context, p *auth.Principal, req admintools.ExportRequest) (admintools.Source, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return &fakeSource{n: f.rows, failing: f.failing, farm: p.FarmID}, nil
}

type fakeSource struct {
	n       int
	failing bool
	farm    string
}

func (s *fakeSource) Columns() []string                  { return []string{"Nomor", "Tanggal", "Nominal", "Keterangan"} }
func (s *fakeSource) Count(context.Context) (int, error) { return s.n, nil }
func (s *fakeSource) Each(_ context.Context, fn func([]string) error) error {
	if s.failing {
		return fmt.Errorf("rahasia internal: koneksi putus")
	}
	for i := 0; i < s.n && i < admintools.MaxExportRows; i++ {
		desc := "Beli pakan, \"premium\""
		if i == 1 {
			desc = "=HYPERLINK(\"http://x\")"
		}
		if err := fn([]string{fmt.Sprintf("BIAYA-%05d", i+1), "2026-11-13", fmt.Sprint(250000 + i), desc}); err != nil {
			return err
		}
	}
	return nil
}

func setupExporter(t *testing.T, rows int, failing bool) {
	t.Helper()
	// Exporter palsu menggantikan exporter nyata "expenses" pada perakitan aplikasi berikutnya (adaptExporters); panggil sebelum newHarness.
	t.Cleanup(aexOverride(testExporter))
	testExporter.mu.Lock()
	testExporter.rows, testExporter.failing = rows, failing
	testExporter.mu.Unlock()
}

func download(t *testing.T, rawURL string) *httptest.ResponseRecorder {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	AdminToolsFileHandler.ServeHTTP(rec, httptest.NewRequest("GET", u.RequestURI(), nil))
	return rec
}

func TestEksporSinkronCSVDanXLSX(t *testing.T) {
	setupExporter(t, 3, false)
	h := newExportHarness(t)
	fin := h.login("finance@afms.test")

	r := h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv", "filters": map[string]any{"category_id": DevCategoryOperational}})
	want(t, r, 201, "")
	d := atData(r)
	if d["row_count"].(float64) != 3 || d["content_type"] != "text/csv; charset=utf-8" || !strings.HasPrefix(d["filename"].(string), "expenses-") ||
		!strings.HasSuffix(d["filename"].(string), ".csv") || d["expires_at"] == nil {
		t.Fatalf("hasil: %v", d)
	}
	rec := download(t, d["url"].(string))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unduh: %d %v", rec.Code, rec.Header())
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "\xEF\xBB\xBFNomor,Tanggal,Nominal,Keterangan\n") || !strings.Contains(body, `"Beli pakan, ""premium"""`) ||
		!strings.Contains(body, "'=HYPERLINK") || strings.Count(body, "\n") != 4 {
		t.Fatalf("isi csv: %q", body)
	}
	if int64(rec.Body.Len()) != int64(d["size"].(float64)) {
		t.Fatalf("size %v != %d", d["size"], rec.Body.Len())
	}
	// Tanda tangan dirusak / kedaluwarsa → 403.
	if rec := download(t, d["url"].(string)+"0"); rec.Code != 403 {
		t.Fatalf("sig rusak mau 403, dapat %d", rec.Code)
	}
	u, _ := url.Parse(d["url"].(string))
	q := u.Query()
	q.Set("exp", "1")
	if rec := download(t, u.Path+"?"+q.Encode()); rec.Code != 403 {
		t.Fatalf("exp lewat mau 403, dapat %d", rec.Code)
	}
	// Audit export.
	var n int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'export.export' AND changes->>'resource' = 'expenses' AND (changes->>'row_count')::int = 3`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit ekspor: %d %v", n, err)
	}

	// xlsx: zip sah dengan lembar berisi angka & string.
	r = h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "xlsx"})
	want(t, r, 201, "")
	rec = download(t, atData(r)["url"].(string))
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatalf("xlsx bukan zip: %v", err)
	}
	var sheet string
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			sheet = string(b)
		}
	}
	if !strings.Contains(sheet, `<v>250000</v>`) || !strings.Contains(sheet, `Nomor`) || !strings.Contains(sheet, `&quot;`) || atData(r)["content_type"] != admintools.ContentTypeXLSX {
		t.Fatalf("lembar xlsx: %s", sheet)
	}

	// Replay idempoten: respons sama.
	key := map[string]string{"Idempotency-Key": "exp-1"}
	body2 := map[string]any{"resource": "expenses", "format": "csv"}
	a := h.do("POST", "/v1/exports", fin, body2, key)
	b := h.do("POST", "/v1/exports", fin, body2, key)
	if a.Status != 201 || b.Header.Get("Idempotent-Replayed") != "true" || atData(a)["filename"] != atData(b)["filename"] {
		t.Fatalf("replay: %d %v", b.Status, b.Header)
	}
}

func TestEksporValidasiDanIzin(t *testing.T) {
	setupExporter(t, 3, false)
	h := newExportHarness(t)
	fin := h.login("finance@afms.test")
	abk := h.login("abk@afms.test")
	_, runOnly := h.makeUser("hanya_ekspor", "export.run")

	r := h.post("/v1/exports", fin, map[string]any{"resource": "ngawur", "format": "docx"})
	want(t, r, 422, "validation_failed")
	if m := atFieldMsgs(r); m["resource"] != "Jenis ekspor tidak dikenal." || m["format"] != "Format tidak didukung untuk data ini." {
		t.Fatalf("validasi: %v", m)
	}
	r = h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "pdf"})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["format"] != "Format tidak didukung untuk data ini." {
		t.Fatalf("pdf: %v", r.Body)
	}
	r = h.post("/v1/exports", fin, map[string]any{"resource": "master_data", "format": "csv"})
	if atFieldMsgs(r)["dataset"] != "Dataset wajib dipilih." {
		t.Fatalf("dataset: %v", r.Body)
	}
	r = h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv", "selection_ids": []string{id.New()}})
	if _, ok := atFieldMsgs(r)["selection_ids"]; !ok {
		t.Fatalf("selection_ids hanya livestock: %v", r.Body)
	}
	r = h.post("/v1/exports", fin, map[string]any{"resource": "livestock", "format": "csv", "selection_ids": []string{}})
	if atFieldMsgs(r)["selection_ids"] != "Pilih ternak terlebih dahulu." {
		t.Fatalf("selection kosong: %v", r.Body)
	}
	r = h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv", "filters": map[string]any{"warna": "biru", "q": "x"}})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["filters.warna"] != `Saringan "warna" tidak dikenal.` || len(atFieldMsgs(r)) != 1 {
		t.Fatalf("saringan: %v", r.Body)
	}
	// Exporter invoices kini terpasang (adapters_exporters): format csv sah → 201.
	want(t, h.post("/v1/exports", fin, map[string]any{"resource": "invoices", "format": "csv"}), 201, "")
	// Izin: tanpa export.run → 403; export.run tanpa izin lihat sumber → 403; ABK → 403.
	want(t, h.post("/v1/exports", abk, map[string]any{"resource": "expenses", "format": "csv"}), 403, "forbidden")
	want(t, h.post("/v1/exports", runOnly, map[string]any{"resource": "expenses", "format": "csv"}), 403, "forbidden")
	want(t, h.do("POST", "/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv"}, nil), 400, "bad_request") // tanpa Idempotency-Key
	// Pembuat PDF profitabilitas belum ada; exporter profitability juga belum terpasang → 501.
	want(t, h.post("/v1/exports", fin, map[string]any{"resource": "profitability", "format": "pdf"}), 501, "not_implemented")
}

func TestEksporBesarJobWorkerDanDownload(t *testing.T) {
	setupExporter(t, admintools.SyncRowLimit+1, false)
	h := newExportHarness(t)
	fin := h.login("finance@afms.test")
	sa := h.login("superadmin@afms.test")
	w := AdminToolsWorker

	r := h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv"})
	want(t, r, 202, "")
	if r.Header.Get("Retry-After") != "2" {
		t.Fatalf("Retry-After: %q", r.Header.Get("Retry-After"))
	}
	job := atData(r)
	jobID := job["id"].(string)
	if job["kind"] != "export" || job["status"] != "queued" || job["result"] != nil || job["error"] != nil || job["finished_at"] != nil {
		t.Fatalf("job: %v", job)
	}
	// Milik pembuatnya: pengguna lain (bahkan pemegang *) → 404.
	want(t, h.do("GET", "/v1/jobs/"+jobID, sa, nil, nil), 404, "not_found")
	want(t, h.do("GET", "/v1/jobs/"+id.New(), fin, nil, nil), 404, "not_found")
	r = h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil)
	if atData(r)["status"] != "queued" || r.Header.Get("Retry-After") != "2" {
		t.Fatalf("polling: %v %v", atData(r), r.Header)
	}

	found, err := w.RunOnce(context.Background())
	if err != nil || !found {
		t.Fatalf("worker: %v %v", found, err)
	}
	if found, _ := w.RunOnce(context.Background()); found {
		t.Fatal("antrean harus kosong")
	}
	r = h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil)
	want(t, r, 200, "")
	d := atData(r)
	res := d["result"].(map[string]any)
	if d["status"] != "succeeded" || d["progress_percent"].(float64) != 100 || d["finished_at"] == nil || res["row_count"].(float64) != admintools.SyncRowLimit+1 ||
		d["error"] != nil || r.Header.Get("Retry-After") != "" {
		t.Fatalf("job selesai: %v", d)
	}
	rec := download(t, res["url"].(string))
	if rec.Code != 200 || strings.Count(rec.Body.String(), "\n") != admintools.SyncRowLimit+2 {
		t.Fatalf("unduh job: %d baris=%d", rec.Code, strings.Count(rec.Body.String(), "\n"))
	}
	// Penandatanganan ulang tiap GET.
	if res2 := atData(h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil))["result"].(map[string]any); res2["url"] == "" {
		t.Fatal("url kosong")
	}

	// Masa simpan habis → expired, result null, berkas dihapus oleh penyapu.
	pool := h.app.DB.Pool()
	if _, err := pool.Exec(context.Background(), `UPDATE background_jobs SET expires_at = now() - interval '1 minute' WHERE id = $1`, jobID); err != nil {
		t.Fatal(err)
	}
	if d := atData(h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil)); d["status"] != "expired" || d["result"] != nil {
		t.Fatalf("expired: %v", d)
	}
	w.Sweep(context.Background())
	var files int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM job_files`).Scan(&files); err != nil || files != 0 {
		t.Fatalf("berkas harus terhapus: %d %v", files, err)
	}
	if rec := download(t, res["url"].(string)); rec.Code != 403 && rec.Code != 404 {
		t.Fatalf("unduh setelah expired: %d", rec.Code)
	}
}

func TestEksporJobGagalDanMacet(t *testing.T) {
	setupExporter(t, admintools.SyncRowLimit+10, true)
	h := newExportHarness(t)
	fin := h.login("finance@afms.test")
	w := AdminToolsWorker

	r := h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "xlsx"})
	want(t, r, 202, "")
	jobID := atData(r)["id"].(string)
	if found, err := w.RunOnce(context.Background()); err != nil || !found {
		t.Fatalf("worker: %v %v", found, err)
	}
	d := atData(h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil))
	e, _ := d["error"].(map[string]any)
	if d["status"] != "failed" || e == nil || e["code"] != "internal" || strings.Contains(e["message"].(string), "rahasia") || d["result"] != nil || d["finished_at"] == nil {
		t.Fatalf("job gagal: %v", d)
	}

	// Pekerjaan running > 15 menit → failed (internal), juga dipersistenkan penyapu.
	setupExporter(t, admintools.SyncRowLimit+10, false)
	r = h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv"})
	stuck := atData(r)["id"].(string)
	pool := h.app.DB.Pool()
	if _, err := pool.Exec(context.Background(), `UPDATE background_jobs SET status = 'running', started_at = now() - interval '16 minutes' WHERE id = $1`, stuck); err != nil {
		t.Fatal(err)
	}
	if d := atData(h.do("GET", "/v1/jobs/"+stuck, fin, nil, nil)); d["status"] != "failed" || d["error"].(map[string]any)["code"] != "internal" {
		t.Fatalf("macet: %v", d)
	}
	w.Sweep(context.Background())
	var st string
	if err := pool.QueryRow(context.Background(), `SELECT status FROM background_jobs WHERE id = $1`, stuck).Scan(&st); err != nil || st != "failed" {
		t.Fatalf("sapuan: %s %v", st, err)
	}
	// Baris outbox pekerjaan macet dilewati worker tanpa menjalankan ulang.
	if found, err := w.RunOnce(context.Background()); err != nil || !found {
		t.Fatalf("worker lewati: %v %v", found, err)
	}
	if found, _ := w.RunOnce(context.Background()); found {
		t.Fatal("antrean harus kosong")
	}
}

func TestEksporTerlaluBesar(t *testing.T) {
	setupExporter(t, admintools.MaxExportRows+1, false)
	h := newExportHarness(t)
	r := h.post("/v1/exports", h.login("finance@afms.test"), map[string]any{"resource": "expenses", "format": "csv"})
	want(t, r, 422, "out_of_range")
	if errMsg(r) != "Data terlalu banyak (maks. 200.000 baris). Persempit saringan." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
}

func TestPekerjaLatarBerjalanDanBisaDimatikan(t *testing.T) {
	setupExporter(t, admintools.SyncRowLimit+1, false)
	h := newExportHarness(t)
	fin := h.login("finance@afms.test")
	AdminToolsWorker.SetIntervals(50*time.Millisecond, time.Hour)
	stop := StartAdminToolsWorker(context.Background())
	t.Cleanup(stop)
	r := h.post("/v1/exports", fin, map[string]any{"resource": "expenses", "format": "csv"})
	want(t, r, 202, "")
	jobID := atData(r)["id"].(string)
	deadline := time.Now().Add(10 * time.Second)
	for {
		if st := atData(h.do("GET", "/v1/jobs/"+jobID, fin, nil, nil))["status"]; st == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pekerja latar tidak menyelesaikan pekerjaan")
		}
		time.Sleep(50 * time.Millisecond)
	}
	done := make(chan struct{})
	go func() { stop(); stop(); close(done) }() // aman dipanggil dua kali
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("pekerja tidak berhenti")
	}
}

type fakeReports struct{ prepared, rendered atomic.Int64 }

func (f *fakeReports) Prepare(_ context.Context, _ *auth.Principal, reportID string, req admintools.ReportExportRequest) error {
	f.prepared.Add(1)
	if req.Format == "pdf" {
		return apperr.Unprocessable(apperr.CodeOutOfRange, "Laporan terlalu besar untuk PDF.")
	}
	return nil
}
func (f *fakeReports) Render(_ context.Context, p *auth.Principal, reportID string, req admintools.ReportExportRequest) (*admintools.RenderedFile, error) {
	f.rendered.Add(1)
	if !p.Can("finance.view") {
		return nil, fmt.Errorf("izin pemilik tidak dipulihkan")
	}
	return &admintools.RenderedFile{Filename: "laporan-" + reportID + ".csv", ContentType: "text/csv", Data: []byte("a,b\n1,2\n"), RowCount: 1}, nil
}

func TestEksporLaporanAsinkron(t *testing.T) {
	// Port Laporan kini nyata (modul laporan): slug tak dikenal → 404, bukan lagi 501.
	h := newHarness(t)
	fin := h.login("finance@afms.test")
	want(t, h.post("/v1/reports/R-01/export-jobs", fin, map[string]any{"format": "xlsx"}), 404, "not_found")

	fake := &fakeReports{}
	old := AdminToolsReports
	AdminToolsReports = fake
	t.Cleanup(func() { AdminToolsReports = old })
	h = newHarness(t)
	fin = h.login("finance@afms.test")
	want(t, h.post("/v1/reports/R-01/export-jobs", fin, map[string]any{"format": "pdf"}), 422, "out_of_range")
	r := h.post("/v1/reports/R-01/export-jobs", fin, map[string]any{"format": "xlsx", "period": "this_month", "filters": map[string]any{"a": 1}})
	want(t, r, 202, "")
	if atData(r)["kind"] != "report_export" || atData(r)["status"] != "queued" {
		t.Fatalf("job: %v", atData(r))
	}
	if _, err := AdminToolsWorker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	d := atData(h.do("GET", "/v1/jobs/"+atData(r)["id"].(string), fin, nil, nil))
	if d["status"] != "succeeded" || d["result"].(map[string]any)["filename"] != "laporan-R-01.csv" || fake.rendered.Load() != 1 {
		t.Fatalf("hasil: %v", d)
	}
	// Peran tanpa report.view → 403 (router).
	want(t, h.post("/v1/reports/R-01/export-jobs", h.login("abk@afms.test"), map[string]any{"format": "xlsx"}), 403, "forbidden")
}

// Seed: periode Mei 2026 tertutup + 1 adjustment menunggu; idempoten (dijalankan ulang tanpa galat).
func TestAdminToolsSeed(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if err := h.app.DB.InTx(ctx, func(ctx context.Context) error { return seedAdminTools(ctx, h.app.DB) }); err != nil {
		t.Fatal(err)
	}
	r := h.do("GET", "/v1/accounting-periods", h.login("finance@afms.test"), nil, nil)
	it := r.Body["data"].([]any)
	if len(it) != 1 || it[0].(map[string]any)["period"] != "2026-05" || it[0].(map[string]any)["status"] != "closed" {
		t.Fatalf("seed periode: %v", r.Body)
	}
	r = h.do("GET", "/v1/adjustments", h.login("superadmin@afms.test"), nil, nil)
	if r.Status != 200 || len(r.Body["data"].([]any)) != 0 {
		t.Fatalf("seed tidak boleh membuat adjustment: %v", r.Body)
	}
	_ = db.IsNoRows
	_ = http.StatusOK
}

// grantFinanceExport memberi peran finance dev izin export.run (matriks dev belum memuatnya; WA-3 asumsi).
func (h *harness) grantFinanceExport() {
	h.t.Helper()
	if _, err := h.app.DB.Pool().Exec(context.Background(),
		`INSERT INTO role_permissions (role_id, permission) SELECT id, 'export.run' FROM roles WHERE code = 'finance' ON CONFLICT DO NOTHING`); err != nil {
		h.t.Fatal(err)
	}
}

func newExportHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.grantFinanceExport()
	return h
}
