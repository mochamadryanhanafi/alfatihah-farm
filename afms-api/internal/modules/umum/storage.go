package umum

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Storage adalah port penyimpanan berkas unggahan. Implementasi bawaan: LocalStorage (disk, hanya dev);
// S3/GCS dapat menyusul tanpa mengubah service. Kunci (key) dibuat server; tidak pernah berasal dari klien.
type Storage interface {
	// Put menyimpan isi r sebagai key (menimpa bila ada) dan mengembalikan jumlah byte tertulis.
	Put(ctx context.Context, key string, r io.Reader) (int64, error)
	// Open membuka berkas; galat yang memenuhi errors.Is(err, fs.ErrNotExist) bila tidak ada.
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete menghapus berkas; tidak galat bila sudah tidak ada.
	Delete(ctx context.Context, key string) error
}

func defaultUploadDir() string { return filepath.Join(os.TempDir(), "afms-uploads") }

// LocalStorage menyimpan berkas di direktori lokal (AFMS_UPLOAD_DIR).
type LocalStorage struct{ root string }

// NewLocalStorage membuat direktori akar bila belum ada.
func NewLocalStorage(dir string) (*LocalStorage, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("umum: direktori unggahan tidak valid: %w", err)
	}
	return &LocalStorage{root: abs}, nil
}

var errBadKey = errors.New("umum: kunci penyimpanan tidak valid")

// path memetakan key ke jalur di bawah root; menolak key yang keluar dari root.
func (l *LocalStorage) path(key string) (string, error) {
	if key == "" || strings.ContainsRune(key, '\\') || strings.ContainsRune(key, 0) || strings.HasPrefix(key, "/") {
		return "", errBadKey
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", errBadKey
		}
	}
	p := filepath.Join(l.root, filepath.FromSlash(key))
	if rel, err := filepath.Rel(l.root, p); err != nil || strings.HasPrefix(rel, "..") {
		return "", errBadKey
	}
	return p, nil
}

func (l *LocalStorage) Put(_ context.Context, key string, r io.Reader) (int64, error) {
	p, err := l.path(key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".put-*")
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(tmp, r)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return 0, err
	}
	if err := os.Rename(tmp.Name(), p); err != nil {
		_ = os.Remove(tmp.Name())
		return 0, err
	}
	return n, nil
}

func (l *LocalStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	p, err := l.path(key)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

func (l *LocalStorage) Delete(_ context.Context, key string) error {
	p, err := l.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
