package backup

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

const (
	dbDir     = "database" // <Dir>/database/afms-db-….sql.gz
	photoDir  = "foto"     // <Dir>/foto/<storage_key>: salinan folder unggahan, hanya ditambah
	runLimit  = 3 * time.Hour
	pollEvery = 10 * time.Second
)

var databaseFile = regexp.MustCompile(`^afms-db-\d{8}-\d{6}\.sql\.gz$`)

// userError adalah sebab gagal yang aman ditampilkan di halaman Backup; galat lain hanya masuk log.
type userError struct{ msg string }

func (e *userError) Error() string { return e.msg }

// Worker menjadwalkan dan menjalankan backup. Satu instans API per basis data (topologi produksi AFMS).
type Worker struct {
	db         *db.DB
	set        Settings
	now        func() time.Time
	retryDelay time.Duration                                // jeda ulang kirim ke Drive
	dump       func(ctx context.Context, w io.Writer) error // bawaan: pg_dump
}

// NewWorker membuat pekerja.
func NewWorker(d *db.DB, set Settings) *Worker {
	w := &Worker{db: d, set: set, now: time.Now, retryDelay: time.Minute}
	w.dump = w.pgDump
	return w
}

// Start menjalankan pekerja sampai stop() dipanggil; tidak melakukan apa pun bila backup tidak aktif.
func (w *Worker) Start(ctx context.Context) (stop func()) {
	if !w.set.enabled() {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		w.loop(ctx)
	}()
	var once sync.Once
	return func() { once.Do(func() { cancel(); wg.Wait() }) }
}

func (w *Worker) loop(ctx context.Context) {
	// Baris yang masih 'running' pasti milik proses sebelumnya. Tidak diulang otomatis: bila backup itu sendiri yang
	// menjatuhkan server, mengulangnya akan membuat API mati-hidup terus.
	if _, err := w.db.Q(ctx).Exec(ctx, `UPDATE backups SET status = 'failed', finished_at = $1, message = $2 WHERE status = 'running'`,
		w.now(), "Terhenti karena server dimulai ulang."); err != nil { // ⚠ copy usulan
		slog.Error("backup: menutup backup terhenti gagal", "err", err)
	}
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		if err := w.tick(ctx); err != nil && ctx.Err() == nil {
			slog.Error("backup: pekerja gagal", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// tick mengantrekan backup hari ini bila sudah waktunya, lalu menjalankan yang antre.
func (w *Worker) tick(ctx context.Context) error {
	q, now := w.db.Q(ctx), w.now().In(httpx.Jakarta)
	if now.Hour() >= scheduleHour {
		// Bentrok = sudah ada untuk hari ini, atau backup lain sedang berjalan (dicoba lagi pada tick berikutnya).
		if _, err := q.Exec(ctx, `INSERT INTO backups (id, trigger, scheduled_for, created_at) VALUES ($1, 'scheduled', $2, $3) ON CONFLICT DO NOTHING`,
			id.New(), now.Format("2006-01-02"), now); err != nil {
			return err
		}
	}
	var bid string
	err := q.QueryRow(ctx, `UPDATE backups SET status = 'running' WHERE status = 'queued' RETURNING id::text`).Scan(&bid)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	rctx, cancel := context.WithTimeout(ctx, runLimit)
	defer cancel()
	res := w.run(rctx)
	if ctx.Err() != nil {
		return ctx.Err() // server berhenti: baris ditutup saat start berikutnya
	}
	slog.Info("backup: selesai", "status", res.status, "drive", res.driveStatus)
	_, err = q.Exec(ctx, `UPDATE backups SET status = $2, finished_at = $3, database_file = $4, database_size = $5, photo_count = $6, photo_size = $7,
			new_photo_count = $8, drive_status = $9, message = $10 WHERE id = $1`,
		bid, res.status, w.now(), res.file, res.fileSize, res.photos, res.photoSize, res.newPhotos, res.driveStatus, res.message)
	return err
}

type result struct {
	status            string
	file              *string
	fileSize          *int64
	photos, newPhotos *int
	photoSize         *int64
	driveStatus       *string
	message           *string
}

func (w *Worker) run(ctx context.Context) result {
	res := result{status: statusFailed}
	fail := func(prefix string, err error) result {
		slog.Error("backup: gagal", "tahap", prefix, "err", err)
		msg := prefix
		var ue *userError
		if errors.As(err, &ue) {
			msg += " " + ue.msg
		}
		res.message = &msg
		return res
	}
	stamp := w.now().In(httpx.Jakarta).Format("20060102-150405")

	// Basis data lebih dulu: setiap foto yang dirujuk dump pasti sudah ada saat foto disalin.
	name := "afms-db-" + stamp + ".sql.gz"
	size, err := w.dumpDatabase(ctx, name)
	if err != nil {
		return fail("Database gagal disimpan.", err) // ⚠ copy usulan (juga pesan lain di bawah)
	}
	res.file, res.fileSize = &name, &size

	count, added, total, err := w.copyPhotos(ctx)
	if err != nil {
		return fail("Foto gagal disalin.", err)
	}
	res.photos, res.newPhotos, res.photoSize = &count, &added, &total
	w.prune()

	failDrive := func(err error) result {
		bad := driveFailed
		res.status, res.driveStatus = statusPartial, &bad
		return fail("Tersimpan di server, tetapi gagal dikirim ke Drive.", err)
	}
	url, secret, err := loadDrive(ctx, w.db.Q(ctx), w.set)
	if err != nil {
		return failDrive(err)
	}
	off := driveOff
	res.status, res.driveStatus = statusSucceeded, &off
	if url != "" {
		if err := w.sendToDrive(ctx, newDriveClient(url, secret, w.retryDelay), name, stamp); err != nil {
			return failDrive(err)
		}
		ok := driveSent
		res.driveStatus = &ok
	}
	return res
}

func (w *Worker) dumpDatabase(ctx context.Context, name string) (int64, error) {
	dir := filepath.Join(w.set.Dir, dbDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return 0, err
	}
	tail := &tailWriter{}
	size, err := writeFile(filepath.Join(dir, name), func(f io.Writer) error {
		gz := gzip.NewWriter(f)
		if err := w.dump(ctx, io.MultiWriter(gz, tail)); err != nil {
			return err
		}
		return gz.Close()
	}, func() error {
		// pg_dump menulis penutup ini paling akhir; tanpa itu dump terpotong.
		if !bytes.Contains(tail.buf, []byte("PostgreSQL database dump complete")) {
			return errors.New("dump tidak lengkap")
		}
		return nil
	})
	return size, err
}

// pgDump memakai koneksi yang sama dengan API. Kata sandi lewat lingkungan proses, bukan argumen.
func (w *Worker) pgDump(ctx context.Context, out io.Writer) error {
	c := w.db.Pool().Config().ConnConfig
	cmd := exec.CommandContext(ctx, "pg_dump", "--no-owner", "--no-privileges")
	cmd.Env = append(os.Environ(), "PGHOST="+c.Host, "PGPORT="+strconv.Itoa(int(c.Port)), "PGUSER="+c.User, "PGPASSWORD="+c.Password, "PGDATABASE="+c.Database)
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = out, &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pg_dump: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// copyPhotos menyalin berkas unggahan yang belum ada di backup. Berkas unggahan tidak pernah berubah isinya (kunci =
// id unggahan), jadi yang sudah tersalin dengan ukuran sama dilewati; yang dihapus di aplikasi tetap ada di backup.
func (w *Worker) copyPhotos(ctx context.Context) (count, added int, total int64, err error) {
	root := filepath.Join(w.set.Dir, photoDir)
	if err = os.MkdirAll(root, 0o700); err != nil {
		return
	}
	if w.set.UploadDir != "" {
		err = walkFiles(ctx, w.set.UploadDir, func(key string, size int64) error {
			dst := filepath.Join(root, filepath.FromSlash(key))
			if st, serr := os.Stat(dst); serr == nil && st.Size() == size {
				return nil
			}
			src, oerr := os.Open(filepath.Join(w.set.UploadDir, filepath.FromSlash(key)))
			if errors.Is(oerr, fs.ErrNotExist) {
				return nil // dihapus sesudah didaftar
			}
			if oerr != nil {
				return oerr
			}
			defer src.Close()
			if merr := os.MkdirAll(filepath.Dir(dst), 0o700); merr != nil {
				return merr
			}
			added++
			_, werr := writeFile(dst, func(f io.Writer) error { _, cerr := io.Copy(f, src); return cerr }, nil)
			return werr
		})
		if err != nil {
			return
		}
	}
	err = walkFiles(ctx, root, func(_ string, size int64) error { count++; total += size; return nil })
	return
}

// prune menghapus salinan basis data yang lebih tua dari keepDays. Dipanggil hanya setelah dump baru berhasil.
func (w *Worker) prune() {
	dir := filepath.Join(w.set.Dir, dbDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		slog.Error("backup: baca folder gagal", "err", err)
		return
	}
	limit := "afms-db-" + w.now().In(httpx.Jakarta).AddDate(0, 0, -keepDays).Format("20060102-150405")
	for _, e := range entries {
		if databaseFile.MatchString(e.Name()) && e.Name() < limit {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				slog.Error("backup: hapus backup lama gagal", "err", err)
			}
		}
	}
}

// walkFiles memanggil fn untuk tiap berkas biasa di root (kunci berpemisah "/"), urut nama. Berkas berawalan titik =
// tulisan yang belum selesai.
func walkFiles(ctx context.Context, root string, fn func(key string, size int64) error) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		info, err := d.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		return fn(filepath.ToSlash(rel), info.Size())
	})
}

// writeFile menulis lewat berkas sementara lalu rename, sehingga berkas yang tampak selalu utuh.
func writeFile(path string, write func(io.Writer) error, check func() error) (int64, error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(f.Name()) // tidak berpengaruh setelah rename
	err = write(f)
	if err == nil && check != nil {
		err = check()
	}
	if err == nil {
		err = f.Sync()
	}
	st, serr := f.Stat()
	if err = errors.Join(err, serr, f.Close()); err != nil {
		return 0, err
	}
	return st.Size(), os.Rename(f.Name(), path)
}

// tailWriter menyimpan potongan akhir aliran.
type tailWriter struct{ buf []byte }

func (t *tailWriter) Write(p []byte) (int, error) {
	const keep = 1024
	t.buf = append(t.buf, p[max(0, len(p)-keep):]...)
	t.buf = append(t.buf[:0], t.buf[max(0, len(t.buf)-keep):]...)
	return len(p), nil
}
