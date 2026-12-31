package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5" //nolint:gosec // hanya pemeriksaan keutuhan kiriman, bukan keamanan
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const (
	// maxPart: ukuran satu kiriman. Apps Script membatasi permintaan 50 MB (base64 = +33%) dan memuat isinya di memori.
	maxPart = 10 << 20
	// archiveTarget: arsip foto ditutup setelah isinya sebesar ini.
	archiveTarget = 9 << 20
)

// driveClient mengirim berkas ke web app deploy/drive-penerima.gs, yang hanya bisa menambah berkas ke satu folder Drive.
type driveClient struct {
	url, secret string
	dest        string // sidik URL: ganti penerima = semua foto dikirim ulang ke tempat baru
	http        *http.Client
	retryDelay  time.Duration
}

func newDriveClient(u, secret string, retryDelay time.Duration) *driveClient {
	sum := sha256.Sum256([]byte(u))
	return &driveClient{url: u, secret: secret, dest: hex.EncodeToString(sum[:8]), http: &http.Client{Timeout: 6 * time.Minute}, retryDelay: retryDelay}
}

// sendToDrive mengirim dump basis data, lalu foto yang belum pernah terkirim (dikemas per ±9 MB).
func (w *Worker) sendToDrive(ctx context.Context, drive *driveClient, database, stamp string) error {
	data, err := os.ReadFile(filepath.Join(w.set.Dir, dbDir, database))
	if err != nil {
		return err
	}
	if err := drive.send(ctx, database, data); err != nil {
		return err
	}

	sent := map[string]bool{}
	rows, err := w.db.Q(ctx).Query(ctx, `SELECT storage_key FROM backup_sent_files WHERE destination = $1`, drive.dest)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return err
		}
		sent[k] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}

	root := filepath.Join(w.set.Dir, photoDir)
	var keys []string
	var pending int64
	seq := 0
	flush := func() error {
		if len(keys) == 0 {
			return nil
		}
		seq++
		name := fmt.Sprintf("afms-foto-%s-%03d.tar.gz", stamp, seq)
		data, err := archive(root, keys)
		if err != nil {
			return err
		}
		if err := drive.send(ctx, name, data); err != nil {
			return err
		}
		// Dicatat per arsip: bila arsip berikutnya gagal, yang sudah terkirim tidak dikirim ulang.
		if _, err := w.db.Q(ctx).Exec(ctx, `INSERT INTO backup_sent_files (destination, storage_key, archive) SELECT $1, unnest($2::text[]), $3 ON CONFLICT DO NOTHING`,
			drive.dest, keys, name); err != nil {
			return err
		}
		keys, pending = nil, 0
		return nil
	}
	if err := walkFiles(ctx, root, func(key string, size int64) error {
		if sent[key] {
			return nil
		}
		if pending > 0 && pending+size > archiveTarget {
			if err := flush(); err != nil {
				return err
			}
		}
		keys, pending = append(keys, key), pending+size
		return nil
	}); err != nil {
		return err
	}
	return flush()
}

func archive(root string, keys []string) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, k := range keys {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(k)))
		if err != nil {
			return nil, err
		}
		if err := tw.WriteHeader(&tar.Header{Name: k, Mode: 0o600, Size: int64(len(data)), ModTime: time.Now()}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// send mengirim satu berkas; yang lebih besar dari maxPart dipecah menjadi NAMA.part01, NAMA.part02, … (satukan dengan cat).
func (c *driveClient) send(ctx context.Context, name string, data []byte) error {
	if len(data) <= maxPart {
		return c.sendPart(ctx, name, data)
	}
	for i := 1; len(data) > 0; i++ {
		n := min(maxPart, len(data))
		if err := c.sendPart(ctx, fmt.Sprintf("%s.part%02d", name, i), data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func (c *driveClient) sendPart(ctx context.Context, name string, data []byte) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.retryDelay):
			}
		}
		var retry bool
		if retry, err = c.post(ctx, name, data); err == nil || !retry {
			return err
		}
	}
	return err
}

// post mengirim satu permintaan; retry=true untuk gangguan sementara (jaringan, 5xx).
func (c *driveClient) post(ctx context.Context, name string, data []byte) (retry bool, err error) {
	sum := md5.Sum(data) //nolint:gosec
	want := hex.EncodeToString(sum[:])
	// Kunci dikirim di isi permintaan, bukan di URL, supaya tidak tercatat di log mana pun.
	body, err := json.Marshal(map[string]string{"secret": c.secret, "name": name, "md5": want, "data": base64.StdEncoding.EncodeToString(data)})
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return false, &userError{"Alamat penerima Drive tidak valid."}
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req) // Apps Script membalas lewat pengalihan 302 yang diikuti dengan GET.
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // tanpa URL penerima di log
		}
		return true, errors.Join(&userError{"Google tidak dapat dihubungi."}, err)
	}
	defer res.Body.Close()
	reply, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil || res.StatusCode >= 500 {
		return true, errors.Join(&userError{"Google tidak dapat dihubungi."}, fmt.Errorf("status %d", res.StatusCode), err)
	}
	var out struct {
		OK         bool
		MD5, Error string
	}
	if json.Unmarshal(reply, &out) != nil {
		return false, errors.Join(&userError{"Balasan Google tidak dikenal. Periksa pemasangan web app (akses: Anyone)."}, fmt.Errorf("status %d", res.StatusCode))
	}
	if !out.OK || out.MD5 != want {
		r := []rune(out.Error)
		return false, &userError{string(r[:min(len(r), 300)])}
	}
	return false, nil
}
