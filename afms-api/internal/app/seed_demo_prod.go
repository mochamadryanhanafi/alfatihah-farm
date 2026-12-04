package app

import (
	"context"
	"fmt"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// DemoSeedResult merangkum hasil SeedDemoIntoExisting.
type DemoSeedResult struct {
	FarmCreated   bool
	RolesCreated  int
	GrantedUsers  int
	RealUsersSeen int
}

// SeedDemoIntoExisting memuat data contoh ke basis data YANG SUDAH BERISI (produksi) sebagai farm terpisah
// "Farm Contoh" (DevFarmID), tanpa menyentuh farm asli.
//
// Bedanya dengan SeedDev (mode dev):
//   - tidak membuat akun contoh yang bisa login: pemilik data contoh (superadmin@/manager@/abk@/finance@afms.test)
//     dibuat NONAKTIF dengan kata sandi acak yang dibuang; mereka hanya ada agar rujukan data contoh terpenuhi;
//   - tidak menimpa izin peran yang sudah ada: peran dibuat hanya bila belum ada;
//   - semua pengguna aktif yang sudah ada dijadikan anggota Farm Contoh dengan peran yang sama seperti di farm
//     mereka, sehingga pengalih farm di web/aplikasi menampilkan "Farm Contoh" tanpa kata sandi baru.
//
// Idempoten. Penghapusan data contoh TIDAK disediakan (banyak tabel merujuk farm tanpa cascade).
func SeedDemoIntoExisting(ctx context.Context, d *db.DB) (DemoSeedResult, error) {
	var res DemoSeedResult
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		tag, err := q.Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Contoh', 'Contoh') ON CONFLICT (id) DO NOTHING`, DevFarmID)
		if err != nil {
			return err
		}
		res.FarmCreated = tag.RowsAffected() == 1

		roleIDs := map[string]string{}
		for code, r := range devRoles {
			var rid string
			err := q.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $3, $4)
				ON CONFLICT (code) DO NOTHING RETURNING id`, id.New(), code, r.Label, code != "abk").Scan(&rid)
			switch {
			case err == nil:
				res.RolesCreated++
				for _, p := range r.Perms {
					if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, p); err != nil {
						return err
					}
				}
			case db.IsNoRows(err):
				if err := q.QueryRow(ctx, `SELECT id FROM roles WHERE code = $1`, code).Scan(&rid); err != nil {
					return err
				}
			default:
				return err
			}
			roleIDs[code] = rid
		}
		if _, err := q.Exec(ctx, `INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $3, 'Operasional Kandang', 'operational'), ($2, $3, 'Transport', 'transport')
			ON CONFLICT (id) DO NOTHING`, DevCategoryOperational, DevCategoryTransport, DevFarmID); err != nil {
			return err
		}

		// Pemilik data contoh: nonaktif, kata sandi acak yang tidak disimpan di mana pun.
		pw, err := randomPassword()
		if err != nil {
			return err
		}
		hash, err := auth.HashPassword(pw)
		if err != nil {
			return err
		}
		for _, u := range devUsers {
			if _, err := q.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash, is_active) VALUES ($1, $2, $2, $3, $4, false)
				ON CONFLICT (lower(email)) DO NOTHING`, u.id, u.name, u.email, hash); err != nil {
				return err
			}
			if _, err := q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) SELECT $1, id, $3 FROM users WHERE lower(email) = lower($2)
				ON CONFLICT (farm_id, user_id) DO NOTHING`, DevFarmID, u.email, roleIDs[u.role]); err != nil {
				return err
			}
		}

		if err := seedAll(ctx, d); err != nil {
			return err
		}

		// Beri akses ke pengguna nyata (aktif, bukan pemilik data contoh) dengan peran yang sama seperti di farm mereka.
		if err := q.QueryRow(ctx, `SELECT count(*) FROM users WHERE is_active AND lower(email) NOT LIKE '%@afms.test'`).Scan(&res.RealUsersSeen); err != nil {
			return err
		}
		granted, err := q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id)
			SELECT DISTINCT ON (fm.user_id) $1, fm.user_id, fm.role_id
			FROM farm_members fm JOIN users u ON u.id = fm.user_id
			WHERE fm.is_active AND fm.farm_id <> $1 AND u.is_active AND lower(u.email) NOT LIKE '%@afms.test'
			ORDER BY fm.user_id, fm.farm_id
			ON CONFLICT (farm_id, user_id) DO NOTHING`, DevFarmID)
		if err != nil {
			return err
		}
		res.GrantedUsers = int(granted.RowsAffected())
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("seed demo: %w", err)
	}
	return res, nil
}
