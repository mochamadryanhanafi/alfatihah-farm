package dokumen

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Label (docs/endpoints/07-web-admin.md §6.12): lembar A4, label 60 × 40 mm, 3 per baris (7 baris = 21 per halaman).

const (
	labelW      = 60 * mm
	labelH      = 40 * mm
	labelCols   = 3
	labelRows   = 7
	labelsPerPg = labelCols * labelRows
	maxLabelIDs = 300
)

// labelKinds: label_kind → izin lihat sumber (handler) dan potongan nama berkas.
var labelKinds = map[string]struct{ perm, slug string }{
	"block_qr":    {"farm.view", "blok"},
	"carcass":     {"carcass.view", "karkas"},
	"livestock":   {"livestock.view", "ternak"},
	"product_lot": {"inventory.view", "lot"},
}

var labelKindOrder = []string{"block_qr", "carcass", "livestock", "product_lot"}

// labelSource adalah isi label yang dibekukan dari data sumber. Tanpa rupiah.
type labelSource struct {
	id      string
	label   string
	qr      string
	barcode string // kosong = tanpa barcode
	lines   []string
}

// LabelInput adalah body POST /v1/labels.
type LabelInput struct {
	Kind   string
	IDs    []string
	Copies *int
	Reason string
}

// LabelResult adalah respons 201.
type LabelResult struct {
	PrintID    string
	LabelCount int
	FileName   string
	Size       int
	PageCount  int
	URL        string
	ExpiresAt  time.Time
}

func labelFileName(kind string, now time.Time) string {
	return "label-" + labelKinds[kind].slug + "-" + httpx.FormatDate(now) + ".pdf"
}

// loadSources membaca baris sumber (berlingkup farm) untuk id yang diminta; id yang tak ada tidak ada di peta.
func loadSources(ctx context.Context, q db.Querier, farmID, kind string, ids []string) (map[string]labelSource, error) {
	var query string
	switch kind {
	case "block_qr":
		query = `SELECT b.id::text, b.code, b.name, p.name FROM blocks b
			JOIN pens p ON p.id = b.pen_id AND p.farm_id = b.farm_id
			WHERE b.farm_id = $1 AND b.id = ANY($2::uuid[])`
	case "carcass":
		query = `SELECT id::text, number, eartag, carcass_weight_g, slaughter_date FROM carcasses
			WHERE farm_id = $1 AND id = ANY($2::uuid[])`
	case "livestock":
		query = `SELECT l.id::text, l.eartag, COALESCE(br.name, '') FROM livestock l
			LEFT JOIN breeds br ON br.id = l.breed_id
			WHERE l.farm_id = $1 AND l.id = ANY($2::uuid[])`
	case "product_lot":
		query = `SELECT s.id::text, s.number, t.name, s.weight_g, s.expires_on FROM product_stocks s
			JOIN product_types t ON t.id = s.product_type_id AND t.farm_id = s.farm_id
			WHERE s.farm_id = $1 AND s.id = ANY($2::uuid[])`
	}
	rows, err := q.Query(ctx, query, farmID, ids)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := map[string]labelSource{}
	for rows.Next() {
		var src labelSource
		switch kind {
		case "block_qr":
			var code, name, pen string
			if err := rows.Scan(&src.id, &code, &name, &pen); err != nil {
				return nil, apperr.Internal(err)
			}
			src.label, src.qr = code, code
			src.lines = []string{"Blok " + name, pen, code}
		case "carcass":
			var number, eartag string
			var w int64
			var day time.Time
			if err := rows.Scan(&src.id, &number, &eartag, &w, &day); err != nil {
				return nil, apperr.Internal(err)
			}
			src.label, src.qr = number, number
			if code39Supported(strings.ToUpper(number)) {
				src.barcode = strings.ToUpper(number)
			}
			src.lines = []string{number, "Bobot " + fmtKg(w), "Eartag " + eartag, "Potong " + fmtDate(day)}
		case "livestock":
			var eartag, breed string
			if err := rows.Scan(&src.id, &eartag, &breed); err != nil {
				return nil, apperr.Internal(err)
			}
			src.label, src.qr = eartag, eartag
			src.lines = []string{"Eartag", eartag}
			if breed != "" {
				src.lines = append(src.lines, breed)
			}
		case "product_lot":
			var number, name string
			var w int64
			var exp time.Time
			if err := rows.Scan(&src.id, &number, &name, &w, &exp); err != nil {
				return nil, apperr.Internal(err)
			}
			src.label, src.qr = number, number
			src.lines = []string{name, "LOT " + number, "Berat " + fmtKg(w), "Exp " + fmtDate(exp)}
		}
		out[src.id] = src
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

// Create membuat PDF label dan mencatat riwayat (satu baris per item). Berjalan di transaksi permintaan.
func (s *Service) CreateLabels(ctx context.Context, p *auth.Principal, in LabelInput) (*LabelResult, error) {
	kd, kindOK := labelKinds[in.Kind]
	if kindOK && !p.Can(kd.perm) {
		return nil, apperr.Forbidden()
	}
	v := &apperr.Validation{}
	v.Check(kindOK, "kind", apperr.FieldRequired, "Jenis label wajib dipilih.")
	copies := 1
	if in.Copies != nil {
		copies = *in.Copies
	}
	v.Check(copies >= 1 && copies <= 5, "copies", apperr.FieldOutOfRange, "Salinan harus 1–5.")
	// Hilangkan duplikat tanpa mengubah urutan.
	var ids []string
	seen := map[string]bool{}
	for _, x := range in.IDs {
		if !seen[x] {
			seen[x] = true
			ids = append(ids, x)
		}
	}
	if len(ids) == 0 {
		v.Add("ids", apperr.FieldRequired, "Pilih minimal satu item.")
	}
	if len(ids) > maxLabelIDs {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Maksimal 300 label per cetak.",
			apperr.Field{Field: "ids", Code: apperr.FieldOutOfRange, Message: "Maksimal 300 label per cetak."})
	}
	if v.Failed() || !kindOK {
		return nil, v.Err()
	}
	// Id yang bukan UUID tak mungkin ada → not_found pada ids.{n} (tanpa menyentuh basis data dengan teks buruk).
	var valid []string
	for _, x := range ids {
		if id.Valid(x) {
			valid = append(valid, x)
		}
	}
	q := s.d.Q(ctx)
	srcs := map[string]labelSource{}
	if len(valid) > 0 {
		var err error
		if srcs, err = loadSources(ctx, q, p.FarmID, in.Kind, valid); err != nil {
			return nil, err
		}
	}
	for n, x := range ids {
		if _, ok := srcs[x]; !ok {
			v.Add(fmt.Sprintf("ids.%d", n), apperr.FieldNotFound, "Item tidak ditemukan.")
		}
	}
	if v.Failed() {
		return nil, v.Err()
	}
	// Cetak ulang: item yang sudah pernah dicetak (jenis yang sama) → alasan wajib.
	printed := map[string]bool{}
	rows, err := q.Query(ctx, `SELECT DISTINCT target_id::text FROM label_print_items WHERE farm_id = $1 AND kind = $2 AND target_id = ANY($3::uuid[])`, p.FarmID, in.Kind, ids)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			return nil, apperr.Internal(err)
		}
		printed[t] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	reason := strings.TrimSpace(in.Reason)
	if len(printed) > 0 {
		if n := len([]rune(reason)); n < 5 || n > 300 {
			v.Add("reason", apperr.FieldRequired, "Alasan cetak ulang wajib diisi.")
			return nil, v.Err()
		}
	} else {
		reason = "" // bukan cetak ulang: alasan diabaikan
	}

	now := s.now()
	printID := id.New()
	fileName := labelFileName(in.Kind, now)
	if _, err := q.Exec(ctx, `INSERT INTO label_prints (id, farm_id, kind, copies, item_count, label_count, reason, printed_by, printed_at, file_name)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10)`,
		printID, p.FarmID, in.Kind, copies, len(ids), len(ids)*copies, reason, p.UserID, now, fileName); err != nil {
		return nil, apperr.Internal(err)
	}
	for n, x := range ids {
		src := srcs[x]
		lines, _ := json.Marshal(src.lines)
		isRe := printed[x]
		itemReason := ""
		if isRe {
			itemReason = reason
		}
		if _, err := q.Exec(ctx, `INSERT INTO label_print_items (id, farm_id, print_id, seq, kind, target_id, target_label, qr_payload, barcode, lines, copies, printed_at, printed_by, reason, is_reprint)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10::jsonb, $11, $12, $13, NULLIF($14, ''), $15)`,
			id.New(), p.FarmID, printID, n+1, in.Kind, x, src.label, src.qr, src.barcode, string(lines), copies, now, p.UserID, itemReason, isRe); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "label.print", EntityType: "label_print", EntityID: printID,
		Changes: map[string]any{"kind": in.Kind, "label_count": len(ids) * copies, "is_reprint": len(printed) > 0}}); err != nil {
		return nil, apperr.Internal(err)
	}
	lp, err := s.renderLabelPrint(ctx, p.FarmID, printID)
	if err != nil {
		return nil, err
	}
	u, exp := s.signer.URL("label", p.FarmID, printID)
	return &LabelResult{PrintID: printID, LabelCount: len(ids) * copies, FileName: fileName, Size: len(lp.pdf), PageCount: lp.pages, URL: u, ExpiresAt: exp}, nil
}

type labelPrintPDF struct {
	pdf      []byte
	pages    int
	fileName string
}

// renderLabelPrint membuat PDF dari baris riwayat yang dibekukan (hasil sama tiap kali dibuat).
func (s *Service) renderLabelPrint(ctx context.Context, farmID, printID string) (*labelPrintPDF, error) {
	if !id.Valid(farmID) || !id.Valid(printID) {
		return nil, apperr.NotFound()
	}
	q := s.d.Q(ctx)
	var fileName string
	if err := q.QueryRow(ctx, `SELECT file_name FROM label_prints WHERE farm_id = $1 AND id = $2`, farmID, printID).Scan(&fileName); err != nil {
		return nil, notFoundOr(err)
	}
	rows, err := q.Query(ctx, `SELECT qr_payload, barcode, lines, copies FROM label_print_items WHERE farm_id = $1 AND print_id = $2 ORDER BY seq`, farmID, printID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	doc := &pdfDoc{}
	n := 0
	for rows.Next() {
		var qr string
		var bc *string
		var raw []byte
		var copies int
		if err := rows.Scan(&qr, &bc, &raw, &copies); err != nil {
			return nil, apperr.Internal(err)
		}
		var lines []string
		_ = json.Unmarshal(raw, &lines)
		for c := 0; c < copies; c++ {
			if n%labelsPerPg == 0 {
				doc.addPage()
			}
			pos := n % labelsPerPg
			pg := doc.pages[len(doc.pages)-1]
			drawLabel(pg, pos%labelCols, pos/labelCols, qr, str(bc), lines)
			n++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return &labelPrintPDF{pdf: doc.bytes(), pages: len(doc.pages), fileName: fileName}, nil
}

// drawLabel menggambar satu label pada kolom col, baris row (dari atas).
func drawLabel(pg *pdfPage, col, row int, qr, barcode string, lines []string) {
	gridW, gridH := labelW*labelCols, labelH*labelRows
	x := (pageW-gridW)/2 + float64(col)*labelW
	y := (pageH-gridH)/2 + gridH - float64(row+1)*labelH // pojok kiri-bawah label
	pg.rect(x, y, labelW, labelH, false, 0.75, true, 0.5)
	qrSide := 28 * mm
	qrY := y + (labelH-qrSide)/2
	if barcode != "" {
		qrSide = 24 * mm
		qrY = y + labelH - qrSide - 2*mm
	}
	textX := x + qrSide + 3*mm
	textW := labelW - qrSide - 5*mm
	if m, err := qrEncode([]byte(qr)); err == nil {
		pg.drawQR(m, x+1.5*mm, qrY, qrSide)
	} else {
		textX, textW = x+3*mm, labelW-6*mm // QR tak muat: teks saja
		lines = append(lines, qr)
	}
	ty := y + labelH - 6*mm
	for i, ln := range lines {
		for _, w := range wrapText(ln, 7.5, i == 0, textW) {
			if ty < y+2*mm {
				break
			}
			pg.text(textX, ty, 7.5, i == 0, w)
			ty -= 9
		}
	}
	if barcode != "" {
		pg.drawBarcode39(barcode, x+4*mm, y+3*mm, labelW-8*mm, 7*mm)
	}
}

// --- riwayat -----------------------------------------------------------------------------------

// LabelHistoryQuery adalah filter GET /v1/labels.
type LabelHistoryQuery struct {
	Kind     string
	TargetID string
	From, To time.Time // inklusif (tanggal kalender farm); zero = tanpa batas
	Limit    int
	Cursor   string
}

type PersonRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LabelHistoryItem adalah satu butir riwayat.
type LabelHistoryItem struct {
	ID        string    `json:"id"`
	PrintID   string    `json:"print_id"`
	Kind      string    `json:"kind"`
	Target    TargetRef `json:"target"`
	Copies    int       `json:"copies"`
	PrintedAt string    `json:"printed_at"`
	PrintedBy PersonRef `json:"printed_by"`
	Reason    *string   `json:"reason"`
	IsReprint bool      `json:"is_reprint"`
}

type TargetRef struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type labelCursor struct {
	T  time.Time `json:"t"`
	ID string    `json:"i"`
}

// ListLabels mengembalikan riwayat (-printed_at). Jenis yang tak boleh dilihat peminta dibuang diam-diam.
func (s *Service) ListLabels(ctx context.Context, p *auth.Principal, f LabelHistoryQuery) ([]LabelHistoryItem, httpx.Page, error) {
	var kinds []string
	for _, k := range labelKindOrder {
		if p.Can(labelKinds[k].perm) && (f.Kind == "" || f.Kind == k) {
			kinds = append(kinds, k)
		}
	}
	items := []LabelHistoryItem{}
	if len(kinds) == 0 {
		return items, httpx.Page{}, nil
	}
	var cur labelCursor
	if err := httpx.DecodeCursor(f.Cursor, &cur); err != nil {
		return nil, httpx.Page{}, err
	}
	args := []any{p.FarmID, kinds}
	where := `i.farm_id = $1 AND i.kind = ANY($2)`
	add := func(cond string, v any) {
		args = append(args, v)
		where += fmt.Sprintf(" AND "+cond, len(args))
	}
	if f.TargetID != "" {
		if !id.Valid(f.TargetID) {
			return items, httpx.Page{}, nil
		}
		add("i.target_id = $%d", f.TargetID)
	}
	if !f.From.IsZero() {
		add("i.printed_at >= $%d", f.From)
	}
	if !f.To.IsZero() {
		add("i.printed_at < $%d", f.To.AddDate(0, 0, 1))
	}
	q := s.d.Q(ctx)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM label_print_items i WHERE `+where, args...).Scan(&total); err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	if !cur.T.IsZero() {
		args = append(args, cur.T, cur.ID)
		where += fmt.Sprintf(" AND (i.printed_at, i.id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	args = append(args, f.Limit+1)
	rows, err := q.Query(ctx, `SELECT i.id::text, i.print_id::text, i.kind, i.target_id::text, i.target_label, i.copies, i.printed_at,
			i.printed_by::text, u.name, i.reason, i.is_reprint
		FROM label_print_items i JOIN users u ON u.id = i.printed_by
		WHERE `+where+fmt.Sprintf(` ORDER BY i.printed_at DESC, i.id DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	defer rows.Close()
	type rec struct {
		it LabelHistoryItem
		t  time.Time
	}
	var recs []rec
	for rows.Next() {
		var r rec
		var at time.Time
		if err := rows.Scan(&r.it.ID, &r.it.PrintID, &r.it.Kind, &r.it.Target.ID, &r.it.Target.Label, &r.it.Copies, &at,
			&r.it.PrintedBy.ID, &r.it.PrintedBy.Name, &r.it.Reason, &r.it.IsReprint); err != nil {
			return nil, httpx.Page{}, apperr.Internal(err)
		}
		r.t = at
		r.it.PrintedAt = at.In(httpx.Jakarta).Format(time.RFC3339)
		recs = append(recs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	page := httpx.Page{Total: total}
	if len(recs) > f.Limit {
		recs = recs[:f.Limit]
		page.HasMore = true
		last := recs[len(recs)-1]
		c := httpx.EncodeCursor(labelCursor{T: last.t, ID: last.it.ID})
		page.NextCursor = &c
	}
	for _, r := range recs {
		items = append(items, r.it)
	}
	return items, page, nil
}
