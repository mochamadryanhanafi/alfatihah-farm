package gudang

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Inventory adalah API paket untuk modul Penjualan (dipasang lewat adaptor di internal/app): cek, reservasi,
// konsumsi, dan pengembalian stok produk serta penandaan karkas terkirim. Semua metode ikut transaksi pemanggil
// (ctx dibawa apa adanya), berlingkup farm, dan mengunci baris stok (SELECT … FOR UPDATE) sebelum memeriksa saldo —
// saldo stok tidak pernah minus. Periode tertutup diperiksa pemanggil.
type Inventory struct{ s *Service }

// Inventory mengembalikan API paket untuk modul lain.
func (s *Service) Inventory() *Inventory { return &Inventory{s: s} }

// StockAvailability adalah keadaan stok untuk pemilih stok Sales Order.
type StockAvailability struct {
	StockID       string
	Number        string
	ProductTypeID string
	ProductName   string
	Unit          string
	Status        string // StockAvailable … StockOut
	WeightG       int64
	Qty           string
	ReservedG     int64
	ReservedQty   string
	AvailableG    int64 // WeightG − ReservedG (tidak minus)
	AvailableQty  string
	ExpiresOn     time.Time
	CostPerKg     *int64 // 💰 pemanggil wajib menghormati izin
}

func avail(ps *ProductStock) StockAvailability {
	a := StockAvailability{StockID: ps.ID, Number: ps.Number, ProductTypeID: ps.Type.ID, ProductName: ps.Type.Name, Unit: ps.Type.Unit,
		Status: StockStatus(ps), WeightG: ps.WeightG, Qty: ps.Qty, ReservedG: ps.ReservedG, ReservedQty: ps.ReservedQty,
		ExpiresOn: ps.ExpiresOn, CostPerKg: ps.CostPerKg}
	a.AvailableG = ps.WeightG - ps.ReservedG
	if a.AvailableG < 0 {
		a.AvailableG = 0
	}
	aq := centi(ps.Qty) - centi(ps.ReservedQty)
	if aq < 0 {
		aq = 0
	}
	a.AvailableQty = centiStr(aq)
	return a
}

// CheckStock mengembalikan keadaan stok; ErrNotFound (apperr 404) bila tidak ada di farm.
func (i *Inventory) CheckStock(ctx context.Context, farmID, stockID string) (*StockAvailability, error) {
	ps, err := i.s.st.GetStock(ctx, farmID, stockID, i.s.today(), false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if ps == nil {
		return nil, apperr.NotFound()
	}
	a := avail(ps)
	return &a, nil
}

// FEFOPicks mengembalikan stok jenis produk itu dalam urutan FEFO (kedaluwarsa terdekat dulu) yang masih tersedia
// (bukan habis/kedaluwarsa, sisa setelah reservasi > 0) — dasar saran pemilihan stok. Maksimal limit butir.
func (i *Inventory) FEFOPicks(ctx context.Context, farmID, productTypeID string, limit int) ([]StockAvailability, error) {
	items, _, err := i.s.st.ListStocks(ctx, StockFilter{FarmID: farmID, Today: i.s.today(), Condition: "in_stock", Sort: "fefo", ProductType: productTypeID, Limit: 200})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var out []StockAvailability
	for k := range items {
		a := avail(&items[k])
		if a.Status == StockExpired || a.AvailableG <= 0 {
			continue
		}
		out = append(out, a)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

// StockRef mengidentifikasi pemakai stok: (RefType, RefID), mis. ("sales_order", <uuid>).
type StockRef struct{ Type, ID, Number string }

func insufficient(msg string) error {
	return apperr.Unprocessable(apperr.CodeInsufficientStock, msg)
}

// Reserve memesan sebagian/seluruh stok untuk ref (idempoten per stok+ref: memanggil lagi MENGGANTI jumlahnya).
// Galat: apperr 404 (stok tidak ada), 422 insufficient_stock (sisa setelah reservasi lain < diminta), 409 state_conflict
// (stok kedaluwarsa).
func (i *Inventory) Reserve(ctx context.Context, farmID, stockID string, ref StockRef, qty string, weightG int64) error {
	if weightG < 0 || centi(qty) < 0 {
		return apperr.BadRequest("Jumlah reservasi tidak valid.")
	}
	ps, err := i.s.st.GetStock(ctx, farmID, stockID, i.s.today(), true)
	if err != nil {
		return apperr.Internal(err)
	}
	if ps == nil {
		return apperr.NotFound()
	}
	if ps.DaysToExpiry < 0 {
		return apperr.StateConflict("Stok sudah kedaluwarsa.")
	}
	otherG, otherQ, err := i.s.st.ReservedExcept(ctx, ps.ID, ref.Type, ref.ID)
	if err != nil {
		return apperr.Internal(err)
	}
	if weightG > ps.WeightG-otherG || centi(qty) > centi(ps.Qty)-centi(otherQ) {
		return insufficient("Stok tidak cukup untuk dipesan.")
	}
	if err := i.s.st.UpsertReservation(ctx, farmID, ps.ID, ref.Type, ref.ID, qty, weightG); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// Release melepas semua reservasi ref (atau hanya pada satu stok bila stockID tidak kosong). Tidak galat bila tidak ada.
func (i *Inventory) Release(ctx context.Context, farmID string, ref StockRef, stockID string) error {
	if err := i.s.st.DeleteReservations(ctx, farmID, ref.Type, ref.ID, stockID); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// ConsumeInput adalah pengeluaran stok karena pengiriman.
type ConsumeInput struct {
	FarmID, StockID string
	Ref             StockRef // reservasi milik ref pada stok ini dilepas
	Qty             string
	WeightG         int64
	At              time.Time
	ActorID         string
	ActorName       string
	Note            string
}

// Consume mengeluarkan stok (mutasi `shipment`, selisih negatif). Saldo diperiksa terhadap stok yang dikunci;
// bila habis seluruhnya dan karkas sumbernya `stored`, karkas ditandai `shipped`. 422 insufficient_stock bila kurang.
func (i *Inventory) Consume(ctx context.Context, in ConsumeInput) (movementID string, err error) {
	if in.WeightG <= 0 || centi(in.Qty) < 0 {
		return "", apperr.BadRequest("Jumlah pengeluaran tidak valid.")
	}
	ps, err := i.s.st.GetStock(ctx, in.FarmID, in.StockID, i.s.today(), true)
	if err != nil {
		return "", apperr.Internal(err)
	}
	if ps == nil {
		return "", apperr.NotFound()
	}
	otherG, otherQ, err := i.s.st.ReservedExcept(ctx, ps.ID, in.Ref.Type, in.Ref.ID)
	if err != nil {
		return "", apperr.Internal(err)
	}
	if in.WeightG > ps.WeightG-otherG || centi(in.Qty) > centi(ps.Qty)-centi(otherQ) {
		return "", insufficient("Stok tidak cukup untuk dikeluarkan.")
	}
	dq := centi(in.Qty)
	if in.WeightG == ps.WeightG { // habis → qty ikut nol
		dq = centi(ps.Qty)
	}
	balQty, balG, err := i.s.st.ChangeBalance(ctx, ps.ID, centiStr(-dq), -in.WeightG)
	if err != nil {
		if pe := db.PgError(err); pe != nil && pe.Code == db.CodeCheckViolation {
			return "", insufficient("Stok tidak cukup untuk dikeluarkan.")
		}
		return "", apperr.Internal(err)
	}
	if err := i.s.st.DeleteReservations(ctx, in.FarmID, in.Ref.Type, in.Ref.ID, ps.ID); err != nil {
		return "", apperr.Internal(err)
	}
	at := in.At
	if at.IsZero() {
		at = i.s.now()
	}
	locID := ""
	if ps.Location != nil {
		locID = ps.Location.ID
	}
	mid, err := i.s.st.InsertMovement(ctx, MovementInput{FarmID: in.FarmID, StockID: ps.ID, Type: MoveShipment, At: at, QtyDelta: centiStr(-dq), WeightDeltaG: -in.WeightG,
		BalanceQty: balQty, BalanceG: balG, FromLocationID: locID, ActorID: in.ActorID, ActorName: in.ActorName, Note: in.Note,
		RefType: in.Ref.Type, RefID: in.Ref.ID, RefNumber: in.Ref.Number})
	if err != nil {
		return "", apperr.Internal(err)
	}
	if balG == 0 {
		if err := i.s.st.MarkCarcassesFromStock(ctx, ps.ID, []string{CarcassStored, CarcassFresh}, CarcassShipped); err != nil {
			return "", apperr.Internal(err)
		}
	}
	return mid, nil
}

// ReturnInput adalah pengembalian stok (pengiriman dibatalkan / retur).
type ReturnInput struct {
	FarmID, StockID string
	Ref             StockRef
	Qty             string
	WeightG         int64
	At              time.Time
	ActorID         string
	ActorName       string
	Note            string
}

// Return menambah kembali stok (mutasi `shipment`, selisih positif; kartu stok menampilkannya sebagai pengembalian
// lewat catatan). Karkas yang sudah `shipped` tidak dikembalikan otomatis (koreksi dari web).
func (i *Inventory) Return(ctx context.Context, in ReturnInput) (movementID string, err error) {
	if in.WeightG <= 0 || centi(in.Qty) < 0 {
		return "", apperr.BadRequest("Jumlah pengembalian tidak valid.")
	}
	ps, err := i.s.st.GetStock(ctx, in.FarmID, in.StockID, i.s.today(), true)
	if err != nil {
		return "", apperr.Internal(err)
	}
	if ps == nil {
		return "", apperr.NotFound()
	}
	balQty, balG, err := i.s.st.ChangeBalance(ctx, ps.ID, centiStr(centi(in.Qty)), in.WeightG)
	if err != nil {
		return "", apperr.Internal(err)
	}
	at := in.At
	if at.IsZero() {
		at = i.s.now()
	}
	locID := ""
	if ps.Location != nil {
		locID = ps.Location.ID
	}
	note := in.Note
	if note == "" {
		note = "Pengembalian stok"
	}
	mid, err := i.s.st.InsertMovement(ctx, MovementInput{FarmID: in.FarmID, StockID: ps.ID, Type: MoveShipment, At: at, QtyDelta: centiStr(centi(in.Qty)), WeightDeltaG: in.WeightG,
		BalanceQty: balQty, BalanceG: balG, ToLocationID: locID, ActorID: in.ActorID, ActorName: in.ActorName, Note: note,
		RefType: in.Ref.Type, RefID: in.Ref.ID, RefNumber: in.Ref.Number})
	if err != nil {
		return "", apperr.Internal(err)
	}
	return mid, nil
}

// ShipCarcasses menandai karkas fresh/stored → shipped (pengiriman karkas utuh). 409 bila ada yang bukan fresh/stored,
// 404 bila ada yang tidak ada di farm.
func (i *Inventory) ShipCarcasses(ctx context.Context, farmID string, carcassIDs []string) error {
	for _, cid := range carcassIDs {
		c, err := i.s.st.GetCarcass(ctx, farmID, cid)
		if err != nil {
			return apperr.Internal(err)
		}
		if c == nil {
			return apperr.NotFound()
		}
		if c.Status != CarcassFresh && c.Status != CarcassStored {
			return apperr.StateConflict(fmt.Sprintf("Karkas %s tidak dapat dikirim (status %s).", c.Number, c.Status))
		}
		if err := i.s.st.SetCarcassStatus(ctx, cid, CarcassShipped, "", "", nil); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

var _ = httpx.FormatDate
