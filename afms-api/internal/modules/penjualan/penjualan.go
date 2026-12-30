// Package penjualan adalah modul Penjualan: customer, sales order, nota timbang, invoice, kwitansi, surat jalan,
// pembayaran, pengiriman, dan jasa (AFMS-501…521, P-02, P-11). Kontrak: docs/endpoints/05-penjualan.md.
//
// Inti aturan (semuanya dihitung SERVER, bilangan bulat):
//   - SUBMIT sales order membuat Nota Timbang + Invoice sekaligus dalam satu transaksi dan idempoten
//     (indeks unik parsial per SO di basis data; kirim ulang tidak menggandakan dokumen).
//   - kwitansi terbit saat pembayaran dicatat, satu per pembayaran (docs §3).
//   - total / sisa / terbilang dihitung server; status invoice dihitung dari pembayaran & jatuh tempo (overdue = turunan).
//   - pembayaran mengurangi sisa; kelebihan bayar dicatat (overpaid_amount), tidak memblokir.
//   - satu ternak / karkas hanya di satu SO aktif (indeks unik parsial sales_order_items).
//
// Susunan berkas mengikuti modul acuan expense: domain (penjualan.go, ports.go, calc.go) → service (svc_*.go) →
// penyimpanan (store_*.go) → HTTP (handler_*.go). Penyimpanan dites langsung ke PostgreSQL; port lintas domain dites
// dengan fake (fakes_test.go).
package penjualan

import (
	"time"
)

// Izin modul (docs §2).
const (
	PermCustomerView   = "customer.view"
	PermCustomerManage = "customer.manage"
	PermSalesView      = "sales.view"
	PermSalesManage    = "sales.manage"
	PermInvoiceView    = "invoice.view"
	PermPaymentView    = "payment.view"
	PermPaymentManage  = "payment.manage"
	PermShipmentView   = "shipment.view"
	PermShipmentManage = "shipment.manage"
	PermLivestockView  = "livestock.view"
)

// Status sales order.
const (
	SODraft      = "draft"
	SOProposed   = "proposed"
	SOProcessing = "processing"
	SOShipped    = "shipped"
	SOCompleted  = "completed"
	SOCancelled  = "cancelled"
)

// Jenis baris.
const (
	ItemLivestock     = "livestock"
	ItemProductWeight = "product_weight"
	ItemProductUnit   = "product_unit"
	ItemCarcass       = "carcass"
	ItemService       = "service"
	ItemCustom        = "custom"
)

// Status invoice.
const (
	InvUnpaid        = "unpaid"
	InvPartiallyPaid = "partially_paid"
	InvOverdue       = "overdue" // turunan
	InvPaid          = "paid"
	InvCancelled     = "cancelled"
)

// Status kwitansi (docs §3): ditetapkan hasil pembayarannya; RcUnpaid hanya pada kwitansi lama sebelum fix-receipts.
const (
	RcUnpaid      = "unpaid"
	RcDownPayment = "down_payment"
	RcPaid        = "paid"
	RcCancelled   = "cancelled"
)

// Status pengiriman.
const (
	ShNotDeparted = "not_departed"
	ShInTransit   = "in_transit"
	ShReceived    = "received"
	ShCompleted   = "completed"
	ShCancelled   = "cancelled"
)

// Status surat jalan.
const (
	DNIssued = "issued"
	DNVoid   = "void"
)

// Status nota timbang.
const (
	WNDraft     = "draft"
	WNCompleted = "completed"
	WNCancelled = "cancelled"
)

// Status & hasil pembayaran.
const (
	PayPosted = "posted"
	PayVoid   = "void"
)

var (
	customerTypes = map[string]bool{"retail": true, "reseller": true, "institution": true, "partner": true, "corporate": true, "other": true}
	priceBases    = map[string]bool{"per_kg": true, "per_head": true, "package": true}
	itemTypes     = map[string]bool{ItemLivestock: true, ItemProductWeight: true, ItemProductUnit: true, ItemCarcass: true, ItemService: true, ItemCustom: true}
	payMethods    = map[string]bool{"cash": true, "transfer": true, "qris": true, "giro": true, "other": true}
	dnTypes       = map[string]bool{"live_animal": true, "meat_product": true}
	soStatuses    = map[string]bool{SODraft: true, SOProposed: true, SOProcessing: true, SOShipped: true, SOCompleted: true, SOCancelled: true}
	invStatuses   = map[string]bool{InvUnpaid: true, InvPartiallyPaid: true, InvOverdue: true, InvPaid: true, InvCancelled: true}
)

// Customer adalah master customer.
type Customer struct {
	ID, FarmID, Name, Type                          string
	Company, Phone, WhatsApp, Email, TaxID, Address string // "" = null
	City, Note                                      string
	IsActive                                        bool
	TermDays                                        int
	Version                                         int
	CreatedAt, UpdatedAt                            time.Time
	ReceivableAmount                                int64 // hanya terisi pada daftar / detail
}

// CustomerStats adalah angka ringkasan detail customer.
type CustomerStats struct {
	TotalPurchaseAmount int64
	IssuedInvoiceCount  int
	TotalPaidAmount     int64
	ReceivableAmount    int64
	OverdueAmount       int64
	AverageOrderAmount  *int64
	LastPurchaseDate    *time.Time
}

// Fee adalah biaya tambahan (ongkir, chiller, …).
type Fee struct {
	Kind   string
	Amount int64
	Note   string
}

// SOItem adalah baris sales order.
type SOItem struct {
	ID, Type, Title, Subtitle                string
	LivestockID, Eartag                      string
	CategoryName, BreedName, PenName, Block  string
	StockID, ProductID, CarcassID, ServiceID string
	ServiceKind                              string // sementara (turunan dari master jasa) — bukan kolom
	Description                              string
	QtyMilli                                 int64
	Unit                                     string
	WeightG, LastWeightG                     *int64
	WeightOverridden                         bool
	PriceUnit                                string
	UnitPrice                                int64
	PriceSource                              string
	Subtotal                                 int64
	ExpiresOn                                *time.Time
}

// SalesOrder adalah header + baris + biaya.
type SalesOrder struct {
	ID, FarmID, Number, Status         string
	CustomerID, CustomerName           string
	CustomerActive                     bool
	OrderDate                          time.Time
	SaleType, PriceBasis               string
	BasePrice                          *int64
	CustomerPO, Note, SalesBatchNumber string
	Items                              []SOItem
	Fees                               []Fee
	SubtotalAmount, ExtraCostAmount    int64
	TotalAmount                        int64
	TotalQtyMilli                      int64
	QtyUnit                            string // "" = null
	TotalWeightG                       int64
	HasWeightOverride                  bool
	HasDocuments                       bool
	SubmittedAt, CancelledAt           *time.Time
	CreatedByID, CreatedByName         string
	CreatedAt, UpdatedAt               time.Time
	Version                            int
}

// DocLink adalah rujukan ringkas ke dokumen lain (nilai mentah dari basis data; DocRef dibentuk di handler
// menurut izin pembaca).
type DocLink struct {
	ID, Number, Status string
	Date               *time.Time
	Amount             int64 // total invoice / nominal kwitansi
	HeadCount          int
	WeightG            *int64
}

// DocFlow adalah rantai dokumen satu sales order (langkah "Alur Dokumen").
type DocFlow struct {
	WeighNote, Invoice, Receipt, DeliveryNote, Shipment *DocLink
	CompletionState                                     string
}

// WeighNote.
type WeighNote struct {
	ID, Number, Status             string
	CustomerID, CustomerName       string
	CustomerAddress                string
	Date                           time.Time
	SalesOrderID, SalesOrderNumber string
	SalesOrderStatus               string
	HeadCount                      int
	TotalWeightG                   *int64
	CustomerPO, CheckerName, Note  string
	CreatedByID, CreatedByName     string
	Lines                          []WeighLine
	Invoice, Receipt               *DocLink
}

// WeighLine adalah satu ekor pada nota.
type WeighLine struct {
	Seq          int
	Eartag       string
	LivestockID  string
	IsRegistered bool
	CategoryName string
	WeightG      int64
}

// InvoiceItem.
type InvoiceItem struct {
	ID, SalesOrderItemID                    string
	Seq                                     int
	ItemType, Title, Subtitle               string
	LivestockID, Eartag                     string
	CategoryName, BreedName, PenName, Block string
	StockID, ProductID, CarcassID           string
	QtyMilli                                int64
	Unit                                    string
	WeightG                                 *int64
	PriceUnit                               string
	UnitPrice, Subtotal                     int64
}

// Invoice.
type Invoice struct {
	ID, Number, Status, BaseStatus string // Status = efektif (overdue turunan), BaseStatus = tersimpan
	CustomerID, CustomerName       string
	CustomerActive                 bool
	SalesOrderID                   string
	WeighNoteID                    string
	InvoiceDate, DueDate           time.Time
	TermDays                       int
	CustomerPO                     string
	Subtotal, ExtraCost, Total     int64
	Paid, Overpaid                 int64
	AmountInWords                  string
	ShipDate                       *time.Time
	ShipAddress, SaleType          string
	IssuedAt                       time.Time
	CreatedByID, CreatedByName     string
	CancelledByID, CancelledByName string
	CancelledAt                    *time.Time
	CancelReason                   string
	Version                        int
	Items                          []InvoiceItem
	Fees                           []Fee
	Payments                       []PaymentLine
	SalesOrder, WeighNote, Receipt *DocLink
	DeliveryNote, Shipment         *DocLink
}

// Outstanding = max(0, total − terbayar).
func (i *Invoice) Outstanding() int64 {
	if o := i.Total - i.Paid; o > 0 {
		return o
	}
	return 0
}

// IsOverdue = sisa > 0, tidak batal, dan lewat jatuh tempo.
func (i *Invoice) IsOverdue() bool { return i.Status == InvOverdue }

// OverdueDays adalah jumlah hari lewat jatuh tempo (0 bila tidak telat).
func overdueDays(due, today time.Time) int {
	if !today.After(due) {
		return 0
	}
	return int(today.Sub(due).Hours() / 24)
}

// PaymentLine adalah pembayaran yang tertaut pada invoice/kwitansi.
type PaymentLine struct {
	ID, Number, Method, ReferenceNumber string
	PaymentDate                         time.Time
	Amount                              int64
	ReceiptID, ReceiptNumber            string
	ReceiptStatus                       string
}

// Receipt (kwitansi).
type Receipt struct {
	ID, Number, Status                 string
	PayerName                          string
	Date                               time.Time
	Amount                             int64
	Purpose, Kind                      string
	PrintCount                         int
	ReceiverID, ReceiverName           string
	PaymentID, PaymentNumber           string // pembayaran penerbit; kosong = kwitansi lama (05 §3)
	PaymentStatus                      string
	AmountInWords                      string // terbilang nominal kwitansi (disimpan saat terbit)
	InvoiceID, InvoiceNumber           string
	InvoiceStatus                      string
	InvoiceTotal, InvoiceExtraShipping int64
	InvoicePaid                        int64
	DueDate                            time.Time
	SalesOrderID, SalesOrderNumber     string
	SalesOrderStatus                   string
	Payments                           []PaymentLine
}

// DeliveryItem adalah baris surat jalan.
type DeliveryItem struct {
	ID, InvoiceItemID                          string
	Seq                                        int
	SourceType, Title, Subtitle                string
	LivestockID, StockID, ProductID, CarcassID string
	QtyMilli                                   int64
	Unit                                       string
	WeightG                                    int64
	Note                                       string
}

// DeliveryNote (surat jalan).
type DeliveryNote struct {
	ID, Number, Status, Type                   string
	CustomerID, CustomerName                   string
	Date                                       time.Time
	Destination, DestinationCity               string
	Purpose, OriginUnit, DestinationUnit       string
	Vehicle, PlateNumber, DriverName, Note     string
	VoidReason                                 string
	InvoiceID, InvoiceNumber, InvoiceStatus    string
	SalesOrderID, SalesOrderNumber             string
	SalesOrderStatus                           string
	ShipmentID, ShipmentNumber, ShipmentStatus string
	DepartedAt, ReceivedAt                     *time.Time
	CreatedByID, CreatedByName                 string
	LineCount                                  int
	TotalQtyMilli, TotalWeightG                int64
	Version                                    int
	Items                                      []DeliveryItem
}

// Payment (pembayaran).
type Payment struct {
	ID, Number, Status                      string
	CustomerID, CustomerName                string
	PaymentDate                             time.Time
	Method, BankAccount, ReferenceNumber    string
	Note                                    string
	Amount                                  int64
	ProofUploadID                           string
	Outcome                                 string
	Overpaid                                int64
	ReceivedByID, ReceivedByName            string
	VoidReason                              string
	VoidedAt                                *time.Time
	VoidedByID, VoidedByName                string
	InvoiceID, InvoiceNumber, InvoiceStatus string
	InvoiceTotal, InvoicePaid               int64
	Receipt                                 *DocLink
}

// ShipmentItem adalah satu baris pengiriman (dari baris surat jalan).
type ShipmentItem struct {
	ID, Title, Subtitle, Unit string
	Seq                       int
	ShippedQtyMilli           int64
	ShippedWeightG            int64
	ReceivedQtyMilli          *int64
	ReceivedWeightG           *int64
}

// Shipment (pengiriman).
type Shipment struct {
	ID, Number, Status                      string
	DeliveryNoteID, DeliveryNoteNumber      string
	DeliveryNoteStatus                      string
	Type                                    string
	CustomerName                            string
	Date                                    time.Time
	Destination, DestinationCity            string
	DriverName, Vehicle, PlateNumber        string
	ShippedQtyMilli, ShippedWeightG         int64
	ReceivedQtyMilli, ReceivedWeightG       *int64
	QtyDiffMilli, WeightDiffG               *int64
	HasVariance                             bool
	VarianceNumber                          string
	Items                                   []ShipmentItem
	InvoiceID, InvoiceNumber, InvoiceStatus string
	SalesOrderID, SalesOrderNumber          string
	SalesOrderStatus                        string
	DepartedAt, ReceivedAt                  *time.Time
	RecipientName, ReceiveNote, Note        string
	CreatedByID, CreatedByName              string
	ReceiveMode                             string
}

// ServiceCatalogItem adalah master jasa.
type ServiceCatalogItem struct {
	ID, Kind, Name, Unit string
	DefaultPrice         int64
}

// ServiceOrderLine adalah baris jasa pada daftar AFMS-521.
type ServiceOrderLine struct {
	SalesOrderID, SalesOrderNumber, SalesOrderStatus string
	CustomerName                                     string
	OrderDate                                        time.Time
	Kind, ServiceName                                string
	QtyMilli                                         int64
	Unit                                             string
	UnitPrice, Subtotal                              int64
	Invoice                                          *DocLink
}
