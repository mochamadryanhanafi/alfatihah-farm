package app

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/masterdata"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/rbac"
)

// Isi Master Obat dan Jenis Hewan & Harga dari catatan farm (data-real/staging/medicines.csv + animal-types.csv).
//
// Pilihan obat di form Kesehatan dibaca dari item STOK berkategori obat, bukan dari Master Obat. Karena itu tiap obat
// dibuat di dua tempat: item stok (stok 0) dan Master Obat yang tertaut ke item itu.
// Hanya MENAMBAH: nama atau ejaan lain yang sudah ada dilewati; harga yang sudah ada tidak diubah. Satu transaksi;
// pratinjau = dijalankan lalu dibatalkan.

// ImportRealMedicineRow — satu baris medicines.csv.
type ImportRealMedicineRow struct {
	Name, Unit string
	Aliases    []string // ejaan lain di catatan farm
	Notes      string
}

// ImportRealAnimalTypeRow — satu baris animal-types.csv.
type ImportRealAnimalTypeRow struct {
	Name, Basis string
	Price       int64
}

// ImportRealMastersReport — hasil pratinjau / commit.
type ImportRealMastersReport struct {
	Committed        bool
	CategoryCreated  string
	ItemsCreated     []string
	ItemsExisting    []string
	MedicinesCreated []string
	MedicinesExist   []string
	PricesCreated    []string
	PricesExist      []string
	Warnings         []string // item sudah ada tetapi tidak akan muncul di pilihan Kesehatan
}

var errMastersDryRun = errors.New("pratinjau import-real-masters: rollback")

func readMastersCSV(path string, header ...string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 || strings.TrimPrefix(strings.Join(recs[0], ","), "\ufeff") != strings.Join(header, ",") {
		return nil, fmt.Errorf("%s: header harus %s", path, strings.Join(header, ","))
	}
	for _, r := range recs[1:] {
		for i := range r {
			r[i] = strings.TrimSpace(r[i])
		}
	}
	return recs[1:], nil
}

// ParseImportRealMedicinesCSV membaca CSV name,unit,aliases,notes. Nama dan ejaan lain harus unik di seluruh berkas.
func ParseImportRealMedicinesCSV(path string) ([]ImportRealMedicineRow, error) {
	recs, err := readMastersCSV(path, "name", "unit", "aliases", "notes")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []ImportRealMedicineRow
	for i, r := range recs {
		row := ImportRealMedicineRow{Name: r[0], Unit: r[1], Notes: r[3]}
		if row.Name == "" || row.Unit == "" {
			return nil, fmt.Errorf("%s baris %d: nama dan satuan wajib diisi", path, i+2)
		}
		for _, a := range strings.Split(r[2], ";") {
			if a = strings.TrimSpace(a); a != "" {
				row.Aliases = append(row.Aliases, a)
			}
		}
		for _, n := range append([]string{row.Name}, row.Aliases...) {
			if k := strings.ToLower(n); seen[k] {
				return nil, fmt.Errorf("%s baris %d: %q tertulis dua kali", path, i+2, n)
			} else {
				seen[k] = true
			}
		}
		out = append(out, row)
	}
	return out, nil
}

// ParseImportRealAnimalTypesCSV membaca CSV name,price_basis,price (rupiah bulat).
func ParseImportRealAnimalTypesCSV(path string) ([]ImportRealAnimalTypeRow, error) {
	recs, err := readMastersCSV(path, "name", "price_basis", "price")
	if err != nil {
		return nil, err
	}
	var out []ImportRealAnimalTypeRow
	for i, r := range recs {
		price, err := strconv.ParseInt(r[2], 10, 64)
		if err != nil || price <= 0 {
			return nil, fmt.Errorf("%s baris %d: harga %q harus angka bulat lebih dari 0", path, i+2, r[2])
		}
		if r[0] == "" || (r[1] != "per_kg" && r[1] != "per_head") {
			return nil, fmt.Errorf("%s baris %d: nama wajib diisi dan dasar harga harus per_kg atau per_head", path, i+2)
		}
		out = append(out, ImportRealAnimalTypeRow{Name: r[0], Basis: r[1], Price: price})
	}
	return out, nil
}

// ImportRealMasters menjalankan pengisian; actorEmail = akun aktif farm itu (dicatat di audit).
func ImportRealMasters(ctx context.Context, d *db.DB, farmID, actorEmail string, meds []ImportRealMedicineRow, animals []ImportRealAnimalTypeRow, commit bool) (*ImportRealMastersReport, error) {
	rep := &ImportRealMastersReport{}
	master := masterdata.NewService(d)
	stock := kandang.NewService(kandang.Deps{DB: d})
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var actorID, actorName string
		if err := q.QueryRow(ctx, `SELECT u.id::text, u.display_name FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
			WHERE lower(u.email) = lower($2) AND u.is_active`, farmID, actorEmail).Scan(&actorID, &actorName); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("akun %q tidak ditemukan atau bukan anggota aktif farm ini", actorEmail)
			}
			return err
		}
		p := &auth.Principal{UserID: actorID, Name: actorName, FarmID: farmID, Permissions: rbac.NewSet("*")}
		ctx = auth.WithPrincipal(ctx, p)

		create := func(key string, fields map[string]any) (string, error) {
			body := map[string]json.RawMessage{}
			for k, v := range fields {
				b, err := json.Marshal(v)
				if err != nil {
					return "", err
				}
				body[k] = b
			}
			rec, _, err := master.Create(ctx, p, key, body)
			if err != nil {
				return "", fmt.Errorf("%s %v: %w", key, fields["name"], err)
			}
			rid, _ := rec["id"].(string)
			return rid, nil
		}
		label := func(want, found string) string {
			if strings.EqualFold(want, found) {
				return want
			}
			return want + " (sudah ada sebagai " + found + ")"
		}

		var catID string
		if len(meds) > 0 {
			err := q.QueryRow(ctx, `SELECT id::text FROM stock_categories WHERE farm_id = $1 AND kind = 'medicine' AND is_active ORDER BY sort_order, name LIMIT 1`, farmID).Scan(&catID)
			if db.IsNoRows(err) {
				if catID, err = create("stock-categories", map[string]any{"name": "Obat", "kind": "medicine"}); err != nil {
					return err
				}
				rep.CategoryCreated = "Obat"
			} else if err != nil {
				return err
			}
		}
		for _, m := range meds {
			names := []string{strings.ToLower(m.Name)}
			for _, a := range m.Aliases {
				names = append(names, strings.ToLower(a))
			}
			// Nama persis didahulukan, baru ejaan lain.
			var itemID, found, kind, status string
			err := q.QueryRow(ctx, `SELECT i.id::text, i.name, c.kind, i.status FROM stock_items i JOIN stock_categories c ON c.id = i.category_id
				WHERE i.farm_id = $1 AND lower(i.name) = ANY($2) ORDER BY lower(i.name) <> $3, i.name LIMIT 1`, farmID, names, names[0]).Scan(&itemID, &found, &kind, &status)
			switch {
			case db.IsNoRows(err):
				set := func(v string) kandang.Opt[string] { return kandang.Opt[string]{Set: true, Value: v} }
				v, err := stock.CreateItem(ctx, p, kandang.ItemInput{Name: set(m.Name), CategoryID: set(catID), Unit: set(m.Unit), MinQty: set("0"), Status: set("active")})
				if err != nil {
					return fmt.Errorf("item stok %q: %w", m.Name, err)
				}
				itemID = v.ID
				rep.ItemsCreated = append(rep.ItemsCreated, m.Name+" ("+m.Unit+")")
			case err != nil:
				return err
			default:
				rep.ItemsExisting = append(rep.ItemsExisting, label(m.Name, found))
				if kind != "medicine" || status != "active" {
					rep.Warnings = append(rep.Warnings, found+": item stok sudah ada tetapi nonaktif atau kategorinya bukan Obat, jadi tidak muncul di Kesehatan")
				}
			}

			err = q.QueryRow(ctx, `SELECT name FROM medicines WHERE farm_id = $1 AND lower(name) = ANY($2) ORDER BY lower(name) <> $3, name LIMIT 1`, farmID, names, names[0]).Scan(&found)
			if err == nil {
				rep.MedicinesExist = append(rep.MedicinesExist, label(m.Name, found))
				continue
			}
			if !db.IsNoRows(err) {
				return err
			}
			var notes []string
			if len(m.Aliases) > 0 {
				notes = append(notes, "Ejaan lain di catatan farm: "+strings.Join(m.Aliases, ", ")+".")
			}
			if m.Notes != "" {
				notes = append(notes, m.Notes+".")
			}
			fields := map[string]any{"name": m.Name, "unit": m.Unit, "stock_item_id": itemID}
			if len(notes) > 0 {
				fields["notes"] = strings.Join(notes, " ")
			}
			if _, err := create("medicines", fields); err != nil {
				return err
			}
			rep.MedicinesCreated = append(rep.MedicinesCreated, m.Name)
		}

		for _, a := range animals {
			var exists bool
			if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM animal_types WHERE farm_id = $1 AND lower(name) = lower($2))`, farmID, a.Name).Scan(&exists); err != nil {
				return err
			}
			if exists {
				rep.PricesExist = append(rep.PricesExist, a.Name)
				continue
			}
			if _, err := create("animal-types", map[string]any{"name": a.Name, "default_price_basis": a.Basis, "default_price_amount": a.Price}); err != nil {
				return err
			}
			per := "per kg"
			if a.Basis == "per_head" {
				per = "per ekor"
			}
			rep.PricesCreated = append(rep.PricesCreated, fmt.Sprintf("%s: Rp %d %s", a.Name, a.Price, per))
		}
		if !commit {
			return errMastersDryRun
		}
		return nil
	})
	if errors.Is(err, errMastersDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}
