package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/httpx"
	"afms-api/internal/testdb"
)

const dumpEnd = "\n--\n-- PostgreSQL database dump complete\n--\n"

// receiver meniru web app Apps Script: menerima POST, membalas lewat pengalihan 302.
type receiver struct {
	*httptest.Server
	files  map[string][]byte
	fail   func(name string) (status int, reply string)
	calls  int
	secret string
}

func newReceiver(t *testing.T) *receiver {
	r := &receiver{files: map[string][]byte{}}
	var last string
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == http.MethodGet {
			_, _ = io.WriteString(w, last)
			return
		}
		r.calls++
		var b struct{ Secret, Name, MD5, Data string }
		_ = json.NewDecoder(q.Body).Decode(&b)
		if r.fail != nil {
			if st, reply := r.fail(b.Name); st != 0 {
				w.WriteHeader(st)
				_, _ = io.WriteString(w, reply)
				return
			}
		}
		r.secret = b.Secret
		data, _ := base64.StdEncoding.DecodeString(b.Data)
		sum := md5.Sum(data)
		r.files[b.Name] = data
		last = `{"ok":true,"md5":"` + hex.EncodeToString(sum[:]) + `"}`
		http.Redirect(w, q, "/echo", http.StatusFound)
	}))
	t.Cleanup(r.Close)
	return r
}

func newTestWorker(t *testing.T, r *receiver) (*Worker, string) {
	t.Helper()
	set := Settings{Dir: t.TempDir(), UploadDir: t.TempDir()}
	if r != nil {
		set.DriveURL, set.DriveSecret = r.URL, "rahasia"
	}
	w := NewWorker(testdb.New(t), set)
	w.dump = func(_ context.Context, out io.Writer) error {
		_, err := io.WriteString(out, "CREATE TABLE x();"+dumpEnd)
		return err
	}
	w.retryDelay = time.Millisecond
	at(w, "2026-12-31 01:59")
	return w, set.UploadDir
}

func at(w *Worker, s string) {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, httpx.Jakarta)
	if err != nil {
		panic(err)
	}
	w.now = func() time.Time { return t }
}

func put(t *testing.T, dir, key string, data []byte) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(key))
	if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, data, 0o600)); err != nil {
		t.Fatal(err)
	}
}

func tick(t *testing.T, w *Worker) []Backup {
	t.Helper()
	if err := w.tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	o, err := NewService(w.db, w.set, nil).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return o.Items
}

func tarKeys(t *testing.T, data []byte) []string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, h.Name)
	}
}

func TestJadwalHarianFotoSekaliKirimDanPembersihan(t *testing.T) {
	r := newReceiver(t)
	w, up := newTestWorker(t, r)
	put(t, up, "farm/2026/12/a", []byte("foto a"))
	put(t, up, "farm/2026/12/b", []byte("foto bb"))
	put(t, up, "farm/2026/12/.put-1", []byte("belum selesai"))
	old := filepath.Join(w.set.Dir, dbDir, "afms-db-20261201-020000.sql.gz")
	put(t, w.set.Dir, dbDir+"/afms-db-20261201-020000.sql.gz", []byte("lama"))
	put(t, w.set.Dir, dbDir+"/catatan.txt", []byte("bukan backup"))

	if got := tick(t, w); len(got) != 0 {
		t.Fatalf("sebelum 02.00 tidak boleh jalan: %+v", got)
	}
	at(w, "2026-12-31 02:00")
	got := tick(t, w)
	if len(got) != 1 || got[0].Status != statusSucceeded || *got[0].DriveStatus != driveSent || *got[0].PhotoCount != 2 ||
		*got[0].NewPhotoCount != 2 || *got[0].PhotoSize != 13 || !got[0].LocalAvailable || got[0].Message != nil {
		t.Fatalf("hari 1: %+v", got)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("backup > 14 hari harus dihapus")
	}
	if _, err := os.Stat(filepath.Join(w.set.Dir, dbDir, "catatan.txt")); err != nil {
		t.Error("berkas lain tidak boleh disentuh")
	}
	gz, err := gzip.NewReader(bytes.NewReader(r.files["afms-db-20261231-020000.sql.gz"]))
	if err != nil {
		t.Fatal(err)
	}
	if sql, _ := io.ReadAll(gz); !strings.HasPrefix(string(sql), "CREATE TABLE x();") {
		t.Errorf("isi dump di Drive: %q", sql)
	}
	if k := tarKeys(t, r.files["afms-foto-20261231-020000-001.tar.gz"]); strings.Join(k, ",") != "farm/2026/12/a,farm/2026/12/b" {
		t.Errorf("isi arsip foto: %v", k)
	}
	if again := tick(t, w); len(again) != 1 {
		t.Fatalf("sekali sehari: %+v", again)
	}

	// Besoknya: hanya foto baru yang dikirim; foto yang dihapus di aplikasi tetap ada di backup.
	put(t, up, "farm/2027/01/c", []byte("foto c"))
	if err := os.Remove(filepath.Join(up, "farm", "2026", "12", "a")); err != nil {
		t.Fatal(err)
	}
	at(w, "2027-01-01 08:15") // server baru hidup pukul 08.15 → tetap dijalankan
	got = tick(t, w)
	if len(got) != 2 || *got[0].NewPhotoCount != 1 || *got[0].PhotoCount != 3 {
		t.Fatalf("hari 2: %+v", got[0])
	}
	if k := tarKeys(t, r.files["afms-foto-20270101-081500-001.tar.gz"]); strings.Join(k, ",") != "farm/2027/01/c" {
		t.Errorf("hari 2 mengirim ulang: %v", k)
	}
}

func TestDriveGagalTetapTersimpanLaluMenyusul(t *testing.T) {
	r := newReceiver(t)
	w, up := newTestWorker(t, r)
	put(t, up, "a", []byte("foto a"))
	const reason = `Folder Drive masih terbuka lewat tautan.`
	r.fail = func(string) (int, string) { return 200, `{"ok":false,"error":"` + reason + `"}` }
	at(w, "2026-12-31 02:00")
	got := tick(t, w)[0]
	if got.Status != statusPartial || *got.DriveStatus != driveFailed || !strings.Contains(*got.Message, reason) || !got.LocalAvailable {
		t.Fatalf("%+v", got)
	}
	if r.calls != 1 {
		t.Errorf("penolakan tidak perlu diulang: %d panggilan", r.calls)
	}
	// Gangguan sementara diulang 3x; URL penerima tidak bocor ke pesan.
	r.calls, r.fail = 0, func(string) (int, string) { return 503, "" }
	at(w, "2027-01-01 02:00")
	if got = tick(t, w)[0]; got.Status != statusPartial || r.calls != 3 || strings.Contains(*got.Message, "http") {
		t.Fatalf("%d panggilan, %+v", r.calls, got)
	}
	r.fail = nil
	at(w, "2027-01-02 02:00")
	if got = tick(t, w)[0]; got.Status != statusSucceeded || len(r.files) != 2 {
		t.Fatalf("foto tertunda harus menyusul: %+v, berkas %d", got, len(r.files))
	}
}

func TestDumpGagalAtauTerpotong(t *testing.T) {
	w, _ := newTestWorker(t, nil)
	for i, dump := range []func(context.Context, io.Writer) error{
		func(_ context.Context, out io.Writer) error {
			_, err := io.WriteString(out, "CREATE TABLE")
			return err
		},
		func(context.Context, io.Writer) error { return errors.New("password authentication failed for user") },
	} {
		w.dump = dump
		at(w, []string{"2026-12-30 02:00", "2026-12-31 02:00"}[i])
		got := tick(t, w)[0]
		if got.Status != statusFailed || got.DatabaseFile != nil || *got.Message != "Database gagal disimpan." {
			t.Errorf("%d: %+v", i, got)
		}
	}
	if left, _ := os.ReadDir(filepath.Join(w.set.Dir, dbDir)); len(left) != 0 {
		t.Errorf("berkas rusak tertinggal: %v", left)
	}
}

func TestTanpaDriveDanTerhentiSaatServerMati(t *testing.T) {
	w, _ := newTestWorker(t, nil)
	ctx := context.Background()
	if _, err := w.db.Q(ctx).Exec(ctx, `INSERT INTO backups (id, trigger, status) VALUES (gen_random_uuid(), 'manual', 'running')`); err != nil {
		t.Fatal(err)
	}
	stop := w.Start(ctx)
	var items []Backup
	for i := 0; i < 100; i++ {
		o, err := NewService(w.db, w.set, nil).List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if items = o.Items; items[0].Status == statusFailed {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	stop()
	if items[0].Status != statusFailed || !strings.Contains(*items[0].Message, "Terhenti") {
		t.Fatalf("%+v", items)
	}
	at(w, "2026-12-31 02:00")
	for _, b := range tick(t, w) {
		if b.Trigger == "scheduled" && (b.Status != statusSucceeded || *b.DriveStatus != driveOff) {
			t.Fatalf("%+v", b)
		}
	}
}

func TestKirimBerkasBesarDipecah(t *testing.T) {
	r := newReceiver(t)
	c := newDriveClient(r.URL, "x", 0)
	data := bytes.Repeat([]byte("0123456789"), (maxPart+10)/10+1)
	if err := c.send(context.Background(), "afms-db-1.sql.gz", data); err != nil {
		t.Fatal(err)
	}
	if got := append(r.files["afms-db-1.sql.gz.part01"], r.files["afms-db-1.sql.gz.part02"]...); len(r.files) != 2 || !bytes.Equal(got, data) {
		t.Fatalf("%d bagian, %d byte", len(r.files), len(got))
	}
}

func TestTujuanDariBasisData(t *testing.T) {
	r := newReceiver(t)
	w, _ := newTestWorker(t, nil)
	w.set.SealKey = []byte("kunci server")
	ctx := context.Background()
	sealed, err := seal(w.set.SealKey, "rahasia-drive")
	if err != nil || bytes.Contains(sealed, []byte("rahasia")) {
		t.Fatalf("kunci harus tersandi: %v", err)
	}
	if _, err := w.db.Q(ctx).Exec(ctx, `INSERT INTO backup_drive (url, sealed_secret) VALUES ($1, $2)`, r.URL, sealed); err != nil {
		t.Fatal(err)
	}
	at(w, "2026-12-31 02:00")
	if got := tick(t, w)[0]; got.Status != statusSucceeded || *got.DriveStatus != driveSent || r.secret != "rahasia-drive" {
		t.Fatalf("%+v, kunci %q", got, r.secret)
	}
	// Kunci penyandi berganti: backup tetap tersimpan, dan halaman menyebut cara memperbaikinya.
	w.set.SealKey = []byte("server baru")
	at(w, "2027-01-01 02:00")
	if got := tick(t, w)[0]; got.Status != statusPartial || !strings.Contains(*got.Message, "Isi ulang") {
		t.Fatalf("%+v", got)
	}
}
