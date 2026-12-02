package umum

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
	"afms-api/internal/testdb"
)

type fixture struct {
	t       *testing.T
	d       *db.DB
	svc     *Service
	storage *LocalStorage
	farm    string
	farm2   string
	user    string
	user2   string
	now     time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	d := testdb.New(t)
	ctx := context.Background()
	f := &fixture{t: t, d: d, farm: id.New(), farm2: id.New(), user: id.New(), user2: id.New(), now: time.Now()}
	for _, farm := range []string{f.farm, f.farm2} {
		if _, err := d.Pool().Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm', 'F')`, farm); err != nil {
			t.Fatal(err)
		}
	}
	for i, u := range []string{f.user, f.user2} {
		if _, err := d.Pool().Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, 'U', 'U', $2, 'x')`,
			u, fmt.Sprintf("u%d@x.test", i)); err != nil {
			t.Fatal(err)
		}
	}
	var err error
	if f.storage, err = NewLocalStorage(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	f.svc, err = NewService(Deps{DB: d, Storage: f.storage, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) p(user, farm string, perms ...string) *auth.Principal {
	return &auth.Principal{UserID: user, FarmID: farm, Permissions: rbac.NewSet(perms...), SessionID: id.New()}
}

func (f *fixture) notify(in NotificationInput) string {
	f.t.Helper()
	if in.FarmID == "" {
		in.FarmID = f.farm
	}
	nid, _, err := Notify(context.Background(), f.d.Pool(), in)
	if err != nil {
		f.t.Fatal(err)
	}
	return nid
}

func TestNotifikasiPenyaringanDanMarkRead(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	at := func(d time.Duration) *time.Time { x := f.now.Add(d); return &x }

	inv, _ := StandardNotification(f.farm, "invoice_overdue", NotificationVars{EntityID: id.New(), Number: "INV-1", Customer: "PT A", Outstanding: 5600000, DaysLate: 19})
	inv.CreatedAt = at(-1 * time.Hour)
	death, _ := StandardNotification(f.farm, "livestock_death", NotificationVars{EntityID: id.New(), Eartag: "DMB-0075", Cause: "kembung", LossEstimate: 3850000})
	death.CreatedAt = at(-2 * time.Hour)
	hv, _ := StandardNotification(f.farm, "handover_variance", NotificationVars{EntityID: id.New(), Pen: "Kandang 2", Variance: 1})
	hv.CreatedAt = at(-3 * time.Hour)
	wa, _ := StandardNotification(f.farm, "weight_anomaly", NotificationVars{EntityID: id.New(), Eartag: "DMB-0142", FromWeightG: 38500, ToWeightG: 30000})
	wa.CreatedAt = at(-4 * time.Hour)
	f.notify(inv)
	f.notify(death)
	f.notify(hv)
	f.notify(wa)
	// kedaluwarsa (> 90 hari), farm lain, dan penerima khusus user2
	old, _ := StandardNotification(f.farm, "weight_anomaly", NotificationVars{EntityID: id.New(), Eartag: "OLD", FromWeightG: 1000, ToWeightG: 2000})
	old.CreatedAt = at(-100 * 24 * time.Hour)
	f.notify(old)
	other, _ := StandardNotification(f.farm2, "weight_anomaly", NotificationVars{EntityID: id.New(), Eartag: "FARM2", FromWeightG: 1000, ToWeightG: 2000})
	f.notify(other)
	personal := NotificationInput{FarmID: f.farm, Type: "task_assigned", Severity: SeverityInfo, Title: "Tugas baru", Message: "Timbang Blok A1",
		RequiredPermission: "task.view", UserID: f.user2, CreatedAt: at(-30 * time.Minute)}
	f.notify(personal)

	finance := f.p(f.user, f.farm, "invoice.*", "finance.*", "variance.view", "livestock.view")
	manager := f.p(f.user, f.farm, "weighing.*", "mortality.*", "handover.*", "livestock.*", "variance.*")
	abkLike := f.p(f.user, f.farm, "weighing.*", "mortality.view", "livestock.view") // tanpa finance.view, handover, variance
	admin := f.p(f.user, f.farm, "*")
	taskUser2 := f.p(f.user2, f.farm, "task.view")
	taskUser1 := f.p(f.user, f.farm, "task.view")

	list := func(p *auth.Principal, filter string, limit int, cur *NotificationCursor) *NotificationList {
		t.Helper()
		l, err := f.svc.ListNotifications(ctx, p, filter, limit, cur)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	types := func(l *NotificationList) string {
		var out []string
		for _, n := range l.Items {
			out = append(out, n.Type)
		}
		return strings.Join(out, ",")
	}

	// super admin: semua jenis baku, rupiah terlihat; urut terbaru dulu; kedaluwarsa & farm lain tidak ada
	a := list(admin, "all", 20, nil)
	if got := types(a); got != "invoice_overdue,livestock_death,handover_variance,weight_anomaly" {
		t.Fatalf("admin melihat: %s", got)
	}
	// notifikasi khusus user2 tidak terlihat oleh user (admin = f.user)
	if strings.Contains(types(a), "task_assigned") {
		t.Fatal("notifikasi penerima khusus bocor ke pengguna lain")
	}
	if a.Total != 4 || a.UnreadCount != 4 || a.Items[0].Type != "invoice_overdue" ||
		a.Items[0].Message != "PT A · sisa Rp 5.600.000 · terlambat 19 hari." {
		t.Fatalf("admin: %+v", a)
	}
	if a.Items[0].Target == nil || a.Items[0].Target.Screen != "AFMS-510" {
		t.Fatalf("target invoice: %+v", a.Items[0].Target)
	}

	// finance: invoice (dengan rupiah), variance (tujuan dihilangkan: tanpa handover.view); tanpa weight/death
	fin := list(finance, "all", 20, nil)
	if types(fin) != "invoice_overdue,handover_variance" || !strings.Contains(fin.Items[0].Message, "Rp 5.600.000") {
		t.Fatalf("finance: %s %+v", types(fin), fin.Items)
	}
	if fin.Items[1].Target != nil {
		t.Fatalf("tujuan serah terima harus dihilangkan tanpa handover.view: %+v", fin.Items[1].Target)
	}

	// manager (tanpa finance.view): kematian TANPA rupiah, variance dengan tujuan
	mg := list(manager, "all", 20, nil)
	if types(mg) != "livestock_death,handover_variance,weight_anomaly" {
		t.Fatalf("manager: %s", types(mg))
	}
	if mg.Items[0].Message != "Penyebab: kembung." || strings.Contains(fmt.Sprint(mg.Items), "Rp ") {
		t.Fatalf("rupiah bocor ke peran tanpa finance.view: %+v", mg.Items[0])
	}
	if mg.Items[1].Target == nil || mg.Items[1].Target.ID == "" {
		t.Fatal("manager seharusnya punya tujuan serah terima")
	}

	// tanpa izin sama sekali untuk jenis apa pun → kosong, bukan galat
	if e := list(f.p(f.user, f.farm, "task.manage"), "all", 20, nil); len(e.Items) != 0 || e.Total != 0 || e.UnreadCount != 0 {
		t.Fatalf("tanpa izin: %+v", e)
	}
	// farm lain: hanya notifikasi farm itu
	if o := list(f.p(f.user, f.farm2, "weighing.view"), "all", 20, nil); len(o.Items) != 1 || o.Items[0].Title != "Bobot tidak wajar: FARM2" {
		t.Fatalf("lingkup farm: %+v", o.Items)
	}
	// penerima khusus
	if l := list(taskUser2, "all", 20, nil); types(l) != "task_assigned" {
		t.Fatalf("penerima khusus: %s", types(l))
	}
	if l := list(taskUser1, "all", 20, nil); len(l.Items) != 0 {
		t.Fatalf("bukan penerima: %s", types(l))
	}

	// paging: limit 2 → kursor → sisa
	p1 := list(manager, "all", 2, nil)
	if len(p1.Items) != 2 || p1.Next == nil || p1.Total != 3 {
		t.Fatalf("halaman 1: %+v", p1)
	}
	p2 := list(manager, "all", 2, p1.Next)
	if len(p2.Items) != 1 || p2.Next != nil || p2.Items[0].Type != "weight_anomaly" {
		t.Fatalf("halaman 2: %+v", p2)
	}
	exact := list(manager, "all", 3, nil)
	if len(exact.Items) != 3 || exact.Next != nil {
		t.Fatal("limit == jumlah butir tidak boleh menghasilkan halaman kosong berikutnya")
	}

	// tandai dibaca
	if err := f.svc.MarkRead(ctx, manager, mg.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.MarkRead(ctx, manager, mg.Items[0].ID); err != nil {
		t.Fatalf("tandai ulang harus idempoten: %v", err)
	}
	if n, _ := f.svc.UnreadCount(ctx, manager); n != 2 {
		t.Fatalf("belum dibaca mau 2, dapat %d", n)
	}
	un := list(manager, "unread", 20, nil)
	if un.Total != 2 || un.UnreadCount != 2 || types(un) != "handover_variance,weight_anomaly" {
		t.Fatalf("filter unread: %+v", un)
	}
	all := list(manager, "all", 20, nil)
	if all.Total != 3 || all.UnreadCount != 2 || !all.Items[0].IsRead {
		t.Fatalf("summary.unread_count tidak ikut filter: %+v", all)
	}
	// status baca per pengguna: user2 dengan izin yang sama tetap melihatnya belum dibaca
	mgUser2 := f.p(f.user2, f.farm, "weighing.*", "mortality.*", "handover.*", "livestock.*", "variance.*")
	if n, _ := f.svc.UnreadCount(ctx, mgUser2); n != 3 {
		t.Fatalf("status baca harus per pengguna, dapat %d", n)
	}

	// 404: id tak dikenal / bukan uuid / jenis tak boleh dilihat / farm lain
	for name, c := range map[string]struct {
		p  *auth.Principal
		id string
	}{
		"acak":       {manager, id.New()},
		"bukan uuid": {manager, "xyz"},
		"invoice":    {abkLike, a.Items[0].ID},
		"farm lain":  {f.p(f.user, f.farm2, "*"), a.Items[0].ID},
		"kedaluwarsa": {admin, func() string {
			var oid string
			_ = f.d.Pool().QueryRow(ctx, `SELECT id FROM notifications WHERE title LIKE '%OLD'`).Scan(&oid)
			return oid
		}()},
	} {
		if err := f.svc.MarkRead(ctx, c.p, c.id); apperr.From(err).Status != 404 {
			t.Errorf("%s: mau 404, dapat %v", name, err)
		}
	}

	// tandai semua
	marked, unread, err := f.svc.MarkAllRead(ctx, manager)
	if err != nil || marked != 2 || unread != 0 {
		t.Fatalf("read-all: %d %d %v", marked, unread, err)
	}
	if marked, unread, _ = f.svc.MarkAllRead(ctx, manager); marked != 0 || unread != 0 {
		t.Fatalf("read-all ulang: %d %d", marked, unread)
	}
	if n, _ := f.svc.UnreadCount(ctx, admin); n != 1 { // pengguna sama (f.user): hanya invoice yang belum dibaca
		t.Fatalf("sisa belum dibaca admin mau 1 (invoice), dapat %d", n)
	}
}

func TestNotifyDedupParalel(t *testing.T) {
	f := newFixture(t)
	in := NotificationInput{FarmID: f.farm, Type: "weight_anomaly", Title: "t", Message: "m", DedupKey: "weight_anomaly:abc:2026-11-26"}
	var created atomic.Int32
	ids := make([]string, 12)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			nid, ok, err := Notify(context.Background(), f.d.Pool(), in)
			if err != nil {
				t.Error(err)
				return
			}
			ids[i] = nid
			if ok {
				created.Add(1)
			}
		}()
	}
	wg.Wait()
	if created.Load() != 1 {
		t.Fatalf("tepat satu pemanggil boleh membuat baris, dapat %d", created.Load())
	}
	for _, nid := range ids {
		if nid != ids[0] || nid == "" {
			t.Fatalf("semua pemanggil harus menerima id yang sama: %v", ids)
		}
	}
	var n int
	_ = f.d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM notifications WHERE farm_id = $1`, f.farm).Scan(&n)
	if n != 1 {
		t.Fatalf("baris ganda: %d", n)
	}
	// kunci sama di farm lain = baris terpisah
	in.FarmID = f.farm2
	if _, ok, err := Notify(context.Background(), f.d.Pool(), in); err != nil || !ok {
		t.Fatalf("dedup harus per farm: %v %v", ok, err)
	}
}

func TestNotifyJSON(t *testing.T) {
	f := newFixture(t)
	payload := fmt.Sprintf(`{"farm_id":%q,"type":"livestock_death","title":"Kematian ternak: X","message":"Penyebab: a. Estimasi kerugian Rp 1.000.","message_plain":"Penyebab: a.","target":{"screen":"AFMS-119","id":"abc","params":{"k":"v"}}}`, f.farm)
	nid, ok, err := NotifyJSON(context.Background(), f.d.Pool(), []byte(payload))
	if err != nil || !ok || nid == "" {
		t.Fatalf("%v %v", ok, err)
	}
	l, _ := f.svc.ListNotifications(context.Background(), f.p(f.user, f.farm, "mortality.view"), "all", 20, nil)
	if len(l.Items) != 1 || l.Items[0].Severity != SeverityImportant || l.Items[0].Target.Params["k"] != "v" || l.Items[0].Message != "Penyebab: a." {
		t.Fatalf("%+v", l.Items)
	}
	if _, _, err := NotifyJSON(context.Background(), f.d.Pool(), []byte(`{bukan json`)); err == nil {
		t.Fatal("payload rusak harus galat")
	}
}

// --- unggahan -----------------------------------------------------------------------------------

func (f *fixture) upload(user string, purpose string, data []byte, perms ...string) (*Upload, error) {
	return f.svc.CreateUpload(context.Background(), f.p(user, f.farm, perms...), UploadInput{Purpose: purpose, File: data, FileParts: 1})
}

func TestCreateUploadDanMetadata(t *testing.T) {
	f := newFixture(t)
	exif := []byte{0xFF, 0xE1, 0, 0}
	payload := "Exif\x00\x00GPS-rahasia"
	exif[2], exif[3] = byte((len(payload)+2)>>8), byte(len(payload)+2)
	dirty := append([]byte{0xFF, 0xD8}, exif...)
	dirty = append(dirty, payload...)
	dirty = append(dirty, testJPEG(t)[2:]...)

	up, err := f.upload(f.user, "task_proof", dirty, "task.manage")
	if err != nil {
		t.Fatal(err)
	}
	if up.ContentType != "image/jpeg" || up.Size >= int64(len(dirty)) {
		t.Fatalf("metadata harus terbuang dari ukuran tersimpan: %+v (asli %d)", up, len(dirty))
	}
	if strings.Contains(up.StorageKey, "..") || !strings.HasPrefix(up.StorageKey, f.farm+"/") {
		t.Fatalf("kunci simpan: %s", up.StorageKey)
	}
	_, rc, err := f.svc.OpenUpload(context.Background(), f.farm, up.ID)
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := io.ReadAll(rc)
	rc.Close()
	if bytes.Contains(stored, []byte("GPS-rahasia")) || int64(len(stored)) != up.Size {
		t.Fatalf("berkas tersimpan masih memuat metadata (%d byte)", len(stored))
	}
	// farm lain tidak dapat membuka
	if _, _, err := f.svc.OpenUpload(context.Background(), f.farm2, up.ID); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("farm lain mau ErrUploadNotFound, dapat %v", err)
	}
}

func TestCreateUploadGalat(t *testing.T) {
	f := newFixture(t)
	pdf := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("a"), 100)...)
	field := func(err error, name string) (string, string) {
		for _, fl := range apperr.From(err).Fields {
			if fl.Field == name {
				return fl.Code, fl.Message
			}
		}
		return "", ""
	}
	// 403 tanpa izin purpose (diperiksa sebelum validasi)
	if _, err := f.upload(f.user, "payment_proof", []byte("x"), "task.manage"); apperr.From(err).Status != 403 {
		t.Fatalf("mau 403, dapat %v", err)
	}
	// tipe tidak didukung
	_, err := f.upload(f.user, "task_proof", []byte("halo"), "task.manage")
	{
		c, m := field(err, "file")
		if c != "not_allowed" || m != "Jenis berkas tidak didukung. Gunakan JPG, PNG, WebP, atau PDF." {
			t.Fatalf("tipe: %v", err)
		}
	}
	// PDF untuk tujuan khusus gambar
	_, err = f.upload(f.user, "task_proof", pdf, "task.manage")
	{
		if c, _ := field(err, "file"); c != "not_allowed" {
			t.Fatalf("pdf utk task_proof: %v", err)
		}
	}
	// PDF diterima untuk payment_proof
	if up, err := f.upload(f.user, "payment_proof", pdf, "payment.manage"); err != nil || up.ContentType != "application/pdf" || up.Size != int64(len(pdf)) {
		t.Fatalf("pdf payment_proof: %+v %v", up, err)
	}
	// gambar terlalu besar (5 MB + 1) dan PDF terlalu besar
	bigImg := append(testJPEG(t), bytes.Repeat([]byte{0}, MaxImageBytes)...)
	_, err = f.upload(f.user, "task_proof", bigImg, "task.manage")
	{
		c, m := field(err, "file")
		if c != "too_large" || m != "Ukuran berkas terlalu besar. Maksimal 5 MB untuk gambar dan 10 MB untuk PDF." {
			t.Fatalf("gambar besar: %v", err)
		}
	}
	bigPDF := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte{0}, MaxPDFBytes)...)
	_, err = f.upload(f.user, "payment_proof", bigPDF, "payment.manage")
	{
		if c, _ := field(err, "file"); c != "too_large" {
			t.Fatalf("pdf besar: %v", err)
		}
	}
	// 5 MB tepat masih diterima
	exact := append(testJPEG(t), bytes.Repeat([]byte{0}, MaxImageBytes-len(testJPEG(t)))...)
	if len(exact) != MaxImageBytes {
		t.Fatal("setup")
	}
	if _, err := f.upload(f.user, "task_proof", exact, "task.manage"); err != nil {
		t.Fatalf("tepat 5 MB harus diterima: %v", err)
	}
	// terpotong (melebihi batas baca)
	_, err = f.svc.CreateUpload(context.Background(), f.p(f.user, f.farm, "task.manage"), UploadInput{Purpose: "task_proof", File: testJPEG(t), FileParts: 1, Truncated: true})
	{
		if c, _ := field(err, "file"); c != "too_large" {
			t.Fatalf("truncated: %v", err)
		}
	}
	// kosong / tanpa bagian file + purpose salah → semua galat sekaligus
	_, err = f.svc.CreateUpload(context.Background(), f.p(f.user, f.farm, "task.manage"), UploadInput{Purpose: "nope"})
	fc, fm := field(err, "file")
	pc, pm := field(err, "purpose")
	if fc != "required" || fm != "Berkas wajib dipilih." || pc != "invalid" || pm != "Tujuan unggahan tidak valid." {
		t.Fatalf("galat gabungan: %v", apperr.From(err).Fields)
	}
	if _, err := f.svc.CreateUpload(context.Background(), f.p(f.user, f.farm, "task.manage"), UploadInput{Purpose: "task_proof", File: []byte{}, FileParts: 1}); apperr.From(err).Status != 422 {
		t.Fatalf("berkas kosong mau 422: %v", err)
	}
	// dua bagian file
	if _, err := f.svc.CreateUpload(context.Background(), f.p(f.user, f.farm, "task.manage"), UploadInput{Purpose: "task_proof", File: testJPEG(t), FileParts: 2}); apperr.From(err).Status != 422 {
		t.Fatalf("dua berkas mau 422: %v", err)
	}
	// gambar rusak (header JPEG tapi struktur tidak valid)
	if _, err := f.upload(f.user, "task_proof", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00}, "task.manage"); apperr.From(err).Status != 422 {
		t.Fatalf("gambar rusak mau 422: %v", err)
	}
	var n int
	_ = f.d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM uploads`).Scan(&n)
	if n != 2 { // hanya PDF payment_proof dan gambar 5 MB tepat
		t.Fatalf("unggahan gagal tidak boleh tercatat: %d baris", n)
	}
}

func TestClaimUpload(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	q := f.d.Pool()
	mk := func(user, purpose string, perms ...string) *Upload {
		up, err := f.upload(user, purpose, testJPEG(t), perms...)
		if err != nil {
			t.Fatal(err)
		}
		return up
	}
	up := mk(f.user, "task_proof", "task.manage")

	// bukan pengunggah / tujuan lain / farm lain / bukan uuid → tidak ditemukan
	for name, c := range map[string]struct{ farm, user, id, purpose string }{
		"pengguna lain": {f.farm, f.user2, up.ID, "task_proof"},
		"tujuan lain":   {f.farm, f.user, up.ID, "delivery_proof"},
		"farm lain":     {f.farm2, f.user, up.ID, "task_proof"},
		"bukan uuid":    {f.farm, f.user, "x", "task_proof"},
		"acak":          {f.farm, f.user, id.New(), "task_proof"},
	} {
		if _, err := ClaimUpload(ctx, q, c.farm, c.user, c.id, c.purpose); !errors.Is(err, ErrUploadNotFound) {
			t.Errorf("%s: mau ErrUploadNotFound, dapat %v", name, err)
		}
	}
	got, err := ClaimUpload(ctx, q, f.farm, f.user, up.ID, "task_proof")
	if err != nil || got.ID != up.ID || got.ContentType != "image/jpeg" {
		t.Fatalf("claim: %+v %v", got, err)
	}
	if _, err := ClaimUpload(ctx, q, f.farm, f.user, up.ID, "task_proof"); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("sekali pakai: dapat %v", err)
	}
	// kedaluwarsa
	old := mk(f.user, "task_proof", "task.manage")
	if _, err := q.Exec(ctx, `UPDATE uploads SET created_at = now() - interval '25 hours' WHERE id = $1`, old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ClaimUpload(ctx, q, f.farm, f.user, old.ID, "task_proof"); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("kedaluwarsa: dapat %v", err)
	}
	// GetUpload
	if u, err := GetUpload(ctx, q, f.farm, up.ID); err != nil || u.ID != up.ID {
		t.Fatalf("GetUpload: %v", err)
	}
	if _, err := GetUpload(ctx, q, f.farm2, up.ID); !errors.Is(err, ErrUploadNotFound) {
		t.Fatalf("GetUpload farm lain: %v", err)
	}
}

func TestClaimUploadParalel(t *testing.T) {
	f := newFixture(t)
	up, err := f.upload(f.user, "task_proof", testJPEG(t), "task.manage")
	if err != nil {
		t.Fatal(err)
	}
	var won atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// tiap pemanggil dalam transaksinya sendiri (seperti permintaan terpisah)
			err := f.d.InTx(context.Background(), func(ctx context.Context) error {
				_, err := ClaimUpload(ctx, f.d.Q(ctx), f.farm, f.user, up.ID, "task_proof")
				return err
			})
			if err == nil {
				won.Add(1)
			} else if !errors.Is(err, ErrUploadNotFound) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatalf("tepat satu pemanggil boleh merujuk unggahan, dapat %d", won.Load())
	}
}

func TestPurgeUnattachedUploads(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	mk := func() *Upload {
		up, err := f.upload(f.user, "task_proof", testJPEG(t), "task.manage")
		if err != nil {
			t.Fatal(err)
		}
		return up
	}
	oldUnattached, oldAttached, fresh := mk(), mk(), mk()
	for _, u := range []*Upload{oldUnattached, oldAttached} {
		if _, err := f.d.Pool().Exec(ctx, `UPDATE uploads SET created_at = now() - interval '30 hours' WHERE id = $1`, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.d.Pool().Exec(ctx, `UPDATE uploads SET attached_at = now() WHERE id = $1`, oldAttached.ID); err != nil {
		t.Fatal(err)
	}
	f.now = time.Now() // jam layanan = sekarang
	n, err := f.svc.PurgeUnattachedUploads(ctx)
	if err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	if _, err := f.storage.Open(ctx, oldUnattached.StorageKey); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("berkas harus terhapus: %v", err)
	}
	for _, u := range []*Upload{oldAttached, fresh} {
		if rc, err := f.storage.Open(ctx, u.StorageKey); err != nil {
			t.Fatalf("berkas %s tidak boleh terhapus: %v", u.ID, err)
		} else {
			rc.Close()
		}
	}
	if n, _ := f.svc.PurgeUnattachedUploads(ctx); n != 0 {
		t.Fatalf("purge ulang harus 0, dapat %d", n)
	}
}
