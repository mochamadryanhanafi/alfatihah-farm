package penjualan

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// ItemInput adalah satu baris di body sales order. Field yang bukan milik jenisnya diabaikan.
type ItemInput struct {
	Type               string
	UnitPrice          *int64
	LivestockID        string
	TransactionWeightG *int64
	StockID            string
	WeightG            *int64
	ProductID          string
	Qty                string // desimal; "" = tidak dikirim
	CarcassID          string
	ServiceID          string
	Description        *string
	Unit               *string
}

// ExtraCostsInput adalah biaya tambahan (§5.2 extra_costs).
type ExtraCostsInput struct {
	Shipping, Chiller, Driver, DriverOvertime, Other *int64
	ShippingNote, OtherNote                          *string
}

// resolveCtx membawa konteks penyelesaian baris.
type resolveCtx struct {
	farmID     string
	excludeSO  string
	priceBasis string
	basePrice  *int64
	lock       bool // kunci stok (submit)
	strict     bool // submit: pesan galat gaya "tidak tersedia"
	today      time.Time

	inactiveService bool // terima jasa nonaktif (submit SO yang sudah diajukan)
}

const (
	msgLivestockNotFound = "Ternak tidak ditemukan."
	msgPriceMissing      = "Harga belum tersedia. Isi harga baris ini."
	msgLivestockLocked   = "Ternak sudah ada di sales order lain."
	msgCarcassLocked     = "Karkas sudah ada di sales order lain."
)

// validateItemShape memeriksa bentuk satu baris (tanpa data lain). Semua galat dikumpulkan.
func validateItemShape(i int, it ItemInput, v *apperr.Validation) {
	if !itemTypes[it.Type] {
		v.Add(itemField(i, "type"), apperr.FieldInvalid, "Jenis item tidak dikenal.")
		return
	}
	if it.UnitPrice != nil && *it.UnitPrice <= 0 {
		v.Add(itemField(i, "unit_price"), apperr.FieldTooSmall, "Harga harus lebih dari 0.")
	} else if it.UnitPrice != nil && *it.UnitPrice > maxUnitPrice {
		v.Add(itemField(i, "unit_price"), apperr.FieldTooLarge, "Harga terlalu besar.")
	}
	qtyOK := func() (int64, bool) {
		m, ok := ParseQty(it.Qty)
		if !ok || m > maxQtyMilli {
			v.Add(itemField(i, "qty"), apperr.FieldTooSmall, "Jumlah harus lebih dari 0.")
			return 0, false
		}
		return m, true
	}
	switch it.Type {
	case ItemLivestock:
		if !validUUID(it.LivestockID) {
			v.Add(itemField(i, "livestock_id"), apperr.FieldRequired, msgLivestockNotFound)
		}
		if it.TransactionWeightG != nil && (*it.TransactionWeightG <= 0) {
			v.Add(itemField(i, "transaction_weight_g"), apperr.FieldRequired, "Bobot transaksi wajib diisi dan lebih dari 0.")
		}
	case ItemProductWeight:
		if !validUUID(it.StockID) {
			v.Add(itemField(i, "stock_id"), apperr.FieldRequired, "Stok produk tidak ditemukan.")
		}
		if it.WeightG == nil || *it.WeightG <= 0 {
			v.Add(itemField(i, "weight_g"), apperr.FieldRequired, "Berat wajib diisi dan lebih dari 0.")
		} else if *it.WeightG > maxWeightG {
			v.Add(itemField(i, "weight_g"), apperr.FieldTooLarge, "Berat terlalu besar.")
		}
	case ItemProductUnit:
		if !validUUID(it.ProductID) {
			v.Add(itemField(i, "product_id"), apperr.FieldRequired, "Produk tidak ditemukan.")
		}
		if m, ok := qtyOK(); ok && m%1000 != 0 {
			v.Add(itemField(i, "qty"), apperr.FieldInvalid, "Jumlah harus lebih dari 0.")
		}
	case ItemCarcass:
		if !validUUID(it.CarcassID) {
			v.Add(itemField(i, "carcass_id"), apperr.FieldRequired, "Karkas tidak ditemukan.")
		}
	case ItemService:
		if !validUUID(it.ServiceID) {
			v.Add(itemField(i, "service_id"), apperr.FieldRequired, "Jasa tidak ditemukan.")
		}
		qtyOK()
	case ItemCustom:
		d := ""
		if it.Description != nil {
			d = strings.TrimSpace(*it.Description)
		}
		switch n := len([]rune(d)); {
		case n == 0:
			v.Add(itemField(i, "description"), apperr.FieldRequired, "Deskripsi wajib diisi.")
		case n > 80:
			v.Add(itemField(i, "description"), apperr.FieldTooLong, "Deskripsi terlalu panjang.")
		}
		qtyOK()
		if it.Unit != nil {
			if n := len([]rune(strings.TrimSpace(*it.Unit))); n > 20 {
				v.Add(itemField(i, "unit"), apperr.FieldTooLong, "Satuan terlalu panjang.")
			}
		}
		if it.UnitPrice == nil {
			v.Add(itemField(i, "unit_price"), apperr.FieldRequired, "Harga wajib diisi dan lebih dari 0.")
		}
	}
}

// pickPrice: harga baris → harga induk (bila berlaku) → harga bawaan.
func pickPrice(unit, base, def *int64, useBase bool) (int64, string, bool) {
	switch {
	case unit != nil:
		return *unit, "item", true
	case useBase && base != nil:
		return *base, "header", true
	case def != nil && *def > 0:
		return *def, "default", true
	}
	return 0, "", false
}

func livestockPriceUnit(basis string) string {
	switch basis {
	case "per_head":
		return "ekor"
	case "package":
		return "paket"
	}
	return "kg"
}

func livestockSubtitle(info *LivestockInfo) string {
	parts := []string{}
	for _, p := range []string{info.CategoryName, info.BreedName, info.PenName} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " · ")
}

// resolveItems mengubah input baris menjadi baris sales order terselesaikan (harga, subtotal, cuplikan).
// Urutan: bentuk (semua galat sekaligus) → per baris: galat bisnis tunggal langsung dikembalikan, galat gaya validasi
// (harga kosong, duplikat) dikumpulkan.
func (s *Service) resolveItems(ctx context.Context, rc *resolveCtx, in []ItemInput) ([]SOItem, []Warning, error) {
	var v apperr.Validation
	if len(in) > 200 {
		v.Add("items", apperr.FieldTooLarge, "Maksimal 200 item.")
	}
	for i, it := range in {
		validateItemShape(i, it, &v)
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}

	// Kunci SO lain: satu kueri untuk semua ternak / karkas.
	var lsIDs, ccIDs []string
	for _, it := range in {
		switch it.Type {
		case ItemLivestock:
			lsIDs = append(lsIDs, it.LivestockID)
		case ItemCarcass:
			ccIDs = append(ccIDs, it.CarcassID)
		}
	}
	lsLocked, err := s.st.lockedBy(ctx, rc.farmID, "livestock_id", lsIDs, rc.excludeSO)
	if err != nil {
		return nil, nil, internalErr(err)
	}
	ccLocked, err := s.st.lockedBy(ctx, rc.farmID, "carcass_id", ccIDs, rc.excludeSO)
	if err != nil {
		return nil, nil, internalErr(err)
	}

	var (
		out      = make([]SOItem, 0, len(in))
		warnings []Warning
		usedLS   = map[string]bool{}
		usedCC   = map[string]bool{}
		usedStk  = map[string]bool{}
		unitQty  = map[string]int64{}
	)
	for i, it := range in {
		var res SOItem
		res.Type = it.Type
		switch it.Type {
		case ItemLivestock:
			info, err := s.ports.Livestock.Get(ctx, rc.farmID, it.LivestockID, rc.priceBasis)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if info == nil || !info.Sellable {
				if rc.strict {
					v.Add(itemField(i, "livestock_id"), apperr.FieldNotAllowed, msgLivestockNotFound)
					continue
				}
				return nil, nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "livestock_id"), apperr.FieldNotFound, msgLivestockNotFound)
			}
			if usedLS[it.LivestockID] || lsLocked[it.LivestockID] {
				v.Add(itemField(i, "livestock_id"), apperr.FieldDuplicate, msgLivestockLocked)
				continue
			}
			usedLS[it.LivestockID] = true
			weight := int64(0)
			switch {
			case it.TransactionWeightG != nil:
				weight = *it.TransactionWeightG
				if weight > maxWeightG {
					return nil, nil, fieldErr(apperr.CodeOutOfRange, itemField(i, "transaction_weight_g"), apperr.FieldOutOfRange, "Bobot di luar batas wajar. Periksa kembali angka timbangan.")
				}
				if cerr := s.ports.Livestock.CheckWeight(ctx, rc.farmID, it.LivestockID, weight); cerr != nil {
					var we *WeightRangeError
					if errors.As(cerr, &we) {
						return nil, nil, fieldErr(apperr.CodeOutOfRange, itemField(i, "transaction_weight_g"), apperr.FieldOutOfRange, we.Message)
					}
					return nil, nil, internalErr(cerr)
				}
			case info.LastWeightG != nil && *info.LastWeightG > 0:
				weight = *info.LastWeightG
			default:
				v.Add(itemField(i, "transaction_weight_g"), apperr.FieldRequired, "Bobot transaksi wajib diisi dan lebih dari 0.")
				continue
			}
			price, src, ok := pickPrice(it.UnitPrice, rc.basePrice, info.DefaultPrice, true)
			if !ok {
				v.Add(itemField(i, "unit_price"), apperr.FieldRequired, msgPriceMissing)
				continue
			}
			res.Title, res.Subtitle = info.Eartag, livestockSubtitle(info)
			res.LivestockID, res.Eartag = info.ID, info.Eartag
			res.CategoryName, res.BreedName, res.PenName, res.Block = info.CategoryName, info.BreedName, info.PenName, info.BlockCode
			res.QtyMilli, res.Unit = 1000, "ekor"
			res.WeightG = &weight
			res.LastWeightG = info.LastWeightG
			res.WeightOverridden = info.LastWeightG != nil && *info.LastWeightG != weight
			res.PriceUnit = livestockPriceUnit(rc.priceBasis)
			res.UnitPrice, res.PriceSource = price, src
			if rc.priceBasis == "per_kg" || rc.priceBasis == "" {
				res.Subtotal = byWeight(weight, price)
			} else {
				res.Subtotal = price
			}
			if res.WeightOverridden {
				warnings = append(warnings, Warning{Code: "weight_overridden",
					Message: fmt.Sprintf("Bobot terakhir %s kg · berbeda, dicatat sebagai Timbang Jual", kgText(*info.LastWeightG))})
			}

		case ItemProductWeight:
			st, err := s.ports.Products.WeightStock(ctx, rc.farmID, it.StockID, rc.lock)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if st == nil || (st.ExpiresOn != nil && civil(*st.ExpiresOn).Before(rc.today)) {
				if rc.strict {
					v.Add(itemField(i, "stock_id"), apperr.FieldNotAllowed, "Stok produk tidak ditemukan.")
					continue
				}
				return nil, nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "stock_id"), apperr.FieldNotFound, "Stok produk tidak ditemukan.")
			}
			if usedStk[it.StockID] {
				v.Add(itemField(i, "stock_id"), apperr.FieldDuplicate, "Stok produk sudah dipilih.")
				continue
			}
			usedStk[it.StockID] = true
			reserved, err := s.st.reservedWeightG(ctx, rc.farmID, it.StockID, rc.excludeSO)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if *it.WeightG > st.PhysicalWeightG-reserved {
				if rc.strict {
					return nil, nil, apperr.Unprocessable(apperr.CodeInsufficientStock, fmt.Sprintf("Stok tidak cukup untuk %s.", st.Name))
				}
				return nil, nil, fieldErr(apperr.CodeInsufficientStock, itemField(i, "weight_g"), apperr.FieldTooLarge, "Berat melebihi stok tersedia.")
			}
			price, src, ok := pickPrice(it.UnitPrice, rc.basePrice, st.DefaultPrice, true)
			if !ok {
				v.Add(itemField(i, "unit_price"), apperr.FieldRequired, msgPriceMissing)
				continue
			}
			w := *it.WeightG
			res.Title = st.Name
			res.Subtitle = joinNonEmpty(" · ", prefixIf("No. ", st.StockNumber), st.Location)
			res.StockID, res.ProductID = st.StockID, st.ProductID
			res.QtyMilli, res.Unit = 1000, "pcs"
			res.WeightG = &w
			res.PriceUnit, res.UnitPrice, res.PriceSource = "kg", price, src
			res.Subtotal = byWeight(w, price)
			res.ExpiresOn = civilPtr(st.ExpiresOn)

		case ItemProductUnit:
			qty, _ := ParseQty(it.Qty)
			pr, err := s.ports.Products.UnitProduct(ctx, rc.farmID, it.ProductID, rc.lock)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if pr == nil {
				if rc.strict {
					v.Add(itemField(i, "product_id"), apperr.FieldNotAllowed, "Produk tidak ditemukan.")
					continue
				}
				return nil, nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "product_id"), apperr.FieldNotFound, "Produk tidak ditemukan.")
			}
			reserved, err := s.st.reservedQtyMilli(ctx, rc.farmID, it.ProductID, rc.excludeSO)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			unitQty[it.ProductID] += qty
			if unitQty[it.ProductID] > pr.PhysicalQty*1000-reserved {
				if rc.strict {
					return nil, nil, apperr.Unprocessable(apperr.CodeInsufficientStock, fmt.Sprintf("Stok tidak cukup untuk %s.", pr.Name))
				}
				return nil, nil, fieldErr(apperr.CodeInsufficientStock, itemField(i, "qty"), apperr.FieldTooLarge, "Jumlah melebihi stok tersedia.")
			}
			price, src, ok := pickPrice(it.UnitPrice, nil, pr.DefaultPrice, false)
			if !ok {
				v.Add(itemField(i, "unit_price"), apperr.FieldRequired, msgPriceMissing)
				continue
			}
			res.Title, res.ProductID = pr.Name, pr.ProductID
			res.QtyMilli, res.Unit = qty, pr.Unit
			res.PriceUnit, res.UnitPrice, res.PriceSource = pr.Unit, price, src
			res.Subtotal = byQty(qty, price)

		case ItemCarcass:
			c, err := s.ports.Carcasses.Get(ctx, rc.farmID, it.CarcassID)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if c == nil || c.Sold || (c.Status != "fresh" && c.Status != "stored") {
				if rc.strict {
					v.Add(itemField(i, "carcass_id"), apperr.FieldNotAllowed, "Karkas tidak ditemukan.")
					continue
				}
				return nil, nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "carcass_id"), apperr.FieldNotFound, "Karkas tidak ditemukan.")
			}
			if usedCC[it.CarcassID] || ccLocked[it.CarcassID] {
				v.Add(itemField(i, "carcass_id"), apperr.FieldDuplicate, msgCarcassLocked)
				continue
			}
			usedCC[it.CarcassID] = true
			price, src, ok := pickPrice(it.UnitPrice, rc.basePrice, c.DefaultPrice, true)
			if !ok {
				v.Add(itemField(i, "unit_price"), apperr.FieldRequired, msgPriceMissing)
				continue
			}
			w := c.WeightG
			res.Title, res.Subtitle = c.Number, c.Eartag
			res.CarcassID, res.Eartag = c.ID, c.Eartag
			res.QtyMilli, res.Unit = 1000, "ekor"
			res.WeightG = &w
			res.PriceUnit, res.UnitPrice, res.PriceSource = "kg", price, src
			res.Subtotal = byWeight(w, price)

		case ItemService:
			qty, _ := ParseQty(it.Qty)
			sc, err := s.st.findService(ctx, rc.farmID, it.ServiceID, rc.inactiveService)
			if err != nil {
				return nil, nil, internalErr(err)
			}
			if sc == nil {
				return nil, nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "service_id"), apperr.FieldNotFound, "Jasa tidak ditemukan.")
			}
			def := sc.DefaultPrice
			price, src, ok := pickPrice(it.UnitPrice, nil, &def, false)
			if !ok {
				v.Add(itemField(i, "unit_price"), apperr.FieldRequired, msgPriceMissing)
				continue
			}
			res.Title, res.ServiceID, res.ServiceKind = sc.Name, sc.ID, sc.Kind
			res.QtyMilli, res.Unit = qty, sc.Unit
			res.PriceUnit, res.UnitPrice, res.PriceSource = sc.Unit, price, src
			res.Subtotal = byQty(qty, price)

		case ItemCustom:
			qty, _ := ParseQty(it.Qty)
			unit := "paket"
			if it.Unit != nil && strings.TrimSpace(*it.Unit) != "" {
				unit = strings.TrimSpace(*it.Unit)
			}
			desc := strings.TrimSpace(*it.Description)
			res.Title, res.Description = desc, desc
			res.QtyMilli, res.Unit = qty, unit
			res.PriceUnit, res.UnitPrice, res.PriceSource = unit, *it.UnitPrice, "item"
			res.Subtotal = byQty(qty, *it.UnitPrice)
		}
		out = append(out, res)
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	return out, warnings, nil
}

func prefixIf(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

func joinNonEmpty(sep string, parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, sep)
}

// finalizeSO menghitung total, bobot, qty, satuan, dan (bila diminta) jenis penjualan dari baris + biaya.
func finalizeSO(so *SalesOrder, recomputeSaleType bool) {
	var sub, wsum, qty int64
	allEkor := len(so.Items) > 0
	override := false
	for _, it := range so.Items {
		sub += it.Subtotal
		qty += it.QtyMilli
		if it.WeightG != nil {
			wsum += *it.WeightG
		}
		if it.Unit != "ekor" {
			allEkor = false
		}
		if it.WeightOverridden {
			override = true
		}
	}
	var extra int64
	for _, f := range so.Fees {
		extra += f.Amount
	}
	so.SubtotalAmount, so.ExtraCostAmount, so.TotalAmount = sub, extra, sub+extra
	so.TotalWeightG, so.TotalQtyMilli, so.HasWeightOverride = wsum, qty, override
	so.QtyUnit = ""
	if allEkor {
		so.QtyUnit = "ekor"
	}
	if recomputeSaleType {
		so.SaleType = deriveSaleType(so.Items)
	}
}

// deriveSaleType (A-5): semua satu jenis → jenisnya, selain itu campuran.
func deriveSaleType(items []SOItem) string {
	if len(items) == 0 {
		return "mixed"
	}
	kind := func(it SOItem) string {
		switch it.Type {
		case ItemLivestock:
			return "live_animal"
		case ItemProductWeight:
			return "meat_cut"
		case ItemCarcass:
			return "carcass"
		case ItemService:
			if it.ServiceKind == "aqiqah" {
				return "aqiqah_service"
			}
			if it.ServiceKind == "fertilizer" {
				return "fertilizer"
			}
		}
		return "mixed"
	}
	first := kind(items[0])
	for _, it := range items[1:] {
		if kind(it) != first {
			return "mixed"
		}
	}
	return first
}

// buildFees memvalidasi dan membentuk biaya tambahan (hanya > 0, urutan enum).
func buildFees(in *ExtraCostsInput, v *apperr.Validation) []Fee {
	if in == nil {
		return nil
	}
	var fees []Fee
	add := func(kind, field string, amt *int64, note *string, noteField string) {
		var a int64
		if amt != nil {
			a = *amt
		}
		if a < 0 {
			v.Add("extra_costs."+field, apperr.FieldTooSmall, "Biaya tidak boleh kurang dari 0.")
			return
		}
		if a > maxUnitPrice*10 {
			v.Add("extra_costs."+field, apperr.FieldTooLarge, "Biaya terlalu besar.")
			return
		}
		n := ""
		if note != nil {
			n = strings.TrimSpace(*note)
			if len([]rune(n)) > 120 {
				v.Add("extra_costs."+noteField, apperr.FieldTooLong, "Keterangan terlalu panjang.")
				return
			}
		}
		if a > 0 {
			fees = append(fees, Fee{Kind: kind, Amount: a, Note: n})
		}
	}
	add("shipping", "shipping_amount", in.Shipping, in.ShippingNote, "shipping_note")
	add("chiller", "chiller_amount", in.Chiller, nil, "")
	add("driver", "driver_amount", in.Driver, nil, "")
	add("driver_overtime", "driver_overtime_amount", in.DriverOvertime, nil, "")
	add("other", "other_amount", in.Other, in.OtherNote, "other_note")
	return fees
}

var _ = auth.Principal{}
