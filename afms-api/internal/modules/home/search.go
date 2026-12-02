package home

import (
	"context"
	"strings"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Jenis hasil pencarian (docs/endpoints/01-inti-umum.md §3.9; urutan = urutan grup tampil) dan izin grupnya.
var searchTypes = []struct{ key, perm string }{
	{"livestock", "livestock.view"},
	{"customer", "customer.view"},
	{"invoice", "invoice.view"},
	{"partner", "partner.view"},
	{"meat_product", "inventory.view"},
	{"carcass", "carcass.view"},
}

// SearchQuery adalah parameter GET /v1/search yang sudah dibaca handler.
type SearchQuery struct {
	Q     string
	Types []string // kosong = semua jenis yang berizin
	Limit int      // 1–20, bawaan 5
}

// SearchGroup / SearchResult adalah isi `data` respons.
type SearchGroup struct {
	Type  string `json:"type"`
	Total int    `json:"total"`
	Items []any  `json:"items"`
}

type SearchResult struct {
	Query  string        `json:"query"`
	Total  int           `json:"total"`
	Scopes []string      `json:"scopes"`
	Groups []SearchGroup `json:"groups"`
}

// livestockCodeSQL menurunkan kode ternak (AF-DMB-000142) dari eartag (DMB-0142): tabel ternak tidak menyimpan
// kolom kode, jadi bentuknya diturunkan (awalan + nomor 6 digit). ⚠ asumsi dari dummy-data.
const livestockCodeSQL = `(CASE WHEN l.eartag ~ '^.+-[0-9]+$' THEN 'AF-' || regexp_replace(l.eartag, '-[0-9]+$', '-') || lpad(substring(l.eartag FROM '[0-9]+$'), 6, '0')
	ELSE 'AF-' || l.eartag END)`

type searchEnv struct {
	q                     db.Querier
	farm                  string
	pat, prefix, limitArg any
	money                 bool
}

// Search — GET /v1/search. Hanya jenis yang izinnya dimiliki yang dicari dan dikirim; rupiah invoice hanya bila
// finance.view. Kata pencarian tidak pernah dicatat di log.
func (s *Service) Search(ctx context.Context, p *auth.Principal, in SearchQuery) (*SearchResult, error) {
	q := strings.TrimSpace(in.Q)
	n := utf8.RuneCountInString(q)
	switch {
	case n < 2:
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ketik minimal 2 huruf atau angka.",
			apperr.Field{Field: "q", Code: "too_small", Message: "Ketik minimal 2 huruf atau angka."})
	case n > 64:
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Kata pencarian maksimal 64 karakter.", // ⚠ copy usulan
			apperr.Field{Field: "q", Code: "too_large", Message: "Kata pencarian maksimal 64 karakter."})
	}
	limit := in.Limit
	if limit == 0 {
		limit = 5
	}
	if limit < 1 || limit > 20 {
		return nil, apperr.BadRequest("Parameter limit harus 1–20.")
	}
	asked := map[string]bool{}
	for _, t := range in.Types {
		known := false
		for _, st := range searchTypes {
			if st.key == t {
				known = true
			}
		}
		if !known {
			return nil, apperr.BadRequest("Parameter types tidak valid.")
		}
		asked[t] = true
	}
	res := &SearchResult{Query: q, Scopes: []string{}, Groups: []SearchGroup{}}
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		e := &searchEnv{q: s.d.Q(ctx), farm: p.FarmID, pat: "%" + likeEscape(q) + "%", prefix: likeEscape(q) + "%", limitArg: limit, money: p.CanSeeMoney()}
		for _, st := range searchTypes {
			if (len(asked) > 0 && !asked[st.key]) || !p.Can(st.perm) {
				continue
			}
			res.Scopes = append(res.Scopes, st.key)
			var items []any
			var total int
			var err error
			switch st.key {
			case "livestock":
				items, total, err = e.livestock(ctx)
			case "customer":
				items, total, err = e.customers(ctx)
			case "invoice":
				items, total, err = e.invoices(ctx)
			case "partner":
				items, total, err = e.partners(ctx)
			case "meat_product":
				items, total, err = e.meatProducts(ctx)
			case "carcass":
				items, total, err = e.carcasses(ctx)
			}
			if err != nil {
				return err
			}
			if total > 0 {
				res.Groups = append(res.Groups, SearchGroup{Type: st.key, Total: total, Items: items})
				res.Total += total
			}
		}
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	return res, nil
}

type livestockHit struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Eartag    string  `json:"eartag"`
	Code      string  `json:"code"`
	Sex       string  `json:"sex"`
	BreedName *string `json:"breed_name"`
	Status    string  `json:"status"`
}

func (e *searchEnv) livestock(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT l.id::text, l.eartag, `+livestockCodeSQL+` AS code, l.sex, b.name, l.status, count(*) OVER ()
		FROM livestock l LEFT JOIN breeds b ON b.id = l.breed_id
		WHERE l.farm_id = $1 AND (l.eartag ILIKE $2 ESCAPE '\' OR `+livestockCodeSQL+` ILIKE $2 ESCAPE '\')
		ORDER BY (l.status <> 'active'), (l.eartag ILIKE $3 ESCAPE '\') DESC, l.eartag LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := livestockHit{Type: "livestock"}
		if err := rows.Scan(&h.ID, &h.Eartag, &h.Code, &h.Sex, &h.BreedName, &h.Status, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

type customerHit struct {
	Type         string `json:"type"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	CustomerType string `json:"customer_type"`
}

func (e *searchEnv) customers(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT c.id::text, c.name, c.type, count(*) OVER () FROM customers c
		WHERE c.farm_id = $1 AND c.is_active AND c.name ILIKE $2 ESCAPE '\'
		ORDER BY (c.name ILIKE $3 ESCAPE '\') DESC, lower(c.name), c.id LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := customerHit{Type: "customer"}
		if err := rows.Scan(&h.ID, &h.Name, &h.CustomerType, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

type invoiceHit struct {
	Type         string `json:"type"`
	ID           string `json:"id"`
	Number       string `json:"number"`
	CustomerName string `json:"customer_name"`
	TotalAmount  *int64 `json:"total_amount,omitempty"` // 💰 finance.view
}

func (e *searchEnv) invoices(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT i.id::text, i.number, c.name, i.total_amount, count(*) OVER ()
		FROM invoices i JOIN customers c ON c.id = i.customer_id
		WHERE i.farm_id = $1 AND (i.number ILIKE $2 ESCAPE '\' OR c.name ILIKE $2 ESCAPE '\')
		ORDER BY (i.number ILIKE $3 ESCAPE '\') DESC, i.invoice_date DESC, i.number DESC LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := invoiceHit{Type: "invoice"}
		var amt int64
		if err := rows.Scan(&h.ID, &h.Number, &h.CustomerName, &amt, &total); err != nil {
			return nil, 0, err
		}
		if e.money {
			h.TotalAmount = &amt
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

type partnerHit struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (e *searchEnv) partners(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT p.id::text, p.name, count(*) OVER () FROM partners p
		WHERE p.farm_id = $1 AND p.name ILIKE $2 ESCAPE '\' ORDER BY (p.name ILIKE $3 ESCAPE '\') DESC, lower(p.name), p.id LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := partnerHit{Type: "partner"}
		if err := rows.Scan(&h.ID, &h.Name, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

type meatProductHit struct {
	Type          string  `json:"type"`
	ID            string  `json:"id"`
	ProductName   string  `json:"product_name"`
	StockNumber   string  `json:"stock_number"`
	WarehouseName *string `json:"warehouse_name"`
	WeightG       int64   `json:"weight_g"`
}

// meatProducts: stok produk berbobot (> 0). Tanpa HPP/nilai stok (💰 tidak pernah dikirim di pencarian).
func (e *searchEnv) meatProducts(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT ps.id::text, pt.name, ps.number, w.name, ps.weight_g, count(*) OVER ()
		FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id
		LEFT JOIN storage_locations l ON l.id = ps.location_id LEFT JOIN warehouses w ON w.id = l.warehouse_id
		WHERE ps.farm_id = $1 AND ps.weight_g > 0 AND (pt.name ILIKE $2 ESCAPE '\' OR ps.number ILIKE $2 ESCAPE '\')
		ORDER BY (ps.number ILIKE $3 ESCAPE '\') DESC, ps.expires_on, ps.number LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := meatProductHit{Type: "meat_product"}
		if err := rows.Scan(&h.ID, &h.ProductName, &h.StockNumber, &h.WarehouseName, &h.WeightG, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

type carcassHit struct {
	Type    string  `json:"type"`
	ID      string  `json:"id"`
	Number  string  `json:"number"`
	WeightG int64   `json:"weight_g"`
	Grade   *string `json:"grade"`
}

// carcasses: grade belum disimpan modul Gudang (belum ada kolom/master weight-grades) → selalu null.
func (e *searchEnv) carcasses(ctx context.Context) ([]any, int, error) {
	rows, err := e.q.Query(ctx, `SELECT c.id::text, c.number, c.carcass_weight_g, count(*) OVER () FROM carcasses c
		WHERE c.farm_id = $1 AND c.number ILIKE $2 ESCAPE '\' ORDER BY (c.number ILIKE $3 ESCAPE '\') DESC, c.number DESC LIMIT $4`, e.farm, e.pat, e.prefix, e.limitArg)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []any
	total := 0
	for rows.Next() {
		h := carcassHit{Type: "carcass"}
		if err := rows.Scan(&h.ID, &h.Number, &h.WeightG, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}
