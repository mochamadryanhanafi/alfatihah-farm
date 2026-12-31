package app

// Dimiliki oleh agen integrasi "misc" (adapters-misc): adaptor port lintas domain untuk Produk/Karkas (Penjualan →
// Gudang), Pendapatan (Penjualan → Keuangan), Notifier dan Files (→ umum), Commitments/Settings ternak, port admincore
// (ABK, statistik, registri nomor), penomoran dokumen (hook platform/docseq → admincore.NextNumber), dan autentikasi
// token API (afms_pat_…).
//
// adaptMisc dipanggil SEBELUM registerAll membangun modul (urutan di wire.go: ternak → places → misc → exporters).
// Aturan pemasangan (agar adaptor agen lain dan uji lama tidak tertimpa):
//   - penjualanPorts: hanya field yang masih nil yang diisi (Products, Carcasses, Revenue, Notifier, Files); bila uji
//     memasang dunia fake penuh, seluruhnya dihormati.
//   - keuanganDeps: Products diganti hanya bila masih keuangan.NoPorts.
//   - ternakPorts: Settings/Files diisi bila nil; Commitments dan Notifier DIGABUNG (port semula + adaptor nyata).
//   - adminCore*: diisi hanya bila nil.
//
// Adaptor mengikuti transaksi permintaan (ctx → d.Q(ctx)), berlingkup farm_id, dan tidak menyunting berkas agen lain.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/modules/gudang"
	"afms-api/internal/modules/identity"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/modules/tim"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
	"afms-api/internal/platform/rbac"
)

// UploadFileHandler melayani GET /files/uploads/{farm}/{yyyy}/{mm}/{uploadID}?exp=…&sig=… (URL bertanda tangan ≤ 5 menit
// yang dihasilkan adaptor Files/URLSigner di bawah). BUKAN rute /v1: koordinator memasangnya di mux server pada
// "/files/uploads/" (lebih spesifik daripada AdminToolsFileHandler di "/files/"). Terisi oleh adaptMisc.
var UploadFileHandler http.Handler

// miscBuildDB adalah basis data aplikasi yang SEDANG dirakit (diisi adaptMisc; dibaca pembungkus penjualanPorts yang
// tidak menerima argumen DB). Pembungkus dipanggil tepat setelah adaptMisc di registerAll, jadi nilainya selalu milik
// aplikasi yang sedang dibangun — penting karena variabel port bersifat proses-global (uji merakit banyak App).
var miscBuildDB atomic.Pointer[db.DB]

func adaptMisc(w wireDeps) {
	d := w.DB
	miscBuildDB.Store(d)
	sig := miscSignerFromEnv()
	UploadFileHandler = miscUploadHandler(sig)

	// --- penomoran dokumen (hook docseq → admincore.NextNumber) ---
	docseq.SetFormatter(miscNumberFormatter)

	// --- penjualan ---
	prevPJ := penjualanPorts
	penjualanPorts = func() penjualan.Ports {
		var p penjualan.Ports
		if prevPJ != nil {
			p = prevPJ()
		}
		d := miscBuildDB.Load()
		if p.Products == nil {
			p.Products = miscProducts{d: d}
		}
		if p.Carcasses == nil {
			p.Carcasses = miscCarcasses{d: d}
		}
		if p.Revenue == nil {
			p.Revenue = miscRevenue{d: d}
		}
		if p.Notifier == nil {
			p.Notifier = miscPenjualanNotifier{d: d}
		}
		if p.Files == nil {
			p.Files = miscPenjualanFiles{d: d, sig: sig}
		}
		return p
	}

	// --- keuangan ---
	prevKU := keuanganDeps
	keuanganDeps = func(x *db.DB) keuangan.Deps {
		deps := prevKU(x)
		if deps.Products == nil {
			deps.Products = miscProductGroups{d: x}
		} else if _, noop := deps.Products.(keuangan.NoPorts); noop {
			deps.Products = miscProductGroups{d: x}
		}
		return deps
	}

	// --- ternak ---
	prevTK := ternakPorts
	ternakPorts = func(x *db.DB) ternak.Ports {
		p := prevTK(x)
		// Digabung, tetapi tidak dibungkus berulang bila pembungkus kita sudah ada (aplikasi sebelumnya dalam proses uji).
		if c, ok := p.Commitments.(miscCommitments); ok {
			p.Commitments = miscCommitments{prev: c.prev, d: x}
		} else {
			p.Commitments = miscCommitments{prev: p.Commitments, d: x}
		}
		p.Activities = ateActivities{d: x}
		if n, ok := p.Notifier.(miscTernakNotifier); ok {
			p.Notifier = miscTernakNotifier{prev: n.prev, d: x}
		} else {
			p.Notifier = miscTernakNotifier{prev: p.Notifier, d: x}
		}
		if p.Settings == nil {
			p.Settings = miscTernakSettings{d: x}
		}
		if p.Files == nil {
			p.Files = miscTernakFiles{sig: sig}
		}
		return p
	}

	// --- admincore: diisi bila nil ATAU adaptor kita sendiri (variabel proses-global; aplikasi baru = DB baru) ---
	switch adminCoreEmployees.(type) {
	case nil, miscEmployees:
		adminCoreEmployees = miscEmployees{d: d}
	}
	switch adminCoreStats.(type) {
	case nil, miscStats:
		adminCoreStats = miscStats{d: d}
	}
	switch adminCoreRegistry.(type) {
	case nil, miscRegistry:
		adminCoreRegistry = miscRegistry{d: d}
	}
	switch adminCoreSigner.(type) {
	case nil, miscURLSigner:
		adminCoreSigner = miscURLSigner{sig: sig}
	}
}

// ===============================================================================================
// Penomoran dokumen
// ===============================================================================================

// miscDocByPrefix memetakan awalan yang dipakai modul Penjualan saat memanggil docseq.Next ke jenis dokumen
// admincore (numbering_doc). Awalan lain (REV, BIAYA, MUTASI, …) tidak ditangani → perilaku bawaan.
var miscDocByPrefix = map[string]string{
	"SO": admincore.DocSalesOrder, "NT": admincore.DocWeighNote, "INV": admincore.DocInvoice,
	"KW": admincore.DocReceipt, "SJ": admincore.DocDeliveryNote,
}

func miscNumberFormatter(ctx context.Context, q db.Querier, farmID, prefix string, date time.Time) (string, bool, error) {
	doc, ok := miscDocByPrefix[prefix]
	if !ok {
		return "", false, nil
	}
	n, err := admincore.NextNumber(docseq.WithoutFormatter(ctx), q, farmID, doc, date)
	if err != nil {
		return "", true, err
	}
	return n, true, nil
}

// ===============================================================================================
// Pengaturan farm (pembaca bersama)
// ===============================================================================================

// FarmOperations adalah bagian `general.operations` pengaturan farm (admincore, tabel farm_settings). Nilai nol
// berarti "pakai bawaan modul pemakai".
type FarmOperations struct {
	MaxWeightG                       int64
	WeightChangeThresholdPercent     float64
	RequireTaskProof                 bool
	MortalityDefaultPricePerKgAmount *int64
}

// ReadFarmOperations membaca pengaturan operasional farm. Baris/kunci yang belum ada → FarmOperations nol.
func ReadFarmOperations(ctx context.Context, q db.Querier, farmID string) (FarmOperations, error) {
	var raw []byte
	err := q.QueryRow(ctx, `SELECT value FROM farm_settings WHERE farm_id = $1 AND key = 'general'`, farmID).Scan(&raw)
	if err != nil {
		if db.IsNoRows(err) {
			return FarmOperations{}, nil
		}
		return FarmOperations{}, err
	}
	var v struct {
		Operations struct {
			MaxWeightG         int64   `json:"max_weight_g"`
			WeightChangePct    float64 `json:"weight_change_threshold_percent"`
			RequireTaskProof   bool    `json:"require_task_proof"`
			MortalityDefaultKg *int64  `json:"mortality_default_price_per_kg_amount"`
		} `json:"operations"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return FarmOperations{}, fmt.Errorf("pengaturan farm rusak: %w", err)
	}
	return FarmOperations{MaxWeightG: v.Operations.MaxWeightG, WeightChangeThresholdPercent: v.Operations.WeightChangePct,
		RequireTaskProof: v.Operations.RequireTaskProof, MortalityDefaultPricePerKgAmount: v.Operations.MortalityDefaultKg}, nil
}

// TimFileURLs adalah adaptor tim.FileURLs (foto ABK / bukti tugas) untuk dipasang di wire_tim.go:
// tim.NewService(w.DB, places, TimFileURLs()). Modul tim tidak bisa dipasangi dari luar (NewService dipanggil di register).
func TimFileURLs() tim.FileURLs { return miscTimFiles{sig: miscSignerFromEnv()} }

// TimRequireProofPhoto membaca pengaturan "Wajib Foto Bukti Tugas" farm (padanan tim.Config.RequireProofPhoto).
func TimRequireProofPhoto(ctx context.Context, d *db.DB, farmID string) (bool, error) {
	op, err := ReadFarmOperations(ctx, d.Q(ctx), farmID)
	return op.RequireTaskProof, err
}

type miscTernakSettings struct{ d *db.DB }

// Config memetakan operations.max_weight_g / weight_change_threshold_percent ke ternak.Config; sisanya bawaan modul.
func (s miscTernakSettings) Config(ctx context.Context, farmID string) (ternak.Config, error) {
	cfg := ternak.DefaultConfig
	op, err := ReadFarmOperations(ctx, s.d.Q(ctx), farmID)
	if err != nil {
		return cfg, err
	}
	if op.MaxWeightG > 0 {
		cfg.MaxWeightG = op.MaxWeightG
	}
	if op.WeightChangeThresholdPercent > 0 {
		cfg.UnusualPercent = op.WeightChangeThresholdPercent
	}
	if op.MortalityDefaultPricePerKgAmount != nil && *op.MortalityDefaultPricePerKgAmount >= 0 {
		cfg.MortalityPricePerKg = *op.MortalityDefaultPricePerKgAmount
	}
	return cfg, nil
}

// ===============================================================================================
// Berkas: URL bertanda tangan (HMAC) + penyaji
// ===============================================================================================

type miscSigner struct{ key []byte }

var (
	miscKeyOnce sync.Once
	miscKey     []byte
)

// miscSignerFromEnv memakai AFMS_FILE_SIGNING_KEY; kosong → kunci acak per proses (tidak ada rahasia bawaan di repo).
func miscSignerFromEnv() miscSigner {
	miscKeyOnce.Do(func() {
		miscKey = []byte(os.Getenv("AFMS_FILE_SIGNING_KEY"))
		if len(miscKey) == 0 {
			miscKey = make([]byte, 32)
			if _, err := rand.Read(miscKey); err != nil {
				panic("app: crypto/rand gagal: " + err.Error())
			}
		}
	})
	return miscSigner{key: miscKey}
}

func (s miscSigner) mac(storageKey string, exp int64) string {
	m := hmac.New(sha256.New, s.key)
	fmt.Fprintf(m, "upload|%s|%d", storageKey, exp)
	return hex.EncodeToString(m.Sum(nil))
}

// URL membuat URL unduhan berumur ttl (dibatasi 5 menit) untuk satu berkas unggahan (kunci penyimpanan).
func (s miscSigner) URL(storageKey string, ttl time.Duration) string {
	if ttl <= 0 || ttl > 5*time.Minute {
		ttl = 5 * time.Minute
	}
	exp := time.Now().Add(ttl).Unix()
	q := url.Values{"exp": {strconv.FormatInt(exp, 10)}, "sig": {s.mac(storageKey, exp)}}
	return strings.TrimRight(os.Getenv("AFMS_PUBLIC_BASE_URL"), "/") + "/files/uploads/" + storageKey + "?" + q.Encode()
}

func (s miscSigner) valid(storageKey string, exp int64, sig string) bool {
	return time.Now().Unix() <= exp && hmac.Equal([]byte(sig), []byte(s.mac(storageKey, exp)))
}

func miscUploadHandler(s miscSigner) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, "/files/uploads/")
		parts := strings.Split(key, "/")
		exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
		if len(parts) != 4 || err != nil || !id.Valid(parts[0]) || !id.Valid(parts[3]) || !s.valid(key, exp, r.URL.Query().Get("sig")) {
			http.Error(w, "tautan tidak valid atau sudah kedaluwarsa", http.StatusForbidden)
			return
		}
		svc := umum.Default()
		if svc == nil {
			http.Error(w, "penyimpanan belum siap", http.StatusServiceUnavailable)
			return
		}
		up, rc, err := svc.OpenUpload(r.Context(), parts[0], parts[3])
		if err != nil {
			http.Error(w, "berkas tidak ditemukan", http.StatusNotFound)
			return
		}
		defer rc.Close()
		if up.StorageKey != key {
			http.Error(w, "tautan tidak valid", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", up.ContentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Length", strconv.FormatInt(up.Size, 10))
		if r.Method == http.MethodGet {
			_, _ = io.Copy(w, rc)
		}
	})
}

type miscPenjualanFiles struct {
	d   *db.DB
	sig miscSigner
}

// SignedURL: uploadID milik farm → URL bertanda tangan ≤ 5 menit; unggahan tak ada di farm → "" (tanpa galat).
func (f miscPenjualanFiles) SignedURL(ctx context.Context, farmID, uploadID string, ttl time.Duration) (string, error) {
	up, err := umum.GetUpload(ctx, f.d.Q(ctx), farmID, uploadID)
	if err != nil {
		if errors.Is(err, umum.ErrUploadNotFound) {
			return "", nil
		}
		return "", err
	}
	return f.sig.URL(up.StorageKey, ttl), nil
}

type miscTernakFiles struct{ sig miscSigner }

func (f miscTernakFiles) SignedURL(_ context.Context, storageKey string) (string, error) {
	if storageKey == "" {
		return "", nil
	}
	return f.sig.URL(storageKey, 5*time.Minute), nil
}

type miscTimFiles struct{ sig miscSigner }

func (f miscTimFiles) SignedURL(_ context.Context, _ string, storageKey string, ttl time.Duration) (string, error) {
	if storageKey == "" {
		return "", nil
	}
	return f.sig.URL(storageKey, ttl), nil
}

type miscURLSigner struct{ sig miscSigner }

func (s miscURLSigner) Sign(_ context.Context, storageKey string, ttl time.Duration) (string, error) {
	return s.sig.URL(storageKey, ttl), nil
}

// ===============================================================================================
// Notifier → umum.Notify
// ===============================================================================================

var miscRupiahRE = regexp.MustCompile(`\s*Rp\.?\s?[\d.,]+`)

// miscNotify membuat notifikasi dalam transaksi pemanggil. Teks yang memuat rupiah disertai MessagePlain (tanpa rupiah)
// untuk pembaca tanpa finance.view; judul dibersihkan dari rupiah.
func miscNotify(ctx context.Context, d *db.DB, in umum.NotificationInput) error {
	in.Title = strings.TrimSpace(miscRupiahRE.ReplaceAllString(in.Title, ""))
	if strings.Contains(in.Message, "Rp") && in.MessagePlain == "" {
		in.MessagePlain = strings.TrimSpace(miscRupiahRE.ReplaceAllString(in.Message, ""))
	}
	if strings.TrimSpace(in.Message) == "" || in.Title == "" {
		return nil
	}
	_, _, err := umum.Notify(ctx, d.Q(ctx), in)
	return err
}

type miscPenjualanNotifier struct{ d *db.DB }

var miscPJKinds = map[string]struct{ typ, severity, screen string }{
	"payment.recorded":  {"payment_recorded", umum.SeverityInfo, "AFMS-518"},
	"shipment.departed": {"shipment_departed", umum.SeverityInfo, "AFMS-520"},
	"shipment.received": {"shipment_received", umum.SeverityInfo, "AFMS-520"},
	"shipment.variance": {"shipment_variance", umum.SeverityWarning, "AFMS-520"},
}

func (n miscPenjualanNotifier) Notify(ctx context.Context, x penjualan.Notification) error {
	k, ok := miscPJKinds[x.Kind]
	if !ok {
		return fmt.Errorf("notifikasi penjualan: jenis %q tidak dikenal", x.Kind)
	}
	return miscNotify(ctx, n.d, umum.NotificationInput{
		FarmID: x.FarmID, Type: k.typ, Severity: k.severity, Title: x.Title, Message: x.Body,
		RequiredPermission: x.RequiredPermission, Target: &umum.Target{Screen: k.screen, ID: x.RefID},
		DedupKey: x.Kind + ":" + x.RefID,
	})
}

type miscTernakNotifier struct {
	prev ternak.Notifier
	d    *db.DB
}

var miscTKKinds = map[string]struct{ typ, screen string }{
	"weight_unusual":     {"weight_anomaly", "AFMS-102"},
	"mortality_reported": {"livestock_death", "AFMS-119"},
}

// Notify meneruskan ke port semula (bila ada) lalu membuat notifikasi nyata.
func (n miscTernakNotifier) Notify(ctx context.Context, x ternak.Notice) error {
	if n.prev != nil {
		if err := n.prev.Notify(ctx, x); err != nil {
			return err
		}
	}
	typ, screen := x.Kind, ""
	if k, ok := miscTKKinds[x.Kind]; ok {
		typ, screen = k.typ, k.screen
	}
	sev := umum.SeverityInfo
	if x.Level == "warning" {
		sev = umum.SeverityWarning
	}
	in := umum.NotificationInput{FarmID: x.FarmID, Type: typ, Severity: sev, Title: x.Title, Message: x.Body,
		RequiredPermission: x.RequiredPermission, DedupKey: x.Kind + ":" + x.EntityID}
	if screen != "" {
		in.Target = &umum.Target{Screen: screen, ID: x.EntityID}
	}
	return miscNotify(ctx, n.d, in)
}

// ===============================================================================================
// penjualan.Products → Gudang
// ===============================================================================================

// Pemetaan semantik reservasi (penjualan ↔ gudang):
//   - penjualan.SetReserved(stok, true) dipanggil saat SO di-submit (status SO sudah `processing`): adaptor membaca
//     SEMUA baris SO `processing` pada stok itu dan memanggil gudang Inventory.Reserve per SO (ref = sales_order, bobot =
//     jumlah baris), sehingga stok tampil "Dipesan" di Gudang.
//   - penjualan.Consume (surat jalan berangkat): Inventory.Consume dengan ref = SALES ORDER pemilik surat jalan (agar
//     reservasi SO itu tidak dihitung sebagai "pesanan lain" dan ikut dilepas); tanpa SO → ref = surat jalan.
//     Idempoten per (surat jalan, stok) lewat catatan kartu stok "Pengiriman <nomor SJ>".
//   - penjualan.SetReserved(stok, false): melepas reservasi stok itu milik SO yang tidak lagi `processing`.
//
// Produk satuan: stok gudang SELALU berbobot (> 0), jadi tidak ada "stok satuan" — UnitProduct/ListUnitProducts kosong
// (baris product_unit ditolak reference_not_found). Harga bawaan: gudang tidak punya harga jual → DefaultPrice nil.
type miscProducts struct{ d *db.DB }

const miscStockSelect = `SELECT ps.id::text, ps.product_type_id::text, pt.name, ps.number, coalesce(w.name, l.code, ''),
		ps.weight_g, ps.expires_on, (pt.category_name ILIKE 'daging%')
	FROM product_stocks ps
	JOIN product_types pt ON pt.id = ps.product_type_id
	LEFT JOIN storage_locations l ON l.id = ps.location_id
	LEFT JOIN warehouses w ON w.id = l.warehouse_id`

type miscRowScanner interface{ Scan(dest ...any) error }

func miscScanStock(r miscRowScanner) (penjualan.WeightStock, error) {
	var ws penjualan.WeightStock
	var exp time.Time
	if err := r.Scan(&ws.StockID, &ws.ProductID, &ws.Name, &ws.StockNumber, &ws.Location, &ws.PhysicalWeightG, &exp, &ws.IsMeat); err != nil {
		return ws, err
	}
	ws.ExpiresOn = &exp
	return ws, nil
}

func miscToday() time.Time {
	y, m, dd := time.Now().In(httpx.Jakarta).Date()
	return time.Date(y, m, dd, 0, 0, 0, 0, time.UTC)
}

func (p miscProducts) WeightStock(ctx context.Context, farmID, stockID string, lock bool) (*penjualan.WeightStock, error) {
	if !id.Valid(stockID) {
		return nil, nil
	}
	sql := miscStockSelect + ` WHERE ps.farm_id = $1 AND ps.id = $2`
	if lock {
		sql += ` FOR UPDATE OF ps`
	}
	ws, err := miscScanStock(p.d.Q(ctx).QueryRow(ctx, sql, farmID, stockID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

func (p miscProducts) UnitProduct(context.Context, string, string, bool) (*penjualan.UnitProduct, error) {
	return nil, nil
}

func (p miscProducts) ListUnitProducts(context.Context, string, string) ([]penjualan.UnitProduct, error) {
	return nil, nil
}

func (p miscProducts) ListWeightStocks(ctx context.Context, farmID string, f penjualan.StockFilter) ([]penjualan.WeightStock, int, error) {
	where := `ps.farm_id = $1 AND ps.weight_g > 0 AND ps.expires_on >= $2 AND NOT pt.is_default_carcass_product`
	args := []any{farmID, miscToday()}
	if q := strings.TrimSpace(f.Q); q != "" {
		args = append(args, "%"+strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)+"%")
		where += fmt.Sprintf(` AND (pt.name ILIKE $%d OR ps.number ILIKE $%d)`, len(args), len(args))
	}
	switch f.Group {
	case "meat":
		where += ` AND pt.category_name ILIKE 'daging%'`
	case "other":
		where += ` AND pt.category_name NOT ILIKE 'daging%'`
	}
	q := p.d.Q(ctx)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, f.Offset)
	rows, err := q.Query(ctx, miscStockSelect+` WHERE `+where+fmt.Sprintf(` ORDER BY ps.expires_on, ps.number LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []penjualan.WeightStock
	for rows.Next() {
		ws, err := miscScanStock(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, ws)
	}
	return out, total, rows.Err()
}

func (p miscProducts) SetReserved(ctx context.Context, farmID, stockID string, reserved bool) error {
	if !id.Valid(stockID) {
		return nil
	}
	q := p.d.Q(ctx)
	if !reserved {
		_, err := q.Exec(ctx, `DELETE FROM product_reservations r WHERE r.farm_id = $1 AND r.product_stock_id = $2 AND r.ref_type = 'sales_order'
			AND NOT EXISTS (SELECT 1 FROM sales_orders s WHERE s.id::text = r.ref_id AND s.status = 'processing')`, farmID, stockID)
		return err
	}
	svc := GudangService(p.d)
	if svc == nil {
		return errors.New("modul gudang belum terpasang")
	}
	rows, err := q.Query(ctx, `SELECT s.id::text, s.number, coalesce(sum(i.weight_g), 0)::bigint
		FROM sales_order_items i JOIN sales_orders s ON s.id = i.sales_order_id
		WHERE i.farm_id = $1 AND i.stock_id = $2 AND i.is_active AND i.item_type = 'product_weight' AND s.status = 'processing'
		GROUP BY s.id, s.number ORDER BY s.number`, farmID, stockID)
	if err != nil {
		return err
	}
	type res struct {
		so, number string
		weight     int64
	}
	var list []res
	for rows.Next() {
		var x res
		if err := rows.Scan(&x.so, &x.number, &x.weight); err != nil {
			rows.Close()
			return err
		}
		list = append(list, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, x := range list {
		if err := svc.Inventory().Reserve(ctx, farmID, stockID, gudang.StockRef{Type: "sales_order", ID: x.so, Number: x.number}, "0", x.weight); err != nil {
			return miscStockErr(ctx, p.d, stockID, err)
		}
	}
	return nil
}

// miscStockErr memetakan 422 insufficient_stock gudang ke *penjualan.InsufficientStockError (dengan nama produk).
func miscStockErr(ctx context.Context, d *db.DB, stockID string, err error) error {
	var ae *apperr.Error
	if errors.As(err, &ae) && ae.Code == apperr.CodeInsufficientStock {
		var name string
		_ = d.Q(ctx).QueryRow(ctx, `SELECT pt.name FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id WHERE ps.id = $1`, stockID).Scan(&name)
		return &penjualan.InsufficientStockError{Name: name}
	}
	return err
}

func (p miscProducts) Consume(ctx context.Context, farmID string, in penjualan.ConsumeInput) error {
	if in.StockID == "" {
		return errors.New("stok produk satuan tidak didukung gudang (semua stok berbobot)")
	}
	svc := GudangService(p.d)
	if svc == nil {
		return errors.New("modul gudang belum terpasang")
	}
	q := p.d.Q(ctx)
	ref := gudang.StockRef{Type: in.RefType, ID: in.RefID, Number: in.RefNumber}
	if in.RefType == "delivery_note" {
		var soID, soNumber string
		err := q.QueryRow(ctx, `SELECT s.id::text, s.number FROM delivery_notes dn JOIN sales_orders s ON s.id = dn.sales_order_id
			WHERE dn.id = $1 AND dn.farm_id = $2`, in.RefID, farmID).Scan(&soID, &soNumber)
		if err == nil {
			ref = gudang.StockRef{Type: "sales_order", ID: soID, Number: soNumber}
		} else if !db.IsNoRows(err) {
			return err
		}
	}
	note := "Pengiriman " + in.RefNumber
	var done bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_movements WHERE farm_id = $1 AND product_stock_id = $2
		AND type = 'shipment' AND weight_delta_g < 0 AND note = $3)`, farmID, in.StockID, note).Scan(&done); err != nil {
		return err
	}
	if done {
		return nil // idempoten per (surat jalan, stok)
	}
	a := auth.From(ctx)
	ci := gudang.ConsumeInput{FarmID: farmID, StockID: in.StockID, Ref: ref, Qty: "0", WeightG: in.WeightG, At: miscAt(in.On), Note: note}
	if a != nil {
		ci.ActorID, ci.ActorName = a.UserID, a.Name
	}
	if _, err := svc.Inventory().Consume(ctx, ci); err != nil {
		return miscStockErr(ctx, p.d, in.StockID, err)
	}
	return nil
}

// miscAt mengubah tanggal kalender menjadi waktu kejadian (sekarang bila tanggalnya hari ini, selain itu tengah hari WIB).
func miscAt(day time.Time) time.Time {
	now := time.Now()
	y, m, dd := now.In(httpx.Jakarta).Date()
	if day.IsZero() || (day.Year() == y && day.Month() == m && day.Day() == dd) {
		return now
	}
	return time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, httpx.Jakarta)
}

// ===============================================================================================
// penjualan.Carcasses → Gudang
// ===============================================================================================

type miscCarcasses struct{ d *db.DB }

const miscCarcassSelect = `SELECT c.id::text, c.number, c.status, c.eartag, c.carcass_weight_g, c.slaughter_date FROM carcasses c`

func miscScanCarcass(r miscRowScanner) (penjualan.CarcassInfo, error) {
	var c penjualan.CarcassInfo
	var on time.Time
	if err := r.Scan(&c.ID, &c.Number, &c.Status, &c.Eartag, &c.WeightG, &on); err != nil {
		return c, err
	}
	c.SlaughteredOn = &on
	c.Sold = c.Status == gudang.CarcassShipped
	return c, nil
}

func (c miscCarcasses) Get(ctx context.Context, farmID, carcassID string) (*penjualan.CarcassInfo, error) {
	if !id.Valid(carcassID) {
		return nil, nil
	}
	ci, err := miscScanCarcass(c.d.Q(ctx).QueryRow(ctx, miscCarcassSelect+` WHERE c.farm_id = $1 AND c.id = $2`, farmID, carcassID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &ci, nil
}

func (c miscCarcasses) ListAvailable(ctx context.Context, farmID string, f penjualan.CarcassFilter) ([]penjualan.CarcassInfo, int, error) {
	where := `c.farm_id = $1 AND c.status IN ('fresh', 'stored')`
	args := []any{farmID}
	if f.Status == "fresh" || f.Status == "stored" {
		args = append(args, f.Status)
		where += fmt.Sprintf(` AND c.status = $%d`, len(args))
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		args = append(args, "%"+strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)+"%")
		where += fmt.Sprintf(` AND (c.number ILIKE $%d OR c.eartag ILIKE $%d)`, len(args), len(args))
	}
	var ex []string
	for _, e := range f.ExcludeIDs {
		if id.Valid(e) {
			ex = append(ex, e)
		}
	}
	if len(ex) > 0 {
		args = append(args, ex)
		where += fmt.Sprintf(` AND NOT (c.id = ANY($%d::uuid[]))`, len(args))
	}
	q := c.d.Q(ctx)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM carcasses c WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, f.Offset)
	rows, err := q.Query(ctx, miscCarcassSelect+` WHERE `+where+fmt.Sprintf(` ORDER BY c.number LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []penjualan.CarcassInfo
	for rows.Next() {
		ci, err := miscScanCarcass(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, ci)
	}
	return out, total, rows.Err()
}

// MarkSold: karkas fresh/stored → shipped (gudang Inventory.ShipCarcasses). Bila karkas sudah masuk cold storage
// (punya stok produk), bobot karkas ikut dikurangi dari stok itu (kartu stok "Pengiriman karkas …"). Karkas yang sudah
// shipped → idempoten bila kartu stok pengiriman dengan ref yang sama sudah ada; selain itu *InsufficientStockError.
func (c miscCarcasses) MarkSold(ctx context.Context, farmID, carcassID string, on time.Time, ref string) error {
	svc := GudangService(c.d)
	if svc == nil {
		return errors.New("modul gudang belum terpasang")
	}
	if !id.Valid(carcassID) {
		return &penjualan.InsufficientStockError{}
	}
	q := c.d.Q(ctx)
	var number, status string
	var stockID *string
	var weight int64
	err := q.QueryRow(ctx, `SELECT number, status, product_stock_id::text, carcass_weight_g FROM carcasses WHERE farm_id = $1 AND id = $2 FOR UPDATE`,
		farmID, carcassID).Scan(&number, &status, &stockID, &weight)
	if err != nil {
		if db.IsNoRows(err) {
			return &penjualan.InsufficientStockError{}
		}
		return err
	}
	note := "Pengiriman karkas " + number + " (" + ref + ")"
	if status == gudang.CarcassShipped {
		if stockID != nil {
			var done bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_movements WHERE farm_id = $1 AND product_stock_id = $2 AND type = 'shipment' AND note = $3)`,
				farmID, *stockID, note).Scan(&done); err != nil {
				return err
			}
			if done {
				return nil
			}
		}
		return &penjualan.InsufficientStockError{Name: number}
	}
	if status != gudang.CarcassFresh && status != gudang.CarcassStored {
		return &penjualan.InsufficientStockError{Name: number}
	}
	if err := svc.Inventory().ShipCarcasses(ctx, farmID, []string{carcassID}); err != nil {
		return err
	}
	if stockID == nil {
		return nil
	}
	av, err := svc.Inventory().CheckStock(ctx, farmID, *stockID)
	if err != nil {
		return err
	}
	w := weight
	if w > av.WeightG {
		w = av.WeightG
	}
	if w <= 0 {
		return nil
	}
	qty := "0"
	if f, perr := strconv.ParseFloat(av.Qty, 64); perr == nil && f >= 1 {
		qty = "1"
	}
	ci := gudang.ConsumeInput{FarmID: farmID, StockID: *stockID, Ref: gudang.StockRef{Type: "carcass_sale", ID: carcassID, Number: ref},
		Qty: qty, WeightG: w, At: miscAt(on), Note: note}
	if a := auth.From(ctx); a != nil {
		ci.ActorID, ci.ActorName = a.UserID, a.Name
	}
	if _, err := svc.Inventory().Consume(ctx, ci); err != nil {
		return miscStockErr(ctx, c.d, *stockID, err)
	}
	return nil
}

// ===============================================================================================
// keuangan.Products
// ===============================================================================================

// miscProductGroupSQL: karkas = jenis produk karkas bawaan / kategori "Karkas"; selain itu daging potong.
const miscProductGroupSQL = `CASE WHEN is_default_carcass_product OR category_name ILIKE 'karkas%' THEN 'carcass' ELSE 'meat_cut' END`

type miscProductGroups struct{ d *db.DB }

func (p miscProductGroups) ProductGroups(ctx context.Context, farmID string, productIDs []string) (map[string]string, error) {
	out := map[string]string{}
	var valid []string
	for _, x := range productIDs {
		if id.Valid(x) {
			valid = append(valid, x)
		}
	}
	if len(valid) == 0 {
		return out, nil
	}
	rows, err := p.d.Q(ctx).Query(ctx, `SELECT id::text, `+miscProductGroupSQL+` FROM product_types WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, valid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid, g string
		if err := rows.Scan(&pid, &g); err != nil {
			return nil, err
		}
		out[pid] = g
	}
	return out, rows.Err()
}

// ===============================================================================================
// penjualan.Revenue → keuangan.PostRevenue / VoidRevenue
// ===============================================================================================

// Pendapatan diakui saat invoice TERBIT (basis akrual, total invoice; sumber 'invoice-<id>'). Kejadian pembayaran tidak
// menambah pendapatan: ia hanya memastikan barisnya ada (invoice lama tanpa pendapatan) dan tidak menghidupkan pendapatan
// yang sudah dibatalkan. Kejadian "cancelled" = VoidRevenue. Idempoten per InvoiceID (+Kind+PaymentID tidak mengubah hasil).
type miscRevenue struct{ d *db.DB }

var miscMonthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

var miscRevenueCategory = map[string]string{
	"live_animal": "Penjualan Hewan Hidup", "meat_cut": "Penjualan Daging Potong", "carcass": "Penjualan Karkas",
	"aqiqah_service": "Jasa Aqiqah", "fertilizer": "Penjualan Pupuk", "mixed": "Penjualan Campuran",
}

func miscPeriodClosed(ctx context.Context, q db.Querier, farmID string, date time.Time) error {
	closed, err := period.IsClosed(ctx, q, farmID, date)
	if err != nil {
		return err
	}
	if !closed {
		return nil
	}
	return apperr.Unprocessable(apperr.CodePeriodClosed,
		fmt.Sprintf("Periode %s %d sudah ditutup. Data tidak dapat diubah langsung — ajukan koreksi.", miscMonthNames[date.Month()-1], date.Year()))
}

func (r miscRevenue) PostRevenue(ctx context.Context, ev penjualan.RevenueEvent) error {
	q := r.d.Q(ctx)
	ref := "invoice-" + ev.InvoiceID
	switch ev.Kind {
	case "cancelled":
		var date time.Time
		var status string
		err := q.QueryRow(ctx, `SELECT date, status FROM revenues WHERE farm_id = $1 AND source_ref = $2`, ev.FarmID, ref).Scan(&date, &status)
		if err != nil {
			if db.IsNoRows(err) {
				return nil
			}
			return err
		}
		if status == keuangan.StatusVoid {
			return nil
		}
		if err := miscPeriodClosed(ctx, q, ev.FarmID, date); err != nil {
			return err
		}
		return keuangan.VoidRevenue(ctx, q, ev.FarmID, ref, "Invoice "+ev.InvoiceNumber+" dibatalkan")
	case "issued", "payment":
	default:
		return fmt.Errorf("kejadian pendapatan %q tidak dikenal", ev.Kind)
	}

	if ev.Kind == "payment" {
		var exists bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM revenues WHERE farm_id = $1 AND source_ref = $2)`, ev.FarmID, ref).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return nil
		}
	}
	var invStatus, saleType string
	var invDate time.Time
	var total int64
	err := q.QueryRow(ctx, `SELECT status, sale_type, invoice_date, total_amount FROM invoices WHERE farm_id = $1 AND id = $2`,
		ev.FarmID, ev.InvoiceID).Scan(&invStatus, &saleType, &invDate, &total)
	if err != nil {
		if db.IsNoRows(err) {
			return fmt.Errorf("invoice %s tidak ditemukan untuk posting pendapatan", ev.InvoiceID)
		}
		return err
	}
	if invStatus == "cancelled" || total <= 0 {
		return nil
	}
	date := ev.Date
	if ev.Kind == "payment" || date.IsZero() {
		date = invDate
	}
	if err := miscPeriodClosed(ctx, q, ev.FarmID, date); err != nil {
		return err
	}
	lines, err := r.lines(ctx, q, ev.FarmID, ev.InvoiceID, total)
	if err != nil {
		return err
	}
	cat := miscRevenueCategory[saleType]
	if cat == "" {
		cat = "Penjualan"
	}
	party := ev.CustomerName
	if strings.TrimSpace(party) == "" {
		if err := q.QueryRow(ctx, `SELECT name FROM customers WHERE id = $1 AND farm_id = $2`, ev.CustomerID, ev.FarmID).Scan(&party); err != nil {
			return err
		}
	}
	_, _, err = keuangan.PostRevenue(ctx, q, keuangan.RevenueInput{FarmID: ev.FarmID, Date: date, SourceRef: ref, InvoiceID: ev.InvoiceID,
		InvoiceNumber: ev.InvoiceNumber, PartyName: party, CategoryName: cat, Description: "Invoice " + ev.InvoiceNumber, Lines: lines})
	if errors.Is(err, keuangan.ErrRevenueVoided) {
		return nil // invoice sudah dibatalkan: tidak dihidupkan lagi
	}
	return err
}

// lines memetakan item invoice ke alokasi (kandang × kelompok produk); biaya tambahan (extra) dibagi proporsional.
// Jumlah baris selalu = total invoice.
func (r miscRevenue) lines(ctx context.Context, q db.Querier, farmID, invoiceID string, total int64) ([]keuangan.RevenueLine, error) {
	rows, err := q.Query(ctx, `SELECT ii.item_type, ii.subtotal_amount, coalesce(l.pen_id::text, ''),
			CASE WHEN ii.item_type = 'livestock' THEN 'live_animal'
			     WHEN ii.item_type = 'service' THEN 'service'
			     WHEN ii.item_type = 'carcass' THEN 'carcass'
			     WHEN ii.item_type IN ('product_weight', 'product_unit') THEN coalesce((SELECT `+miscProductGroupSQL+` FROM product_types pt WHERE pt.id = ii.product_id), 'meat_cut')
			     ELSE 'service' END
		FROM invoice_items ii
		LEFT JOIN livestock l ON l.id = coalesce(ii.livestock_id, (SELECT c.livestock_id FROM carcasses c WHERE c.id = ii.carcass_id))
		WHERE ii.invoice_id = $1 AND ii.farm_id = $2 ORDER BY ii.seq`, invoiceID, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct{ pen, group string }
	idx := map[key]int{}
	var out []keuangan.RevenueLine
	var sum int64
	for rows.Next() {
		var typ, pen, group string
		var amt int64
		if err := rows.Scan(&typ, &amt, &pen, &group); err != nil {
			return nil, err
		}
		if amt <= 0 {
			continue
		}
		k := key{pen, group}
		if i, ok := idx[k]; ok {
			out[i].Amount += amt
		} else {
			idx[k] = len(out)
			out = append(out, keuangan.RevenueLine{PenID: pen, ProductGroup: group, Amount: amt})
		}
		sum += amt
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return []keuangan.RevenueLine{{ProductGroup: "service", Amount: total}}, nil
	}
	if extra := total - sum; extra != 0 {
		// bagi proporsional; sisa pembulatan ke baris terbesar
		var left = extra
		big := 0
		for i := range out {
			if out[i].Amount > out[big].Amount {
				big = i
			}
		}
		for i := range out {
			share := extra * out[i].Amount / sum
			out[i].Amount += share
			left -= share
		}
		out[big].Amount += left
		var kept []keuangan.RevenueLine
		for _, l := range out {
			if l.Amount > 0 {
				kept = append(kept, l)
			}
		}
		out = kept
	}
	return out, nil
}

// ===============================================================================================
// ternak.Commitments
// ===============================================================================================

// miscCommitments: ternak terikat bila dipesan di Sales Order aktif (draft/proposed/processing) atau terkunci pada batch
// potong aktif. Menggabungkan port semula (mis. fake uji) dengan pemeriksaan tabel penjualan & gudang.
type miscCommitments struct {
	prev ternak.Commitments
	d    *db.DB
}

func (c miscCommitments) InUse(ctx context.Context, farmID, livestockID string) (bool, error) {
	if c.prev != nil {
		if used, err := c.prev.InUse(ctx, farmID, livestockID); err != nil || used {
			return used, err
		}
	}
	if !id.Valid(livestockID) {
		return false, nil
	}
	var used bool
	err := c.d.Q(ctx).QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM sales_order_items i JOIN sales_orders s ON s.id = i.sales_order_id
			WHERE i.farm_id = $1 AND i.livestock_id = $2 AND i.is_active AND s.status IN ('draft', 'proposed', 'processing'))
		OR EXISTS (SELECT 1 FROM slaughter_batch_items b WHERE b.farm_id = $1 AND b.livestock_id = $2 AND b.active)`, farmID, livestockID).Scan(&used)
	return used, err
}

// ===============================================================================================
// admincore: EmployeeDirectory, DomainStats, NumberRegistry
// ===============================================================================================

// miscEmployees memetakan Data ABK (tabel employees milik tim). Tautan ABK ↔ akun disimpan di farm_members.employee_id.
type miscEmployees struct{ d *db.DB }

func (e miscEmployees) Find(ctx context.Context, farmID, employeeID string) (*admincore.EmployeeInfo, error) {
	if !id.Valid(employeeID) {
		return nil, nil
	}
	q := e.d.Q(ctx)
	var info admincore.EmployeeInfo
	var status string
	err := q.QueryRow(ctx, `SELECT id::text, name, status FROM employees WHERE farm_id = $1 AND id = $2`, farmID, employeeID).Scan(&info.ID, &info.Name, &status)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	info.Active = status == "active"
	var uid string
	err = q.QueryRow(ctx, `SELECT user_id::text FROM farm_members WHERE farm_id = $1 AND employee_id = $2 ORDER BY user_id LIMIT 1`, farmID, employeeID).Scan(&uid)
	if err != nil && !db.IsNoRows(err) {
		return nil, err
	}
	info.LinkedUserID = uid
	return &info, nil
}

func (e miscEmployees) Names(ctx context.Context, farmID string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	var valid []string
	for _, x := range ids {
		if id.Valid(x) {
			valid = append(valid, x)
		}
	}
	if len(valid) == 0 {
		return out, nil
	}
	rows, err := e.d.Q(ctx).Query(ctx, `SELECT id::text, name FROM employees WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farmID, valid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, n string
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

func (e miscEmployees) Link(ctx context.Context, farmID, employeeID, userID string) error {
	_, err := e.d.Q(ctx).Exec(ctx, `UPDATE farm_members SET employee_id = $3 WHERE farm_id = $1 AND user_id = $2`, farmID, userID, employeeID)
	return err
}

func (e miscEmployees) Unlink(ctx context.Context, farmID, employeeID string) error {
	_, err := e.d.Q(ctx).Exec(ctx, `UPDATE farm_members SET employee_id = NULL WHERE farm_id = $1 AND employee_id = $2`, farmID, employeeID)
	return err
}

type miscStats struct{ d *db.DB }

func (s miscStats) Counts(ctx context.Context, farmID string) ([]admincore.CountItem, error) {
	var livestock, employees, customers, orders, invoices int64
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT
		(SELECT count(*) FROM livestock WHERE farm_id = $1),
		(SELECT count(*) FROM employees WHERE farm_id = $1),
		(SELECT count(*) FROM customers WHERE farm_id = $1),
		(SELECT count(*) FROM sales_orders WHERE farm_id = $1),
		(SELECT count(*) FROM invoices WHERE farm_id = $1)`, farmID).Scan(&livestock, &employees, &customers, &orders, &invoices)
	if err != nil {
		return nil, err
	}
	return []admincore.CountItem{
		{Key: "livestock", Label: "Ternak", Count: livestock}, {Key: "employees", Label: "ABK", Count: employees},
		{Key: "customers", Label: "Customer", Count: customers}, {Key: "sales_orders", Label: "Sales Order", Count: orders},
		{Key: "invoices", Label: "Invoice", Count: invoices},
	}, nil
}

func (s miscStats) LastAlertAt(ctx context.Context, farmID string) (*time.Time, error) {
	var t *time.Time
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT max(created_at) FROM notifications WHERE farm_id = $1`, farmID).Scan(&t); err != nil {
		return nil, err
	}
	return t, nil
}

type miscRegistry struct{ d *db.DB }

var miscDocTables = map[string]string{
	admincore.DocSalesOrder: "sales_orders", admincore.DocWeighNote: "weigh_notes", admincore.DocInvoice: "invoices",
	admincore.DocReceipt: "receipts", admincore.DocDeliveryNote: "delivery_notes",
}

func (r miscRegistry) Exists(ctx context.Context, farmID, doc, number string) (bool, error) {
	table, ok := miscDocTables[doc]
	if !ok {
		return false, nil
	}
	var exists bool
	err := r.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE farm_id = $1 AND number = $2)`, farmID, number).Scan(&exists)
	return exists, err
}

// ===============================================================================================
// Autentikasi token API (afms_pat_…)
// ===============================================================================================

// MiscAPIAuthenticator membungkus Authenticator `next` (identity.Service): token berawalan "afms_pat_" divalidasi lewat
// admincore.Service.ResolveToken lalu bertindak sebagai pemiliknya dengan izin SAAT INI pada farm tokennya; token lain
// diteruskan ke `next`. Batas akses WA-7: terikat satu farm (X-Farm-Id lain → 403 farm_forbidden), 120 permintaan/menit
// per token (429), dan izin domain administrasi (user, role, api_token, settings) DIBUANG dari Principal sehingga endpoint
// itu menjawab 403. TITIK PEMASANGAN (app.go, NewWithDB): `Auth: MiscAPIAuthenticator(d, identitySvc)` pada httpx.Options.
func MiscAPIAuthenticator(d *db.DB, next httpx.Authenticator) httpx.Authenticator {
	return &miscPATAuth{d: d, next: next, tokens: admincore.New(admincore.Options{DB: d}).Service(),
		users: identity.NewService(identity.NewPostgres(d)), hits: map[string][]time.Time{}, now: time.Now}
}

type miscPATAuth struct {
	d      *db.DB
	next   httpx.Authenticator
	tokens *admincore.Service
	users  *identity.Service
	now    func() time.Time
	mu     sync.Mutex
	hits   map[string][]time.Time
}

const (
	miscPATPrefix = "afms_pat_"
	miscPATLimit  = 120
)

// miscPATDeniedDomains adalah domain izin administrasi yang tidak boleh dipakai token API (WA-7).
var miscPATDeniedDomains = []string{"user", "role", "api_token", "settings", "system.email"}

func (a *miscPATAuth) Authenticate(ctx context.Context, accessToken, farmID string) (*auth.Principal, error) {
	if !strings.HasPrefix(accessToken, miscPATPrefix) {
		return a.next.Authenticate(ctx, accessToken, farmID)
	}
	owner, err := a.tokens.ResolveToken(ctx, accessToken)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if owner == nil {
		return nil, apperr.Unauthenticated()
	}
	if retry := a.throttle(owner.TokenID); retry > 0 {
		return nil, apperr.RateLimited(retry)
	}
	u, err := a.users.Me(ctx, owner.UserID)
	if err != nil {
		return nil, err
	}
	p := &auth.Principal{UserID: u.ID, Name: u.Name, EmployeeID: u.EmployeeID, Permissions: rbac.NewSet()}
	if farmID == "" {
		return p, nil
	}
	if farmID != owner.FarmID {
		return nil, apperr.FarmForbidden()
	}
	m, ok := u.Membership(owner.FarmID)
	if !ok {
		return nil, apperr.FarmForbidden()
	}
	perms, err := a.effective(ctx, m.Permissions)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	p.FarmID, p.RoleCode, p.Permissions = m.FarmID, m.RoleCode, perms
	return p, nil
}

// effective memperluas wildcard ("*", "domain.*") ke izin konkret yang dikenal (union role_permissions) lalu membuang
// izin domain administrasi.
func (a *miscPATAuth) effective(ctx context.Context, held []string) (rbac.Set, error) {
	denied := func(p string) bool {
		for _, dom := range miscPATDeniedDomains {
			if p == dom || strings.HasPrefix(p, dom+".") {
				return true
			}
		}
		return false
	}
	wild := false
	var keep []string
	for _, h := range held {
		if h == "*" || strings.HasSuffix(h, ".*") {
			wild = true
		}
		if !strings.HasSuffix(h, "*") && !denied(h) {
			keep = append(keep, h)
		}
	}
	if wild {
		set := rbac.NewSet(held...)
		for _, p := range miscKnownPermissions() {
			if !denied(p) && set.Can(p) {
				keep = append(keep, p)
			}
		}
	}
	sort.Strings(keep)
	return rbac.NewSet(keep...), nil
}

var (
	miscPermsOnce sync.Once
	miscPerms     []string
)

// miscKnownPermissions: semua string izin konkret yang diperiksa server (kolom Izin di indeks rute desain).
func miscKnownPermissions() []string {
	miscPermsOnce.Do(func() {
		seen := map[string]bool{}
		for _, rt := range designedRoutes {
			p := rt.Permission
			if p == httpx.PermPublic || p == httpx.PermAuthOnly || !strings.Contains(p, ".") || strings.HasSuffix(p, "*") || seen[p] {
				continue
			}
			seen[p] = true
			miscPerms = append(miscPerms, p)
		}
		sort.Strings(miscPerms)
	})
	return miscPerms
}

// throttle mengembalikan detik tunggu (>0) bila token melewati 120 permintaan per menit.
func (a *miscPATAuth) throttle(tokenID string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	kept := a.hits[tokenID][:0]
	for _, t := range a.hits[tokenID] {
		if now.Sub(t) < time.Minute {
			kept = append(kept, t)
		}
	}
	if len(kept) >= miscPATLimit {
		a.hits[tokenID] = kept
		wait := int(time.Minute.Seconds() - now.Sub(kept[0]).Seconds())
		if wait < 1 {
			wait = 1
		}
		return wait
	}
	a.hits[tokenID] = append(kept, now)
	return 0
}
