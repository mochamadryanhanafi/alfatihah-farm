// Package mitra adalah orkestrator TULIS lintas domain untuk Mitra (Web §10.1; docs/endpoints/07-web-admin.md §6.14):
// tambah/ubah mitra, kontrak (+ keterkaitan ternak), klaim, dan settlement (buku besar kewajiban mitra).
// Bacaan mitra (daftar, detail, ternak, kontrak, ledger) tetap milik paket keuangan; paket ini hanya
// MEMANGGIL keuangan (GetPartner, PostLedger) dan membaca tabel domain lain (livestock, invoice_items, expenses)
// untuk validasi dan perhitungan settlement. Tidak ada SQL tulis ke tabel domain lain.
package mitra

import (
	"encoding/json"
	"time"
)

// Izin (diperiksa router dari indeks rute; finance.view tambahan diperiksa di service).
const (
	PermPartnerView      = "partner.view"
	PermPartnerManage    = "partner.manage"
	PermSettlementView   = "settlement.view"
	PermSettlementManage = "settlement.manage"
	PermFinanceView      = "finance.view"
)

// Enum.
const (
	SchemeProfitSharing = "profit_sharing"
	SchemeCustody       = "custody"

	PartnerActive  = "active"
	PartnerSettled = "settled"

	ContractActive    = "active"
	ContractCompleted = "completed"

	ClaimMortality = "mortality"
	ClaimCost      = "cost"
	ClaimOther     = "other"

	ClaimOpen     = "open"
	ClaimApproved = "approved"
	ClaimRejected = "rejected"

	DirIncrease = "increase"
	DirDecrease = "decrease"

	SettlementDraft     = "draft"
	SettlementApproved  = "approved"
	SettlementPaid      = "paid"
	SettlementCancelled = "cancelled"

	LineProfitShare    = "profit_share"
	LineCostDeduction  = "cost_deduction"
	LineClaim          = "claim"
	LineManual         = "manual"
	MethodTransfer     = "transfer"
	MethodCash         = "cash"
	DecisionApprove    = "approve"
	DecisionReject     = "reject"
	maxMoney           = int64(1_000_000_000_000) // batas wajar satu nominal (Rp 1 triliun)
	maxLivestockIDs    = 500
	maxManualLines     = 100
	msgSettlementState = "Status settlement sudah berubah. Muat ulang untuk melihat keadaan terbaru."
)

// Opt adalah field JSON opsional yang membedakan "tidak dikirim" (Set=false), "null" (Null=true), dan nilai.
type Opt[T any] struct {
	Set  bool
	Null bool
	Val  T
}

// UnmarshalJSON dipanggil encoding/json hanya bila kuncinya ada (termasuk bernilai null).
func (o *Opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Val)
}

// Present: dikirim dan bukan null.
func (o Opt[T]) Present() bool { return o.Set && !o.Null }

// BankAccount adalah rekening mitra (hanya partner.manage yang boleh melihat/mengisi).
type BankAccount struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

// PartnerBody adalah badan POST/PATCH /v1/partners. Version hanya dipakai PATCH.
type PartnerBody struct {
	Version     *int             `json:"version"`
	Name        Opt[string]      `json:"name"`
	Scheme      Opt[string]      `json:"scheme"`
	PicName     Opt[string]      `json:"pic_name"`
	Phone       Opt[string]      `json:"phone"`
	Email       Opt[string]      `json:"email"`
	Address     Opt[string]      `json:"address"`
	Notes       Opt[string]      `json:"notes"`
	BankAccount Opt[BankAccount] `json:"bank_account"`
}

// PartnerExtra adalah kolom mitra di luar bacaan keuangan.
type PartnerExtra struct {
	Code, Phone, Email, Address, Notes string
	Bank                               *BankAccount
	Version                            int
}

// ContractBody adalah badan POST /contracts.
type ContractBody struct {
	Scheme       Opt[string]     `json:"scheme"`
	ShareRatio   Opt[ShareRatio] `json:"share_ratio"`
	StartDate    Opt[string]     `json:"start_date"`
	EndDate      Opt[string]     `json:"end_date"`
	LivestockIDs []string        `json:"livestock_ids"`
	Note         Opt[string]     `json:"note"`
}

// ShareRatio adalah rasio bagi hasil {first, second}.
type ShareRatio struct {
	First  *int `json:"first"`
	Second *int `json:"second"`
}

// ContractPatch adalah badan PATCH /contracts/{contract_id}.
type ContractPatch struct {
	Version      *int            `json:"version"`
	EndDate      Opt[string]     `json:"end_date"`
	Note         Opt[string]     `json:"note"`
	ShareRatio   Opt[ShareRatio] `json:"share_ratio"`
	AddLivestock []string        `json:"add_livestock_ids"`
	DelLivestock []string        `json:"remove_livestock_ids"`
}

// CompleteBody adalah badan POST /contracts/{id}/complete.
type CompleteBody struct {
	Version *int        `json:"version"`
	Note    Opt[string] `json:"note"`
}

// ContractView adalah PartnerContract (06 §4.4) + note, version.
type ContractView struct {
	ID, Number, Status, Scheme string
	ShareFirst, ShareSecond    *int
	StartDate, EndDate         time.Time
	Note                       string
	Version                    int
	LivestockCount             int
	ActiveLivestockCount       int
	PenNames                   []string
}

// ClaimBody adalah badan POST/PATCH /claims. Version hanya dipakai PATCH.
type ClaimBody struct {
	Version     *int        `json:"version"`
	Kind        Opt[string] `json:"kind"`
	Direction   Opt[string] `json:"direction"`
	Amount      Opt[int64]  `json:"amount"`
	Date        Opt[string] `json:"date"`
	Description Opt[string] `json:"description"`
	LivestockID Opt[string] `json:"livestock_id"`
	ContractID  Opt[string] `json:"contract_id"`
}

// ResolveBody adalah badan POST /claims/{id}/resolve.
type ResolveBody struct {
	Decision string  `json:"decision"`
	Note     *string `json:"note"`
	Version  *int    `json:"version"`
}

// ClaimView adalah PartnerClaim (07 §6.14.3).
type ClaimView struct {
	ID, Number, Kind, Status, Direction string
	Amount                              int64
	Date                                time.Time
	Description                         string
	LivestockID, Eartag                 string
	ContractID, ContractNumber          string
	DecidedByID, DecidedByName          string
	DecidedAt                           *time.Time
	DecisionNote                        string
	Version                             int
}

// ClaimFilter adalah saringan daftar klaim.
type ClaimFilter struct {
	Status, Kind string
	Limit        int
	After        ClaimCursor
}

// ClaimCursor: urutan -date lalu -id.
type ClaimCursor struct {
	Date string `json:"d,omitempty"`
	ID   string `json:"i,omitempty"`
}

// ClaimSummary mencakup seluruh klaim mitra (tidak mengikuti saringan).
type ClaimSummary struct {
	OpenCount  int
	OpenAmount int64
}

// ManualLine adalah baris settlement manual dari klien.
type ManualLine struct {
	Description string `json:"description"`
	Amount      *int64 `json:"amount"`
}

// SettlementBody adalah badan preview/POST settlement.
type SettlementBody struct {
	ContractID  string       `json:"contract_id"`
	PeriodFrom  string       `json:"period_from"`
	PeriodTo    string       `json:"period_to"`
	ManualLines []ManualLine `json:"manual_lines"`
	Note        *string      `json:"note"`
}

// SettlementLine adalah satu baris settlement.
type SettlementLine struct {
	Kind        string
	Description string
	Amount      int64
	ClaimID     string // hanya kind=claim
}

// Warning adalah peringatan preview.
type Warning struct{ Code, Message string }

// Preview adalah hasil PreviewSettlement.
type Preview struct {
	Lines    []SettlementLine
	Net      int64
	Warnings []Warning
}

// ActionBody dipakai approve (hanya version).
type ActionBody struct {
	Version *int `json:"version"`
}

// CancelBody dipakai cancel settlement (§5.1).
type CancelBody struct {
	Reason  string `json:"reason"`
	Version *int   `json:"version"`
}

// PayBody adalah badan POST .../pay.
type PayBody struct {
	Version         *int    `json:"version"`
	PaymentDate     *string `json:"payment_date"`
	Amount          *int64  `json:"amount"`
	Method          string  `json:"method"`
	ReferenceNumber *string `json:"reference_number"`
	Note            *string `json:"note"`
}

// PaymentView adalah satu pembayaran settlement.
type PaymentView struct {
	ID, Method, ReferenceNumber, Note string
	Date                              time.Time
	Amount                            int64
	PaidByID, PaidByName              string
}

// SettlementView adalah Settlement (07 §6.14.4).
type SettlementView struct {
	ID, Number, Status             string
	ContractID, ContractNumber     string
	PeriodFrom, PeriodTo           time.Time
	Lines                          []SettlementLine
	Net, Paid                      int64
	Note                           string
	Payments                       []PaymentView
	ApprovedAt                     *time.Time
	ApprovedByID, ApprovedByName   string
	CancelledAt                    *time.Time
	CancelledByID, CancelledByName string
	CancelReason                   string
	CreatedByID, CreatedByName     string
	CreatedAt                      time.Time
	Version                        int
}

// Outstanding = max(net, 0) − paid.
func (s *SettlementView) Outstanding() int64 {
	o := s.Net
	if o < 0 {
		o = 0
	}
	return o - s.Paid
}

// SettlementFilter adalah saringan daftar settlement.
type SettlementFilter struct {
	Status, ContractID string
	Limit              int
	After              SettlementCursor
}

// SettlementCursor: urutan -created_at lalu -id.
type SettlementCursor struct {
	At string `json:"a,omitempty"`
	ID string `json:"i,omitempty"`
}
