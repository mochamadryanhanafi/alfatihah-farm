package app

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"

	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
)

// Lookup generik GET /v1/lookups/{name} untuk dataset master data baru (migrasi 0820) yang belum punya rute lookup
// khusus: revenue-categories, medicines, vaccines, weight-grades, animal-types. Lookup domain lain (pens, blocks,
// customers, treatment-types, health-complaints, …) sudah punya rute sendiri yang didahulukan ServeMux.
//
// Registri umum.DefaultLookups bersifat global per proses (Register panik bila nama ganda), jadi pendaftaran hanya
// sekali; penyedia membaca basis data aplikasi yang terakhir dirakit (sama polanya dengan port global lain).

var (
	mdLookupDB   atomic.Pointer[db.DB]
	mdLookupOnce sync.Once
)

type mdLookupTable struct {
	name, table string
	sublabel    string // ekspresi SQL untuk sublabel (boleh kosong)
}

var mdLookupTables = []mdLookupTable{
	{"revenue-categories", "revenue_categories", `NULL::text`},
	{"medicines", "medicines", `unit`},
	{"vaccines", "vaccines", `NULL::text`},
	{"weight-grades", "weight_grades", `NULL::text`},
	{"animal-types", "animal_types", `NULL::text`},
}

// registerMasterDataLookups dipanggil dari registerMasterData; aman dipanggil berulang.
func registerMasterDataLookups(d *db.DB) {
	mdLookupDB.Store(d)
	mdLookupOnce.Do(func() {
		for _, t := range mdLookupTables {
			umum.RegisterLookup(t.name, umum.LookupFunc{
				AnyPermission: []string{"master.view", "master.manage"},
				Fn:            func(ctx context.Context, q umum.LookupQuery) (umum.LookupPage, error) { return mdLookupList(ctx, t, q) },
			})
		}
	})
}

func mdLookupList(ctx context.Context, t mdLookupTable, q umum.LookupQuery) (umum.LookupPage, error) {
	d := mdLookupDB.Load()
	if d == nil {
		return umum.LookupPage{}, apperr.Internal(context.Canceled)
	}
	offset := 0
	if q.Cursor != "" {
		n, err := strconv.Atoi(q.Cursor)
		if err != nil || n < 0 {
			return umum.LookupPage{}, apperr.BadRequest("Cursor tidak valid.")
		}
		offset = n
	}
	// Nama tabel/ekspresi berasal dari konstanta di atas (bukan input), sehingga aman disisipkan.
	where := ` WHERE farm_id = $1 AND is_active`
	args := []any{q.FarmID}
	if len(q.IDs) > 0 {
		args = append(args, q.IDs)
		where += ` AND id::text = ANY($2)`
	} else {
		if q.Q != "" {
			args = append(args, "%"+mdEscapeLike(q.Q)+"%")
			where += ` AND name ILIKE $` + strconv.Itoa(len(args)) + ` ESCAPE '\'`
		}
		if len(q.ExcludeIDs) > 0 {
			args = append(args, q.ExcludeIDs)
			where += ` AND NOT (id::text = ANY($` + strconv.Itoa(len(args)) + `))`
		}
	}
	var total int
	if err := d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM `+t.table+where, args...).Scan(&total); err != nil {
		return umum.LookupPage{}, apperr.Internal(err)
	}
	rows, err := d.Q(ctx).Query(ctx, `SELECT id::text, name, `+t.sublabel+` FROM `+t.table+where+
		` ORDER BY lower(name), id LIMIT `+strconv.Itoa(q.Limit+1)+` OFFSET `+strconv.Itoa(offset), args...)
	if err != nil {
		return umum.LookupPage{}, apperr.Internal(err)
	}
	defer rows.Close()
	page := umum.LookupPage{Items: []umum.LookupItem{}, Total: total}
	for rows.Next() {
		var it umum.LookupItem
		if err := rows.Scan(&it.ID, &it.Label, &it.Sublabel); err != nil {
			return umum.LookupPage{}, apperr.Internal(err)
		}
		page.Items = append(page.Items, it)
	}
	if err := rows.Err(); err != nil {
		return umum.LookupPage{}, apperr.Internal(err)
	}
	if len(page.Items) > q.Limit {
		page.Items = page.Items[:q.Limit]
		page.NextCursor = strconv.Itoa(offset + q.Limit)
	}
	return page, nil
}

func mdEscapeLike(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if c := s[i]; c == '\\' || c == '%' || c == '_' {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(out)
}
