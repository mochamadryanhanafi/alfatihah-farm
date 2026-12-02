package app

import (
	"context"

	"afms-api/internal/platform/db"
)

// seedUmum mengisi data contoh dev: kontak admin farm dan beberapa notifikasi (idempoten; hanya tabel milik umum).
// ID mengikuti dummy-data/01-inti-umum; waktu relatif terhadap saat seed agar tetap terlihat (retensi 90 hari).
func seedUmum(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO farm_admin_contacts (farm_id, name, phone) VALUES ($1, 'Admin Farm Contoh', '0812 0000 0099')
		ON CONFLICT (farm_id) DO NOTHING`, DevFarmID); err != nil {
		return err
	}
	seeds := []struct {
		id, typ, severity, title, message, plain, perm, screen, targetID, params, ago, targetPerm string
	}{
		{"01930000-0000-7000-8000-000000007201", "invoice_overdue", "important", "Invoice jatuh tempo: INV-2026-10-0019",
			"PT Aqiqah Berkah Nusantara · sisa Rp 5.600.000 · terlambat 19 hari.", "PT Aqiqah Berkah Nusantara · terlambat 19 hari.",
			"invoice.view", "AFMS-510", "01930000-0000-7000-8000-000000007101", `{}`, "1 hour", ""},
		{"01930000-0000-7000-8000-000000007203", "weight_anomaly", "warning", "Bobot tidak wajar: DMB-0142",
			"Bobot berubah dari 38,5 kg menjadi 30,0 kg. Mohon verifikasi.", "",
			"weighing.view", "AFMS-102", "01930000-0000-7000-8000-000000001037", `{"tab":"weight"}`, "4 hours", ""},
		{"01930000-0000-7000-8000-000000007204", "livestock_sick", "warning", "Ternak sakit: DMB-0167",
			"Gejala: nafsu makan turun.", "",
			"health.view", "AFMS-111", "01930000-0000-7000-8000-000000007601", `{}`, "5 hours", ""},
		{"01930000-0000-7000-8000-000000007205", "feed_stock_low", "warning", "Stok pakan menipis: CF",
			"Stok 300 kg di bawah minimum 500 kg.", "",
			"feed.view", "AFMS-302", "01930000-0000-7000-8000-000000007411", `{}`, "8 hours", ""},
		{"01930000-0000-7000-8000-000000007206", "handover_variance", "warning", "Variance Serah Terima Shift: Kandang 2",
			"Expected vs actual berbeda 1 ekor.", "",
			"variance.view", "AFMS-209", "01930000-0000-7000-8000-000000007401", `{}`, "1 day", "handover.view"},
		{"01930000-0000-7000-8000-000000007207", "livestock_death", "important", "Kematian ternak: DMB-0075",
			"Penyebab: kembung. Estimasi kerugian Rp 3.850.000.", "Penyebab: kembung.",
			"mortality.view", "AFMS-119", "01930000-0000-7000-8000-000000007611", `{}`, "2 days", ""},
	}
	for _, s := range seeds {
		var plain any
		if s.plain != "" {
			plain = s.plain
		}
		if _, err := q.Exec(ctx, `INSERT INTO notifications (id, farm_id, type, severity, title, message, message_plain, required_permission,
				target_screen, target_id, target_params, created_at, target_permission)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, now() - $12::interval, NULLIF($13::text, ''))
			ON CONFLICT (id) DO NOTHING`,
			s.id, DevFarmID, s.typ, s.severity, s.title, s.message, plain, s.perm, s.screen, s.targetID, s.params, s.ago, s.targetPerm); err != nil {
			return err
		}
	}
	return nil
}
