package admincore

import (
	"sort"
	"strings"

	"afms-api/internal/platform/rbac"
)

// Katalog matriks Modul × Aksi (GET /v1/permissions). Isinya = semua string izin yang diperiksa server:
// kolom Izin di indeks endpoint (routes_gen.go), izin di RBAC.md, dan §3 doc 07. Urutan modul mengikuti
// daftar modul di doc 07 §6.4.

type permAction struct{ Key, Label string }

type permModule struct {
	Module  string
	Label   string
	Actions []permAction
}

var (
	aView    = permAction{"view", "Lihat"}
	aManage  = permAction{"manage", "Kelola"}
	aApprove = permAction{"approve", "Setujui"}
	aReceive = permAction{"receive", "Terima"}
	aVoid    = permAction{"void", "Batalkan"}
	aAdjust  = permAction{"adjust", "Koreksi"}
	aUse     = permAction{"use", "Gunakan"}
	aAdmin   = permAction{"admin", "Admin"}
	aRun     = permAction{"run", "Jalankan"}
	aPrint   = permAction{"print", "Cetak"}
)

var catalog = []permModule{
	{"dashboard", "Dashboard", []permAction{aView}},
	{"livestock", "Ternak", []permAction{aView, aManage}},
	{"weighing", "Penimbangan", []permAction{aView, aManage}},
	{"health", "Kesehatan & Karantina", []permAction{aView, aManage}},
	{"mortality", "Kematian", []permAction{aView, aManage, aApprove}},
	{"exit", "Ternak Keluar", []permAction{aView, aManage}},
	{"farm", "Kandang & Farm", []permAction{aView, aManage, aAdmin}},
	{"transfer", "Mutasi", []permAction{aView, aManage, aReceive}},
	{"handover", "Serah Terima Shift", []permAction{aView, aManage}},
	{"feed", "Pakan & Stok", []permAction{aView, aManage}},
	{"variance", "Selisih", []permAction{aView, aManage}},
	{"batch", "Batch Potong", []permAction{aView, aManage}},
	{"slaughter", "Pemotongan", []permAction{aView, aManage}},
	{"carcass", "Karkas", []permAction{aView}},
	{"inventory", "Cold Storage & Produk", []permAction{aView, aManage}},
	{"scan", "Scan", []permAction{aUse}},
	{"customer", "Customer", []permAction{aView, aManage}},
	{"sales", "Sales Order & Nota", []permAction{aView, aManage, aVoid}},
	{"invoice", "Invoice", []permAction{aView, aManage, aVoid}},
	{"payment", "Pembayaran", []permAction{aView, aManage, aVoid}},
	{"shipment", "Pengiriman", []permAction{aView, aManage, aVoid}},
	{"partner", "Mitra", []permAction{aView, aManage}},
	{"settlement", "Settlement Mitra", []permAction{aView, aManage}},
	{"finance", "Keuangan", []permAction{aView, aManage, aVoid}},
	{"period", "Periode & Koreksi", []permAction{aView, aManage, aAdjust, aApprove}},
	{"report", "Laporan", []permAction{aView}},
	{"master", "Master Data", []permAction{aView, aManage}},
	{"employee", "Data ABK", []permAction{aView, aManage}},
	{"task", "Tugas", []permAction{aView, aManage}},
	{"performance", "Performa ABK", []permAction{aView, aManage}},
	{"payroll", "Gaji", []permAction{aView, aManage, aVoid}},
	{"audit", "Audit Trail", []permAction{aView}},
	{"settings", "Pengaturan", []permAction{aView, aManage}},
	{"system", "Sistem", []permAction{aView, {"backup", "Backup"}, {"email", "Email"}}},
	{"user", "User", []permAction{aView, aManage}},
	{"role", "Role & Hak Akses", []permAction{aView, aManage}},
	{"api_token", "Token API", []permAction{{"manage", "Kelola"}}},
	{"import", "Impor", []permAction{aManage}},
	{"export", "Ekspor", []permAction{aRun}},
	{"label", "Label", []permAction{aPrint}},
	{"trace", "Trace", []permAction{aView}},
}

var (
	knownPerms   = map[string]bool{}
	knownDomains = map[string]bool{}
)

func init() {
	for _, m := range catalog {
		knownDomains[m.Module] = true
		for _, a := range m.Actions {
			knownPerms[m.Module+"."+a.Key] = true
		}
	}
}

// permissionCount adalah jumlah string izin pada katalog.
func permissionCount() int { return len(knownPerms) }

// validPermission: `*`, `domain.*` (domain dikenal), atau izin di katalog.
func validPermission(p string) bool {
	if p == "*" {
		return true
	}
	if d, ok := strings.CutSuffix(p, ".*"); ok {
		return knownDomains[d]
	}
	return knownPerms[p]
}

// covers menentukan apakah pemegang izin `held` boleh MEMBERI izin `perm` (batas eskalasi):
// `*` hanya bagi pemegang `*`; `domain.*` bagi pemegang `*` atau `domain.*` itu sendiri (izin tunggal
// tidak cukup memberi wildcard-nya); izin biasa bagi yang `Can`.
func covers(held rbac.Set, perm string) bool {
	switch {
	case perm == "*":
		_, ok := held["*"]
		return ok
	case strings.HasSuffix(perm, ".*"):
		if _, ok := held["*"]; ok {
			return true
		}
		_, ok := held[perm]
		return ok
	default:
		return held.Can(perm)
	}
}

// normalizePermissions membuang duplikat dan mengurutkan.
func normalizePermissions(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, p := range in {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
