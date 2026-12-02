package app

import (
	"context"
	"fmt"

	"afms-api/internal/modules/tim"
	"afms-api/internal/platform/db"
)

// Seed dev modul Tim Kandang: kecil tetapi koheren (jabatan, kandang/blok, 8 ABK, penempatan, perpindahan, tugas
// berbagai status, kehadiran, gaji Oktober). ID mengikuti dummy-data/_shared.json bila ada. Idempoten
// (ON CONFLICT DO NOTHING); hanya menyentuh tabel milik modul ini + menautkan akun ABK contoh di farm_members.
// Gaji berstatus paid di seed TIDAK ikut memposting biaya (hanya endpoint pay yang memposting).

func tid(n int) string { return fmt.Sprintf("01930000-0000-7000-8000-%012d", n) }

const (
	timUserManager = "01930000-0000-7000-8000-0000000000a2"
	timUserABK     = "01930000-0000-7000-8000-0000000000a3"
)

type seedEmp struct {
	id                int
	name, nick, phone string
	status            string
	position          int
	join              string
	pen, block        int // 0 = belum ditempatkan
	shift, since      string
	base, inc, ded    int64
}

type seedTask struct {
	n                 int // urutan; id = tid(52000+n)
	number, title     string
	template          int // 0 = tulis sendiri
	category          int
	date, status      string
	pen, block        int
	pic               int
	assistants        []int
	startedAt, doneAt string // RFC3339 atau kosong
	onTime            *bool
	note              string
	events            []seedEvent
}

type seedEvent struct{ event, at, actor, note string }

func boolp(b bool) *bool { return &b }

func seedTim(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID
	exec := func(sql string, args ...any) error {
		_, err := q.Exec(ctx, sql, args...)
		return err
	}

	// Jabatan.
	for _, p := range []struct {
		id   int
		name string
	}{{50501, "ABK kandang"}, {50502, "Tim cold storage"}} {
		if err := exec(`INSERT INTO positions (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tid(p.id), farm, p.name); err != nil {
			return err
		}
	}
	// Cermin nama kandang/blok (dummy-data/_shared.json).
	pens := map[int]string{101: "Kandang 1", 102: "Kandang 2", 103: "Kandang 3"}
	for id, name := range pens {
		if err := exec(`INSERT INTO tim_place_refs (farm_id, id, kind, name) VALUES ($1, $2, 'pen', $3) ON CONFLICT DO NOTHING`, farm, tid(id), name); err != nil {
			return err
		}
	}
	blocks := []struct {
		id, pen int
		name    string
	}{
		{201, 101, "A1"}, {202, 101, "A2"}, {203, 101, "B1"}, {204, 101, "B2"},
		{211, 102, "A1"}, {212, 102, "A2"}, {213, 102, "B1"}, {214, 102, "B2"},
		{221, 103, "A1"}, {222, 103, "A2"}, {223, 103, "B1"}, {224, 103, "B2"},
	}
	for _, b := range blocks {
		if err := exec(`INSERT INTO tim_place_refs (farm_id, id, kind, name, pen_id) VALUES ($1, $2, 'block', $3, $4) ON CONFLICT DO NOTHING`, farm, tid(b.id), b.name, tid(b.pen)); err != nil {
			return err
		}
	}
	// Kategori & master tugas.
	for i, c := range []struct {
		id   int
		name string
	}{{50781, "Kebersihan"}, {50782, "Penimbangan"}, {50783, "Pakan & Minum"}, {50784, "Kesehatan"}, {50785, "Stok & Opname"}, {50786, "Perbaikan"}} {
		if err := exec(`INSERT INTO task_categories (id, farm_id, name, sort_order) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tid(c.id), farm, c.name, i+1); err != nil {
			return err
		}
	}
	for _, t := range []struct {
		id, cat int
		name    string
	}{
		{50750, 50785, "Cek stok obat dan vitamin"}, {50751, 50783, "Pemberian pakan pagi"}, {50752, 50783, "Pemberian pakan sore"},
		{50753, 50783, "Cek air minum pagi"}, {50754, 50784, "Periksa ternak karantina"}, {50755, 50781, "Kebersihan kandang harian"}, {50756, 50781, "Bersihkan kandang"},
	} {
		if err := exec(`INSERT INTO task_templates (id, farm_id, name, category_id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, tid(t.id), farm, t.name, tid(t.cat)); err != nil {
			return err
		}
	}

	// ABK + penempatan awal + perpindahan.
	emps := []seedEmp{
		{5001, "Dimas Aryanto", "Dimas", "081234567890", "active", 50501, "2026-09-02", 101, 201, "morning", "2026-11-10", 2400000, 300000, 0},
		{5002, "Eko Saputra", "Eko", "081234567891", "active", 50501, "2026-09-01", 102, 213, "afternoon", "2026-11-02", 2400000, 200000, 0},
		{5003, "Fajar Nugroho", "Fajar", "081234567892", "active", 50501, "2026-08-15", 103, 221, "night", "2026-10-12", 2500000, 300000, 0},
		{5004, "Galih Ramadhan", "Galih", "", "active", 50501, "2026-08-20", 101, 203, "afternoon", "2026-11-06", 2400000, 100000, 50000},
		{5005, "Hendra Kusuma", "Hendra", "", "active", 50501, "2026-07-01", 102, 212, "morning", "2026-10-05", 2400000, 0, 0},
		{50601, "Rina Wati", "Rina", "", "active", 50501, "2026-11-01", 101, 204, "morning", "2026-11-12", 2400000, 0, 0},
		{50602, "Joko Prasetyo", "Joko", "", "active", 50502, "", 0, 0, "", "", 2600000, 0, 0},
		{50603, "Slamet Riyadi", "Slamet", "", "inactive", 50501, "2026-06-01", 103, 223, "night", "2026-10-20", 2400000, 0, 0},
	}
	t0 := "2026-11-01T08:00:00+07:00"
	for _, e := range emps {
		if err := exec(`INSERT INTO employees (id, farm_id, name, nickname, status, position_id, phone, join_date, base_salary_amount, incentive_amount, deduction_amount)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, '')::date, $9, $10, $11) ON CONFLICT DO NOTHING`,
			tid(e.id), farm, e.name, e.nick, e.status, tid(e.position), e.phone, e.join, e.base, e.inc, e.ded); err != nil {
			return err
		}
		if e.pen == 0 {
			continue
		}
		// Penempatan awal (entry) pada tanggal masuk + penempatan terkini bila berbeda (perpindahan).
		entryPen, entryBlock, entryShift := e.pen, e.block, e.shift
		if e.since != e.join && e.join != "" {
			// Perpindahan sebelum penempatan terkini: kandang sama, blok A1/B1 pertama, shift lain.
			entryBlock = blocks[0].id
			for _, b := range blocks {
				if b.pen == e.pen {
					entryBlock = b.id
					break
				}
			}
			entryShift = "morning"
			if e.shift == "morning" {
				entryShift = "afternoon"
			}
		}
		joinDate := e.join
		if joinDate == "" {
			joinDate = e.since
		}
		steps := []struct {
			date             string
			pen, block       int
			shift            string
			fromPen, fromBlk int
			fromShift        string
		}{{joinDate, entryPen, entryBlock, entryShift, 0, 0, ""}}
		if e.since != joinDate {
			steps = append(steps, struct {
				date             string
				pen, block       int
				shift            string
				fromPen, fromBlk int
				fromShift        string
			}{e.since, e.pen, e.block, e.shift, entryPen, entryBlock, entryShift})
		}
		for i, s := range steps {
			id := 53000 + (e.id%1000)*10 + i
			if err := exec(`INSERT INTO employee_placements (id, farm_id, employee_id, pen_id, block_id, shift, effective_date, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8) ON CONFLICT DO NOTHING`, tid(id), farm, tid(e.id), tid(s.pen), tid(s.block), s.shift, s.date, t0); err != nil {
				return err
			}
			var from *tim.Place
			var fp, fb, fs any
			if s.fromPen != 0 {
				fp, fb, fs = tid(s.fromPen), tid(s.fromBlk), s.fromShift
				from = &tim.Place{PenID: tid(s.fromPen), BlockID: tid(s.fromBlk), Shift: s.fromShift}
			}
			typ := tim.TransferType(from, tim.Place{PenID: tid(s.pen), BlockID: tid(s.block), Shift: s.shift})
			reason := "Penempatan awal saat ABK didaftarkan"
			if i > 0 {
				reason = "Rotasi penempatan"
			}
			if err := exec(`INSERT INTO employee_transfers (id, farm_id, employee_id, effective_date, type, from_pen_id, from_block_id, from_shift,
					to_pen_id, to_block_id, to_shift, reason, created_by, created_at)
				VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, $9, $10, $11, $12, (SELECT id FROM users WHERE id = $13), $14) ON CONFLICT DO NOTHING`,
				tid(id), farm, tid(e.id), s.date, typ, fp, fb, fs, tid(s.pen), tid(s.block), s.shift, reason, timUserManager, t0); err != nil {
				return err
			}
		}
	}
	// Akun ABK contoh terhubung ke Data ABK Dimas (lingkup self performa, tugas "mine").
	if err := exec(`UPDATE farm_members SET employee_id = $3 WHERE farm_id = $1 AND user_id = $2 AND employee_id IS NULL`, farm, timUserABK, tid(5001)); err != nil {
		return err
	}

	// Tugas (+ riwayat).
	tasks := []seedTask{
		{1, "TUGAS-2026-12-0001", "Pemberian pakan pagi", 50751, 50783, "2026-12-05", "not_started", 101, 0, 5001, nil, "", "", nil, "",
			[]seedEvent{{"created", "2026-11-25T07:00:00+07:00", "Farm Manager Contoh", ""}}},
		{2, "TUGAS-2026-12-0002", "Timbang Blok A1", 0, 50782, "2026-12-05", "in_progress", 101, 201, 5001, nil, "2026-12-05T07:30:00+07:00", "", nil, "",
			[]seedEvent{{"created", "2026-11-25T07:05:00+07:00", "Farm Manager Contoh", ""}, {"started", "2026-12-05T07:30:00+07:00", "ABK Contoh", ""}}},
		{3, "TUGAS-2026-11-0003", "Cek air minum pagi", 50753, 50783, "2026-11-12", "completed", 101, 0, 5001, nil, "2026-11-12T06:50:00+07:00", "2026-11-12T07:20:00+07:00", boolp(true), "Air minum aman.",
			[]seedEvent{{"created", "2026-11-11T16:00:00+07:00", "Farm Manager Contoh", ""}, {"started", "2026-11-12T06:50:00+07:00", "ABK Contoh", ""}, {"completed", "2026-11-12T07:20:00+07:00", "ABK Contoh", "Air minum aman."}}},
		{4, "TUGAS-2026-11-0004", "Bersihkan kandang", 50756, 50781, "2026-11-10", "verified", 102, 0, 5002, []int{5005}, "2026-11-10T08:00:00+07:00", "2026-11-10T09:00:00+07:00", boolp(true), "",
			[]seedEvent{{"created", "2026-11-09T16:00:00+07:00", "Farm Manager Contoh", ""}, {"started", "2026-11-10T08:00:00+07:00", "Eko Saputra", ""}, {"completed", "2026-11-10T09:00:00+07:00", "Eko Saputra", ""}, {"verified", "2026-11-10T10:00:00+07:00", "Farm Manager Contoh", "Rapi."}}},
		{5, "TUGAS-2026-11-0005", "Periksa ternak karantina", 50754, 50784, "2026-11-11", "rejected", 103, 0, 5001, nil, "2026-11-11T08:00:00+07:00", "", nil, "",
			[]seedEvent{{"created", "2026-11-10T16:00:00+07:00", "Farm Manager Contoh", ""}, {"started", "2026-11-11T08:00:00+07:00", "ABK Contoh", ""}, {"completed", "2026-11-11T09:00:00+07:00", "ABK Contoh", ""}, {"rejected", "2026-11-11T11:00:00+07:00", "Farm Manager Contoh", "Catat kondisi tiap ekor."}}},
		{6, "TUGAS-2026-11-0006", "Perbaiki palungan Blok B1", 0, 50786, "2026-11-12", "cancelled", 103, 223, 5003, nil, "", "", nil, "",
			[]seedEvent{{"created", "2026-11-10T16:10:00+07:00", "Farm Manager Contoh", ""}, {"cancelled", "2026-11-11T12:00:00+07:00", "Farm Manager Contoh", "Sudah diperbaiki vendor."}}},
		{7, "TUGAS-2026-11-0007", "Cek stok obat dan vitamin", 50750, 50785, "2026-11-08", "not_started", 0, 0, 5002, []int{5005}, "", "", nil, "",
			[]seedEvent{{"created", "2026-11-07T16:00:00+07:00", "Farm Manager Contoh", ""}}},
		// Oktober: dasar skor performa Dimas.
		{11, "TUGAS-2026-10-0001", "Pemberian pakan pagi", 50751, 50783, "2026-10-05", "verified", 101, 0, 5001, nil, "", "2026-10-05T07:10:00+07:00", boolp(true), "", nil},
		{12, "TUGAS-2026-10-0002", "Pemberian pakan sore", 50752, 50783, "2026-10-12", "completed", 101, 0, 5001, nil, "", "2026-10-12T16:10:00+07:00", boolp(true), "", nil},
		{13, "TUGAS-2026-10-0003", "Bersihkan kandang", 50756, 50781, "2026-10-19", "verified", 101, 0, 5001, nil, "", "2026-10-20T09:00:00+07:00", boolp(false), "", nil},
		{14, "TUGAS-2026-10-0004", "Cek air minum pagi", 50753, 50783, "2026-10-26", "completed", 101, 0, 5001, nil, "", "2026-10-26T07:00:00+07:00", boolp(true), "", nil},
		{15, "TUGAS-2026-10-0005", "Kebersihan kandang harian", 50755, 50781, "2026-10-28", "in_progress", 101, 0, 5001, nil, "", "", nil, "", nil},
		{16, "TUGAS-2026-10-0006", "Bersihkan kandang", 50756, 50781, "2026-10-14", "completed", 102, 0, 5002, nil, "", "2026-10-14T09:00:00+07:00", boolp(true), "", nil},
	}
	for _, t := range tasks {
		src := "custom"
		var tmpl any
		if t.template != 0 {
			src, tmpl = "template", tid(t.template)
		}
		var pen, blk any
		if t.pen != 0 {
			pen = tid(t.pen)
		}
		if t.block != 0 {
			blk = tid(t.block)
		}
		if err := exec(`INSERT INTO tasks (id, farm_id, number, title, source, template_id, category_id, task_date, pen_id, block_id, status,
				started_at, completed_at, is_on_time, completion_note, created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9, $10, $11, NULLIF($12, '')::timestamptz, NULLIF($13, '')::timestamptz, $14, NULLIF($15, ''),
				(SELECT id FROM users WHERE id = $16), $17, $17) ON CONFLICT DO NOTHING`,
			tid(52000+t.n), farm, t.number, t.title, src, tmpl, tid(t.category), t.date, pen, blk, t.status,
			t.startedAt, t.doneAt, t.onTime, t.note, timUserManager, t0); err != nil {
			return err
		}
		if err := exec(`INSERT INTO task_assignees (task_id, employee_id, role) VALUES ($1, $2, 'primary') ON CONFLICT DO NOTHING`, tid(52000+t.n), tid(t.pic)); err != nil {
			return err
		}
		for _, a := range t.assistants {
			if err := exec(`INSERT INTO task_assignees (task_id, employee_id, role) VALUES ($1, $2, 'assistant') ON CONFLICT DO NOTHING`, tid(52000+t.n), tid(a)); err != nil {
				return err
			}
		}
		for i, ev := range t.events {
			if err := exec(`INSERT INTO task_events (id, farm_id, task_id, event, at, actor_user_id, actor_name, note)
				VALUES ($1, $2, $3, $4, $5::timestamptz, NULL, $6, NULLIF($7, '')) ON CONFLICT DO NOTHING`,
				tid(54000+t.n*10+i), farm, tid(52000+t.n), ev.event, ev.at, ev.actor, ev.note); err != nil {
				return err
			}
		}
	}
	// Urutan nomor dokumen agar tugas baru tidak bentrok dengan nomor seed.
	for _, s := range []struct {
		year, month, last int
	}{{2026, 10, 6}, {2026, 11, 7}, {2026, 12, 2}} {
		if err := exec(`INSERT INTO document_sequences (farm_id, prefix, year, month, last) VALUES ($1, 'TUGAS', $2, $3, $4)
			ON CONFLICT (farm_id, prefix, year, month) DO UPDATE SET last = GREATEST(document_sequences.last, EXCLUDED.last)`, farm, s.year, s.month, s.last); err != nil {
			return err
		}
	}

	// Rekap kehadiran shift (masukan performa).
	for _, a := range []struct {
		emp            int
		month          string
		present, sched int
	}{{5001, "2026-10", 26, 27}, {5001, "2026-11", 10, 11}, {5002, "2026-10", 24, 27}, {5003, "2026-10", 27, 27}} {
		if err := exec(`INSERT INTO performance_scores (farm_id, employee_id, month, attendance_present, attendance_scheduled) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			farm, tid(a.emp), a.month, a.present, a.sched); err != nil {
			return err
		}
	}
	if err := exec(`INSERT INTO performance_notes (id, farm_id, employee_id, month, note, author_user_id, author_name, created_at)
		VALUES ($1, $2, $3, '2026-10', 'Kandang selalu rapi, pertahankan.', (SELECT id FROM users WHERE id = $4), 'Farm Manager Contoh', $5::timestamptz) ON CONFLICT DO NOTHING`,
		tid(55001), farm, tid(5001), timUserManager, "2026-11-15T09:30:00+07:00"); err != nil {
		return err
	}

	// Gaji Oktober 2026.
	payrolls := []struct {
		n, emp                       int
		status                       string
		score                        int
		base, inc, ot, bonus, ded    int64
		approvedAt, paidDate, method string
		slip                         bool
	}{
		{1, 5001, "paid", 86, 2400000, 600000, 900000, 0, 50000, "2026-11-02T10:05:00+07:00", "2026-11-03", "transfer", true},
		{2, 5002, "approved", 84, 2400000, 200000, 900000, 0, 0, "2026-11-04T09:10:00+07:00", "", "", false},
		{3, 5003, "draft", 97, 2500000, 300000, 300000, 200000, 0, "", "", "", false},
		{4, 5004, "draft", 89, 2400000, 100000, 750000, 0, 50000, "", "", "", false},
	}
	for _, p := range payrolls {
		approver, payer := "", ""
		if p.approvedAt != "" {
			approver = "Super Admin Contoh"
		}
		if p.paidDate != "" {
			payer = "Finance Contoh"
		}
		if err := exec(`INSERT INTO payrolls (id, farm_id, employee_id, month, status, performance_score, approved_by_name, paid_by_name, paid_date, payment_method, has_slip)
			VALUES ($1, $2, $3, '2026-10', $4, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, '')::date, NULLIF($9, ''), $10) ON CONFLICT DO NOTHING`,
			tid(50900+p.n), farm, tid(p.emp), p.status, p.score, approver, payer, p.paidDate, p.method, p.slip); err != nil {
			return err
		}
		if p.approvedAt != "" {
			if err := exec(`UPDATE payrolls SET approved_at = $2::timestamptz WHERE id = $1 AND approved_at IS NULL`, tid(50900+p.n), p.approvedAt); err != nil {
				return err
			}
		}
		for kind, amt := range map[string]int64{"base_salary": p.base, "incentive": p.inc, "overtime": p.ot, "performance_bonus": p.bonus, "deduction": p.ded} {
			if err := exec(`INSERT INTO payroll_lines (payroll_id, kind, amount) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tid(50900+p.n), kind, amt); err != nil {
				return err
			}
		}
	}
	return nil
}
