// Package masterdata melayani 6 endpoint Master Data generik (docs/endpoints/07-web-admin.md §6.2) untuk 21 dataset
// referensi. Modul ini bertipe AGREGAT: ia membaca lintas tabel (jumlah pemakaian `usage_count`, populasi blok, stok
// gudang) dengan SQL read-only, dan MENULIS hanya ke tabel master yang dimiliki tiap dataset (lihat catalog.go:
// kolom Table). Kolom/tabel tambahan dibuat migrasi 0820_masterdata.sql.
package masterdata

import (
	"regexp"
	"strings"
	"time"
)

// Izin.
const (
	PermView   = "master.view"
	PermManage = "master.manage"
	PermFarm   = "farm.admin"
	// PermMoney: field uang (💰) dikirim bila finance.view ATAU master.manage (WA-8).
	permFinance = "finance.view"
)

// FieldType = enum field_type (§5.7).
type FieldType string

const (
	TString  FieldType = "string"
	TText    FieldType = "text"
	TInteger FieldType = "integer"
	TBoolean FieldType = "boolean"
	TEnum    FieldType = "enum"
	TRef     FieldType = "ref"
	TTime    FieldType = "time"
	TGram    FieldType = "gram"
	TMoney   FieldType = "money"
)

// Field adalah satu field khusus dataset (selain bidang umum id/code/name/is_active/…).
type Field struct {
	Key      string
	Label    string
	Type     FieldType
	Required bool
	ReadOnly bool
	MaxLen   *int
	Min, Max *int64
	Enum     []string
	Ref      string // kunci dataset/lookup rujukan (Type = TRef)

	Col      string // kolom tulis; "" = Key
	Sel      string // ekspresi baca (alias tabel t); "" = t."<kolom>"
	NullZero bool   // null/kosong disimpan sebagai 0 (kolom NOT NULL DEFAULT 0)
}

func (f Field) col() string {
	if f.Col != "" {
		return f.Col
	}
	return f.Key
}

func (f Field) isMoney() bool { return f.Type == TMoney }

// Filter adalah saringan tambahan di daftar.
type Filter struct {
	Key  string
	Col  string
	Enum []string // bila bukan nil: nilai harus salah satunya; selain itu harus UUID
}

// Dataset menggambarkan satu set data referensi.
type Dataset struct {
	Key, Group, Label string
	Table             string
	Scope             string // "farm" | "organization"
	CanCreate         bool
	CanDelete         bool
	WritePerm         string
	Fields            []Field
	Filters           []Filter

	CodePrefix  string // awalan kode otomatis
	CodeNoDash  bool   // K{n} (tanpa tanda hubung)
	CodeLocked  bool   // code dihitung server (blocks, storage-locations): tidak boleh dikirim
	NameMax     int    // 0 = 100
	NameExpr    string // ekspresi baca name; "" = t.name
	NameScope   string // kunci field pelingkup keunikan name ("pen_id"); "" = seluruh farm
	LockKey     string // kunci kunci-tulis; "" = Key (dataset berkaitan berbagi kunci)
	Usage       string // ekspresi SQL jumlah pemakaian (alias t); "" = 0
	SystemExpr  string // ekspresi SQL baris bawaan sistem; "" = tidak ada
	SystemLocks []string
	// Kolom tambahan saat INSERT (mis. kolom NOT NULL warisan tabel domain lain).
	InsertExtra map[string]any

	hooks hooks
}

func (d *Dataset) nameMax() int {
	if d.NameMax > 0 {
		return d.NameMax
	}
	return 100
}

func (d *Dataset) lockKey() string {
	if d.LockKey != "" {
		return d.LockKey
	}
	return d.Key
}

func (d *Dataset) field(key string) (Field, bool) {
	for _, f := range d.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return Field{}, false
}

// refTable memetakan kunci rujukan ke tabel (hanya dataset/lookup yang dipakai katalog).
var refTable = map[string]string{
	"pens": "pens", "blocks": "blocks", "task-categories": "task_categories", "stock-items": "stock_items", "warehouses": "warehouses",
}

var codeRe = regexp.MustCompile(`^[A-Z0-9-]+$`)
var timeRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func normCode(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// timeNow dipakai hanya untuk ParseList (periode tidak dipakai daftar master); disuntik agar mudah diuji.
var timeNow = time.Now
