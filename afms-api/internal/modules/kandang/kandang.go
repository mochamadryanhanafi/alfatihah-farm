// Package kandang adalah modul Kandang, Mutasi, Serah Terima Shift, Stok & Persediaan, Pembelian, dan
// Pemberian Pakan (AFMS-201…209, AFMS-301…310). Kontrak: docs/endpoints/03-kandang-stok.md.
//
// Susunan berkas: kandang.go (konstanta, tipe bersama) · qty.go (desimal bilangan bulat) · ports.go (port ke
// domain lain) · memory.go (fake port untuk uji/dev) · service.go (inti) · pen.go · transfer.go · handover.go ·
// stock.go · purchase.go · feeding.go · lookup.go (aturan + SQL per sub-domain) · handler_*.go (HTTP + DTO).
package kandang

import (
	"time"

	"afms-api/internal/platform/auth"
)

// Izin (RBAC.md + catatan izin §2 dokumen 03).
const (
	PermFarmView       = "farm.view"
	PermTransferView   = "transfer.view"
	PermTransferManage = "transfer.manage"
	PermTransferRecv   = "transfer.receive"
	PermHandoverView   = "handover.view"
	PermHandoverManage = "handover.manage"
	PermFeedView       = "feed.view"
	PermFeedManage     = "feed.manage"
	PermMasterView     = "master.view"
	PermMasterManage   = "master.manage"
	PermFinanceView    = "finance.view"
	PermHealthManage   = "health.manage"
)

// CanSeeMoney = izin uang modul ini: finance.view ATAU master.view (kontrak §2). ABK tidak memilikinya.
func CanSeeMoney(p *auth.Principal) bool { return p.Can(PermFinanceView) || p.Can(PermMasterView) }

// Enum (nilai persis API, §3).
const (
	TypePen    = "pen"
	TypeBlock  = "block"
	TypeAnimal = "animal"

	StatusRecorded = "recorded"
	StatusSent     = "sent"

	ReasonSeparation = "separation"
	ReasonCapacity   = "capacity"
	ReasonQuarantine = "quarantine"
	ReasonOther      = "other"

	QuarantineSick  = "sick"
	QuarantineBirth = "birth"

	EffectNone    = "none"
	EffectStarted = "started"
	EffectEnded   = "ended"

	ResultMoved     = "moved"
	ResultInTransit = "in_transit"

	FillEmpty      = "empty"
	FillFilled     = "filled"
	FillAlmostFull = "almost_full"
	FillFull       = "full"

	SupplySufficient = "sufficient"
	SupplyLow        = "low"
	SupplyEmpty      = "empty"

	StockSafe = "safe"
	StockLow  = "low"
	StockOut  = "out"

	ItemActive   = "active"
	ItemInactive = "inactive"

	KindFeed       = "feed"
	KindMedicine   = "medicine"
	KindVitamin    = "vitamin"
	KindSupplement = "supplement"
	KindOther      = "other"

	MoveTypePurchase   = "purchase"
	MoveTypeUsage      = "usage"
	MoveTypeAdjustment = "adjustment"
	SrcPurchase        = "purchase"
	SrcFeeding         = "feeding"
	SrcUsage           = "usage"
	SrcAdjustment      = "adjustment"

	InputBase    = "base"
	InputPackage = "package"

	PayUnpaid = "unpaid"
	PayPaid   = "paid"

	// UtilizationWarningPct dikirim server agar klien tidak meng-hardcode batas peringatan (kontrak §5.1.1).
	UtilizationWarningPct = 95
)

var (
	transferTypes = map[string]bool{TypePen: true, TypeBlock: true, TypeAnimal: true}
	reasons       = map[string]bool{ReasonSeparation: true, ReasonCapacity: true, ReasonQuarantine: true, ReasonOther: true}
	supplyStates  = map[string]bool{SupplySufficient: true, SupplyLow: true, SupplyEmpty: true}
	timeSlots     = map[string]bool{"morning": true, "midday": true, "evening": true, "night": true}
	moveTypes     = map[string]bool{MoveTypePurchase: true, MoveTypeUsage: true, MoveTypeAdjustment: true}
)

// PenRef = {id, name, code}; BlockRef dengan bentuk sama.
type PenRef struct{ ID, Name, Code string }

// BlockRef = {id, name, code}.
type BlockRef = PenRef

// UserRef = {id, name}.
type UserRef struct{ ID, Name string }

// ItemRef = {id, name, unit}.
type ItemRef struct{ ID, Name, Unit string }

var bulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// dateOnly memotong waktu ke tanggal kalender (zona t).
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// fillState menurut kontrak §3 (urutan uji: empty → full → almost_full → filled).
func fillState(population, capacity int) string {
	switch {
	case population <= 0:
		return FillEmpty
	case population >= capacity:
		return FillFull
	case population*100 >= UtilizationWarningPct*capacity:
		return FillAlmostFull
	default:
		return FillFilled
	}
}

func remaining(population, capacity int) int {
	if r := capacity - population; r > 0 {
		return r
	}
	return 0
}

// stockStatus menurut kontrak §3.
func stockStatus(onHand, min Qty) string {
	switch {
	case onHand <= 0:
		return StockOut
	case onHand < min:
		return StockLow
	default:
		return StockSafe
	}
}

// groupForKind memetakan jenis kategori stok ke kelompok biaya (kontrak §5.5.2 butir 3).
func groupForKind(kind string) string {
	switch kind {
	case KindFeed:
		return "feed"
	case KindMedicine, KindVitamin:
		return "medical"
	default:
		return "operational"
	}
}
