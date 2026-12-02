package app

import (
	"context"
	"fmt"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// DevFarmID adalah farm contoh pada mode dev.
const DevFarmID = "01930000-0000-7000-8000-000000000001"

// Kategori biaya contoh (mode dev).
const (
	DevCategoryOperational = "01930000-0000-7000-8000-0000000000c1"
	DevCategoryTransport   = "01930000-0000-7000-8000-0000000000c2"
)

// Izin contoh per peran — salinan RBAC.md §2 di spesifikasi aplikasi. Hanya untuk data dev;
// di produksi peran dan izin dikelola di web (tabel roles/role_permissions).
var devRoles = map[string]struct {
	Label string
	Perms []string
}{
	"super_admin":  {"Super Admin", []string{"*"}},
	"farm_manager": {"Farm Manager", []string{"dashboard.view", "livestock.*", "weighing.*", "health.*", "mortality.*", "farm.*", "transfer.*", "handover.*", "feed.*", "batch.*", "slaughter.*", "carcass.view", "inventory.view", "variance.*", "report.*", "scan.use", "exit.*", "master.view", "master.manage", "partner.view", "customer.view", "employee.*", "task.*", "performance.*", "payroll.view"}},
	"abk":          {"ABK / Anak Kandang", []string{"dashboard.view", "livestock.view", "weighing.*", "health.view", "health.manage", "mortality.view", "mortality.manage", "farm.view", "transfer.view", "transfer.manage", "transfer.receive", "handover.*", "feed.*", "scan.use", "exit.view", "exit.manage", "employee.view", "task.view", "task.manage", "performance.view"}},
	"finance":      {"Finance / Admin", []string{"dashboard.view", "livestock.view", "customer.*", "sales.*", "invoice.*", "payment.*", "shipment.*", "partner.*", "settlement.*", "finance.*", "period.view", "period.manage", "report.*", "variance.view", "variance.manage", "master.view", "batch.view", "inventory.view", "scan.use", "employee.view", "performance.view", "payroll.*"}},
}

var devUsers = []struct{ id, name, email, role string }{
	{"01930000-0000-7000-8000-0000000000a1", "Super Admin Contoh", "superadmin@afms.test", "super_admin"},
	{"01930000-0000-7000-8000-0000000000a2", "Farm Manager Contoh", "manager@afms.test", "farm_manager"},
	{"01930000-0000-7000-8000-0000000000a3", "ABK Contoh", "abk@afms.test", "abk"},
	{"01930000-0000-7000-8000-0000000000a4", "Finance Contoh", "finance@afms.test", "finance"},
}

// SeedDev membuat farm, peran, akun, dan kategori biaya contoh. Idempoten: aman dijalankan tiap start.
// Tanpa kata sandi (AFMS_DEV_PASSWORD) tidak ada akun yang dibuat (tidak ada kredensial bawaan di kode);
// mengganti kata sandi memperbarui hash akun contoh.
func SeedDev(ctx context.Context, d *db.DB, password string) (accounts int, err error) {
	var hash string
	if password != "" {
		if hash, err = auth.HashPassword(password); err != nil {
			return 0, err
		}
	}
	err = d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		if _, err := q.Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Contoh', 'Contoh') ON CONFLICT (id) DO NOTHING`, DevFarmID); err != nil {
			return err
		}
		roleIDs := map[string]string{}
		for code, r := range devRoles {
			var rid string
			if err := q.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $3, $4)
				ON CONFLICT (code) DO UPDATE SET label = EXCLUDED.label, can_manage_on_web = EXCLUDED.can_manage_on_web RETURNING id`,
				id.New(), code, r.Label, code != "abk").Scan(&rid); err != nil {
				return err
			}
			roleIDs[code] = rid
			if _, err := q.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, rid); err != nil {
				return err
			}
			for _, p := range r.Perms {
				if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, p); err != nil {
					return err
				}
			}
		}
		if _, err := q.Exec(ctx, `INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $3, 'Operasional Kandang', 'operational'), ($2, $3, 'Transport', 'transport')
			ON CONFLICT (id) DO NOTHING`, DevCategoryOperational, DevCategoryTransport, DevFarmID); err != nil {
			return err
		}
		if password == "" {
			return seedAll(ctx, d)
		}
		for _, u := range devUsers {
			if _, err := q.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)
				ON CONFLICT (lower(email)) DO UPDATE SET password_hash = EXCLUDED.password_hash`, u.id, u.name, u.email, hash); err != nil {
				return err
			}
			if _, err := q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) SELECT $1, id, $3 FROM users WHERE lower(email) = lower($2)
				ON CONFLICT (farm_id, user_id) DO UPDATE SET role_id = EXCLUDED.role_id, is_active = true`, DevFarmID, u.email, roleIDs[u.role]); err != nil {
				return err
			}
			accounts++
		}
		// Data contoh tiap domain (setelah akun contoh ada: ada yang merujuk user/farm).
		return seedAll(ctx, d)
	})
	if err != nil {
		return 0, fmt.Errorf("seed dev: %w", err)
	}
	return accounts, nil
}
