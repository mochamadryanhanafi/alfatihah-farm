// Package salesfee adalah satu-satunya sumber nama biaya tambahan penjualan (05-penjualan.md §3 `extra_cost_kind`)
// dan aturan peringatan biaya terlalu kecil (§5.2). Dipakai modul penjualan, opspenjualan, dan dokumen supaya nama di
// layar, PDF, dan pesan server tidak pernah berbeda.
package salesfee

import (
	"slices"
	"strings"

	"afms-api/internal/platform/httpx"
)

// LowLimit: biaya di bawah nominal ini (dan lebih dari 0) diberi peringatan, tidak ditolak.
const LowLimit int64 = 1000

// CodeLow adalah `warnings[].code` untuk biaya di bawah LowLimit.
const CodeLow = "extra_cost_low"

// Saran pada pesan peringatan: nominal yang diketik vs nominal hasil hitung Lampiran Chiller.
const (
	HintTyped   = "Periksa lagi, mungkin kurang tiga angka nol."
	HintChiller = "Periksa lagi jarak, jam, dan tarif di Template Dokumen."
)

var kinds = []string{"shipping", "chiller", "driver", "driver_overtime", "other"}

var labels = map[string]string{
	"shipping":        "Ongkir",
	"chiller":         "Biaya chiller",
	"driver":          "Biaya driver",
	"driver_overtime": "Biaya driver di luar jam kerja",
	"other":           "Biaya lainnya",
}

// Valid melaporkan apakah kind termasuk `extra_cost_kind`.
func Valid(kind string) bool { return slices.Contains(kinds, kind) }

// Rank adalah urutan tampil kind (sama di layar dan PDF); kind tak dikenal di akhir.
func Rank(kind string) int {
	if i := slices.Index(kinds, kind); i >= 0 {
		return i
	}
	return len(kinds)
}

// Label adalah nama biaya untuk pengguna.
func Label(kind string) string {
	if l, ok := labels[kind]; ok {
		return l
	}
	return labels["other"]
}

// LabelNote menulis nama biaya beserta keterangannya: "Biaya lainnya (e-toll)".
func LabelNote(kind, note string) string {
	if n := strings.TrimSpace(note); n != "" {
		return Label(kind) + " (" + n + ")"
	}
	return Label(kind)
}

// LowWarning mengembalikan peringatan bila 0 < amount < LowLimit. Pesan sengaja tidak memuat nominalnya.
func LowWarning(kind string, amount int64, hint string) (httpx.Warning, bool) {
	if amount <= 0 || amount >= LowLimit {
		return httpx.Warning{}, false
	}
	return httpx.Warning{Code: CodeLow, Message: Label(kind) + " di bawah Rp 1.000. " + hint}, true
}
