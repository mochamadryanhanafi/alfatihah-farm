package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"afms-api/internal/platform/db"
)

// PurgeDemoReport adalah hasil PurgeDemoFarm (dry-run maupun commit).
type PurgeDemoReport struct {
	FarmFound    bool
	Committed    bool
	Rows         map[string]int64 // tabel → jumlah baris milik Farm Contoh
	TotalRows    int64
	Members      int64 // akses pengguna ke Farm Contoh (farm_members)
	DemoUsers    int64 // akun pemilik data contoh (@afms.test, nonaktif) yang dihapus/akan dihapus
	KeptUsers    []string
	FarmsDeleted int64
}

// errPurgeStuck dipakai bila ada tabel yang tidak bisa dikosongkan (mis. dirujuk tabel tanpa kolom farm_id).
var errPurgeStuck = errors.New("purge Farm Contoh macet")

// PurgeDemoFarm menghapus farm "Farm Contoh" (DevFarmID, hasil `seed-demo`) beserta SELURUH datanya, lalu akun
// pemilik data contoh (@afms.test, nonaktif) yang tidak lagi menjadi anggota farm mana pun. Farm lain tidak
// disentuh: setiap DELETE dibatasi farm_id = DevFarmID. Menolak bila nama farm bukan "Farm Contoh".
//
// Tabel tidak memakai ON DELETE CASCADE, jadi penghapusan dilakukan per tabel ber-kolom farm_id dalam beberapa
// putaran (savepoint per tabel): tabel anak terhapus lebih dulu, tabel induk menyusul pada putaran berikutnya.
// Seluruhnya satu transaksi — gagal di tengah = tidak ada yang terhapus.
func PurgeDemoFarm(ctx context.Context, d *db.DB, commit bool) (PurgeDemoReport, error) {
	rep := PurgeDemoReport{Rows: map[string]int64{}}
	run := func(ctx context.Context) error {
		q := d.Q(ctx)
		var name string
		err := q.QueryRow(ctx, `SELECT name FROM farms WHERE id = $1`, DevFarmID).Scan(&name)
		if db.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if name != "Farm Contoh" {
			return fmt.Errorf("farm %s bernama %q, bukan \"Farm Contoh\" — dibatalkan demi keamanan", DevFarmID, name)
		}
		rep.FarmFound = true

		tables, err := farmScopedTables(ctx, q)
		if err != nil {
			return err
		}
		for _, t := range tables {
			var n int64
			if err := q.QueryRow(ctx, fmt.Sprintf(`SELECT count(*) FROM %q WHERE farm_id = $1`, t), DevFarmID).Scan(&n); err != nil {
				return fmt.Errorf("hitung %s: %w", t, err)
			}
			if n > 0 {
				rep.Rows[t] = n
				rep.TotalRows += n
			}
		}
		rep.Members = rep.Rows["farm_members"]
		if err := q.QueryRow(ctx, `SELECT count(*) FROM users u WHERE lower(u.email) LIKE '%@afms.test' AND NOT u.is_active
			AND NOT EXISTS (SELECT 1 FROM farm_members m WHERE m.user_id = u.id AND m.farm_id <> $1)`, DevFarmID).Scan(&rep.DemoUsers); err != nil {
			return err
		}
		if !commit {
			return nil
		}

		// Tabel anak TANPA farm_id (mis. task_assignees) yang merujuk baris Farm Contoh dihapus lebih dulu.
		scoped := map[string]bool{}
		for _, t := range tables {
			scoped[t] = true
		}
		for t := range rep.Rows {
			sel := fmt.Sprintf(`SELECT {cols} FROM %q WHERE farm_id = $1`, t)
			if err := purgeUnscopedChildren(ctx, q, t, sel, scoped, 0); err != nil {
				return err
			}
		}

		// Hapus berputar: tabel yang masih dirujuk tabel lain gagal (savepoint dikembalikan) lalu dicoba lagi.
		pending := make([]string, 0, len(rep.Rows))
		for t := range rep.Rows {
			pending = append(pending, t)
		}
		sort.Strings(pending)
		var lastErr error
		for len(pending) > 0 {
			var next []string
			for _, t := range pending {
				if _, err := q.Exec(ctx, `SAVEPOINT purge_demo`); err != nil {
					return err
				}
				if _, err := q.Exec(ctx, fmt.Sprintf(`DELETE FROM %q WHERE farm_id = $1`, t), DevFarmID); err != nil {
					if _, rbErr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT purge_demo`); rbErr != nil {
						return rbErr
					}
					lastErr = fmt.Errorf("%s: %w", t, err)
					next = append(next, t)
					continue
				}
				if _, err := q.Exec(ctx, `RELEASE SAVEPOINT purge_demo`); err != nil {
					return err
				}
			}
			if len(next) == len(pending) {
				// Macet karena siklus FK antar tabel tersisa (mis. livestock ↔ quarantines): kosongkan kolom FK
				// yang boleh NULL di antara tabel tersisa (baris Farm Contoh saja), lalu coba lagi.
				broke, err := breakFKCycles(ctx, q, next)
				if err != nil {
					return err
				}
				if !broke {
					return fmt.Errorf("%w; tabel tersisa %v; galat terakhir: %v", errPurgeStuck, next, lastErr)
				}
			}
			pending = next
		}

		tag, err := q.Exec(ctx, `DELETE FROM farms WHERE id = $1`, DevFarmID)
		if err != nil {
			return fmt.Errorf("hapus farm: %w", err)
		}
		rep.FarmsDeleted = tag.RowsAffected()

		// Akun pemilik data contoh: nonaktif & tanpa keanggotaan tersisa. Yang masih dirujuk data lain dibiarkan.
		rows, err := q.Query(ctx, `SELECT u.id, u.email FROM users u WHERE lower(u.email) LIKE '%@afms.test' AND NOT u.is_active
			AND NOT EXISTS (SELECT 1 FROM farm_members m WHERE m.user_id = u.id) ORDER BY u.email`)
		if err != nil {
			return err
		}
		type user struct{ id, email string }
		var users []user
		for rows.Next() {
			var u user
			if err := rows.Scan(&u.id, &u.email); err != nil {
				rows.Close()
				return err
			}
			users = append(users, u)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		rep.DemoUsers = 0
		for _, u := range users {
			if _, err := q.Exec(ctx, `SAVEPOINT purge_user`); err != nil {
				return err
			}
			if _, err := q.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, u.id); err != nil {
				if _, rbErr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT purge_user`); rbErr != nil {
					return rbErr
				}
				rep.KeptUsers = append(rep.KeptUsers, u.email)
				continue
			}
			if _, err := q.Exec(ctx, `DELETE FROM users WHERE id = $1`, u.id); err != nil {
				if _, rbErr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT purge_user`); rbErr != nil {
					return rbErr
				}
				rep.KeptUsers = append(rep.KeptUsers, u.email)
				continue
			}
			if _, err := q.Exec(ctx, `RELEASE SAVEPOINT purge_user`); err != nil {
				return err
			}
			rep.DemoUsers++
		}
		rep.Committed = true
		return nil
	}
	if commit {
		return rep, d.InTx(ctx, run)
	}
	return rep, run(ctx)
}

// farmScopedTables: semua tabel (skema public) yang punya kolom farm_id, kecuali farms sendiri.
func farmScopedTables(ctx context.Context, q db.Querier) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT c.table_name FROM information_schema.columns c
		JOIN information_schema.tables t ON t.table_schema = c.table_schema AND t.table_name = c.table_name
		WHERE c.table_schema = 'public' AND c.column_name = 'farm_id' AND t.table_type = 'BASE TABLE' AND c.table_name <> 'farms'
		ORDER BY c.table_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// purgeUnscopedChildren menghapus baris tabel anak TANPA kolom farm_id yang (lewat FK) merujuk baris induk terpilih.
// parentSel = SELECT berpenanda {cols} yang memilih baris induk milik Farm Contoh. Rekursif untuk cucu tanpa farm_id.
func purgeUnscopedChildren(ctx context.Context, q db.Querier, parent, parentSel string, scoped map[string]bool, depth int) error {
	if depth > 5 {
		return fmt.Errorf("%w: rantai FK tanpa farm_id terlalu dalam di bawah %s", errPurgeStuck, parent)
	}
	rows, err := q.Query(ctx, `SELECT cl.relname, array_agg(ca.attname::text ORDER BY k.ord), array_agg(pa.attname::text ORDER BY k.ord)
		FROM pg_constraint c
		JOIN pg_class cl ON cl.oid = c.conrelid
		CROSS JOIN LATERAL unnest(c.conkey, c.confkey) WITH ORDINALITY AS k(ck, pk, ord)
		JOIN pg_attribute ca ON ca.attrelid = c.conrelid AND ca.attnum = k.ck
		JOIN pg_attribute pa ON pa.attrelid = c.confrelid AND pa.attnum = k.pk
		WHERE c.contype = 'f' AND c.confrelid = $1::regclass
		GROUP BY c.oid, cl.relname ORDER BY cl.relname`, parent)
	if err != nil {
		return fmt.Errorf("FK ke %s: %w", parent, err)
	}
	type fk struct {
		child              string
		childCols, refCols []string
	}
	var fks []fk
	for rows.Next() {
		var f fk
		if err := rows.Scan(&f.child, &f.childCols, &f.refCols); err != nil {
			rows.Close()
			return err
		}
		if !scoped[f.child] && f.child != parent {
			fks = append(fks, f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, f := range fks {
		match := "(" + quoteCols(f.childCols) + ") IN (" + strings.ReplaceAll(parentSel, "{cols}", quoteCols(f.refCols)) + ")"
		childSel := fmt.Sprintf(`SELECT {cols} FROM %q WHERE `, f.child) + match
		if err := purgeUnscopedChildren(ctx, q, f.child, childSel, scoped, depth+1); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, fmt.Sprintf(`DELETE FROM %q WHERE `, f.child)+match, DevFarmID); err != nil {
			return fmt.Errorf("hapus %s (anak %s): %w", f.child, parent, err)
		}
	}
	return nil
}

func quoteCols(cols []string) string {
	q := make([]string, len(cols))
	for i, c := range cols {
		q[i] = fmt.Sprintf("%q", c)
	}
	return strings.Join(q, ", ")
}

// breakFKCycles mengosongkan (SET NULL) kolom FK yang boleh NULL dari satu tabel tersisa ke tabel tersisa lain,
// hanya pada baris Farm Contoh. Kolom farm_id pada FK komposit tidak diubah (FK MATCH SIMPLE tidak diperiksa bila
// salah satu kolomnya NULL). UPDATE yang ditolak CHECK/trigger dilewati. true = ada baris yang diubah.
func breakFKCycles(ctx context.Context, q db.Querier, tables []string) (bool, error) {
	rows, err := q.Query(ctx, `SELECT cl.relname, array_agg(ca.attname::text ORDER BY k.ord), bool_and(NOT ca.attnotnull OR ca.attname = 'farm_id')
		FROM pg_constraint c
		JOIN pg_class cl ON cl.oid = c.conrelid
		JOIN pg_class pc ON pc.oid = c.confrelid
		CROSS JOIN LATERAL unnest(c.conkey) WITH ORDINALITY AS k(ck, ord)
		JOIN pg_attribute ca ON ca.attrelid = c.conrelid AND ca.attnum = k.ck
		WHERE c.contype = 'f' AND c.conrelid <> c.confrelid
		  AND cl.relname = ANY($1) AND pc.relname = ANY($1)
		GROUP BY c.oid, cl.relname ORDER BY cl.relname`, tables)
	if err != nil {
		return false, err
	}
	type fk struct {
		child    string
		cols     []string
		nullable bool
	}
	var fks []fk
	for rows.Next() {
		var f fk
		if err := rows.Scan(&f.child, &f.cols, &f.nullable); err != nil {
			rows.Close()
			return false, err
		}
		fks = append(fks, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	broke := false
	for _, f := range fks {
		var set, notNull []string
		for _, c := range f.cols {
			if c == "farm_id" {
				continue
			}
			set = append(set, fmt.Sprintf("%q = NULL", c))
			notNull = append(notNull, fmt.Sprintf("%q IS NOT NULL", c))
		}
		if !f.nullable || len(set) == 0 {
			continue
		}
		if _, err := q.Exec(ctx, `SAVEPOINT purge_cycle`); err != nil {
			return false, err
		}
		tag, err := q.Exec(ctx, fmt.Sprintf(`UPDATE %q SET %s WHERE farm_id = $1 AND (%s)`, f.child,
			strings.Join(set, ", "), strings.Join(notNull, " OR ")), DevFarmID)
		if err != nil {
			if _, rbErr := q.Exec(ctx, `ROLLBACK TO SAVEPOINT purge_cycle`); rbErr != nil {
				return false, rbErr
			}
			continue
		}
		if _, err := q.Exec(ctx, `RELEASE SAVEPOINT purge_cycle`); err != nil {
			return false, err
		}
		if tag.RowsAffected() > 0 {
			broke = true
		}
	}
	return broke, nil
}
