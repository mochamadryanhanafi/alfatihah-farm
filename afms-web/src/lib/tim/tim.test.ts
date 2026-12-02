import { describe, expect, it } from 'vitest';
import { kpiBasis, monthLabel, scoreTone } from './helpers';
import { EMPLOYEE_STATUS_LABEL, label, PAYROLL_STATUS_LABEL, TASK_EVENT_LABEL, TASK_STATUS_LABEL, TRANSFER_TYPE_LABEL } from './labels';
import { performanceScope, sampleEmployee, sampleEmployees, samplePayroll, samplePayrolls, samplePerformance, samplePerformanceDetail, sampleTask, sampleTasks, sampleTransfers } from './sample';
import { taskBody } from './actions';
import type { Viewer } from './sample';

const MANAGER: Viewer = { permissions: ['employee.*', 'task.*', 'performance.*', 'payroll.view'], selfEmployeeId: null };
const FINANCE: Viewer = { permissions: ['employee.view', 'performance.view', 'payroll.*'], selfEmployeeId: null };
const DIMAS = '01930000-0000-7000-8000-000000005001';
const EKO = '01930000-0000-7000-8000-000000005002';
const ABK: Viewer = { permissions: ['employee.view', 'task.view', 'task.manage', 'performance.view'], selfEmployeeId: DIMAS };

describe('labels', () => {
	it('memetakan enum dan menampilkan enum tak dikenal apa adanya', () => {
		expect(label(TASK_STATUS_LABEL, 'overdue')).toBe('Terlambat');
		expect(label(TASK_STATUS_LABEL, 'baru_dari_server')).toBe('baru_dari_server');
		expect(label(PAYROLL_STATUS_LABEL, 'paid')).toBe('Dibayar');
		expect(label(EMPLOYEE_STATUS_LABEL, 'inactive')).toBe('Nonaktif');
		expect(label(TRANSFER_TYPE_LABEL, 'combination')).toBe('Kombinasi');
		expect(label(TASK_EVENT_LABEL, 'rejected')).toBe('Ditolak — perlu perbaikan');
	});
});

describe('helpers', () => {
	it('skor: nada server menang; tanpa itu ambang 80/60', () => {
		expect(scoreTone(50, 'success')).toBe('success');
		expect(scoreTone(80)).toBe('success');
		expect(scoreTone(79)).toBe('warning');
		expect(scoreTone(60)).toBe('warning');
		expect(scoreTone(59)).toBe('danger');
	});
	it('kalimat dasar KPI dan label bulan', () => {
		expect(kpiBasis({ key: 'task_completion', weight: 40, value: 83, points: 40, basis_numerator: 15, basis_denominator: 18 })).toBe('15 dari 18 tugas selesai');
		expect(monthLabel('2026-11')).toBe('Nov 2026');
	});
	it('body aksi tugas: reject butuh note, cancel butuh reason, start kosong', () => {
		const f = new FormData();
		f.set('note', '  perbaiki  ');
		expect(taskBody('reject', f)).toEqual({ note: 'perbaiki' });
		expect(taskBody('cancel', f)).toEqual({ reason: '' });
		expect(taskBody('start', f)).toEqual({});
		expect(taskBody('complete', new FormData())).toEqual({ note: null });
	});
});

describe('data contoh — ABK', () => {
	it('daftar tidak memuat phone/notes/salary', () => {
		const r = sampleEmployees({});
		expect(r.items.length).toBeGreaterThan(0);
		for (const e of r.items) {
			expect(e).not.toHaveProperty('phone');
			expect(e).not.toHaveProperty('salary');
			expect(e).not.toHaveProperty('notes');
		}
	});
	it('saringan status & pencarian tanpa hasil', () => {
		expect(sampleEmployees({ status: 'inactive' }).items.every((e) => e.status === 'inactive')).toBe(true);
		expect(sampleEmployees({ q: 'zzzz-tidak-ada' }).items).toHaveLength(0);
	});
	it('detail: gaji hanya untuk payroll.view; phone/notes hanya employee.manage atau diri sendiri', () => {
		const m = sampleEmployee(DIMAS, MANAGER)!;
		expect(m.salary).toBeDefined();
		expect(m.phone).toBeDefined();
		const f = sampleEmployee(DIMAS, FINANCE)!;
		expect(f.salary).toBeDefined();
		expect(f.phone).toBeUndefined();
		expect(f.notes).toBeUndefined();
		const abkSelf = sampleEmployee(DIMAS, ABK)!;
		expect(abkSelf.salary).toBeUndefined();
		expect(abkSelf.phone).toBeDefined(); // diri sendiri
		expect(abkSelf.notes).toBeUndefined();
		expect(abkSelf.monthly_performance?.performance_score).toBeDefined();
		const abkOther = sampleEmployee(EKO, ABK)!;
		expect(abkOther.phone).toBeUndefined();
		expect(abkOther.monthly_performance?.performance_score).toBeUndefined();
	});
	it('id tak dikenal → null', () => {
		expect(sampleEmployee('tidak-ada', MANAGER)).toBeNull();
	});
});

describe('data contoh — tugas', () => {
	it('bawaan open; done/overdue/all menyaring; ringkasan ada', () => {
		const open = sampleTasks({}, MANAGER);
		expect(open.items.every((t) => ['not_started', 'in_progress', 'overdue', 'rejected'].includes(t.status))).toBe(true);
		expect(open.summary?.total_count).toBeGreaterThan(0);
		expect(sampleTasks({ status_group: 'done' }, MANAGER).items.every((t) => ['completed', 'verified'].includes(t.status))).toBe(true);
		expect(sampleTasks({ status_group: 'overdue' }, MANAGER).items.every((t) => t.status === 'overdue')).toBe(true);
		expect(sampleTasks({ status_group: 'all' }, MANAGER).items.length).toBeGreaterThanOrEqual(open.items.length);
	});
	it('aksi: ABK hanya mulai/selesai miliknya; tanpa task.manage tanpa aksi', () => {
		const rows = sampleTasks({ status_group: 'all', scope: 'all' }, ABK).items;
		for (const t of rows) {
			for (const a of t.allowed_actions ?? []) expect(['start', 'complete']).toContain(a);
			if (t.pic.id !== DIMAS) expect(t.allowed_actions).toEqual([]);
		}
		const viewOnly = sampleTasks({ status_group: 'all' }, { permissions: ['task.view'], selfEmployeeId: null }).items;
		expect(viewOnly.every((t) => (t.allowed_actions ?? []).length === 0)).toBe(true);
	});
	it('lingkup diri ABK bawaan mine → hanya tugas PIC dirinya', () => {
		expect(sampleTasks({ status_group: 'all' }, ABK).items.every((t) => t.pic.id === DIMAS)).toBe(true);
	});
	it('employee_id mengabaikan scope; detail turunan dari baris daftar', () => {
		expect(sampleTasks({ employee_id: EKO, status_group: 'all' }, ABK).items.every((t) => t.pic.id === EKO)).toBe(true);
		const any = sampleTasks({ status_group: 'all' }, MANAGER).items[0];
		expect(sampleTask(any.id, MANAGER)?.number).toBe(any.number);
		expect(sampleTask('tidak-ada', MANAGER)).toBeNull();
	});
});

describe('data contoh — perpindahan', () => {
	it('daftar, filter ABK, dan kosong', () => {
		const all = sampleTransfers({});
		expect(all.items.length).toBeGreaterThan(0);
		expect(all.summary?.month_transfer_count).toBeGreaterThan(0);
		const first = all.items[0].employee.id;
		expect(sampleTransfers({ employee_id: first }).items.every((t) => t.employee.id === first)).toBe(true);
		expect(sampleTransfers({ q: 'zzzz-tidak-ada' }).items).toHaveLength(0);
	});
});

describe('data contoh — performa', () => {
	it('lingkup team memuat agregat; self hanya baris sendiri tanpa agregat', () => {
		expect(performanceScope(MANAGER)).toBe('team');
		expect(performanceScope(FINANCE)).toBe('team');
		expect(performanceScope(ABK)).toBe('self');
		const team = samplePerformance({}, MANAGER);
		expect(team.summary?.total_task_count).toBeDefined();
		expect(team.items.length).toBeGreaterThan(1);
		const self = samplePerformance({}, ABK);
		expect(self.items.every((r) => r.employee_id === DIMAS)).toBe(true);
		expect(self.summary).not.toHaveProperty('average_score');
		expect(self.summary).not.toHaveProperty('total_task_count');
	});
	it('detail: ABK tak boleh melihat ABK lain; catatan hanya performance.manage', () => {
		expect(samplePerformanceDetail(EKO, undefined, ABK)).toBeNull();
		const own = samplePerformanceDetail(DIMAS, '2026-11', ABK)!;
		expect(own).not.toHaveProperty('notes');
		expect(own.allowed_actions).toEqual([]);
		const mgr = samplePerformanceDetail(DIMAS, '2026-11', MANAGER)!;
		expect(mgr.notes).toBeDefined();
		expect(mgr.kpis.length).toBeGreaterThan(0);
		const fin = samplePerformanceDetail(DIMAS, '2026-10', FINANCE)!;
		expect(fin).not.toHaveProperty('notes');
	});
});

describe('data contoh — gaji', () => {
	it('bulan terbaru bawaan; saringan status; detail memuat rincian untuk contoh lengkap', () => {
		const l = samplePayrolls({});
		expect(l.items.length).toBeGreaterThan(0);
		expect(l.items.every((p) => p.month === l.summary?.month)).toBe(true);
		expect(samplePayrolls({ status: 'paid' }).items.every((p) => p.status === 'paid')).toBe(true);
		const withDetail = l.items.find((p) => samplePayroll(p.id)?.base_salary_amount !== undefined);
		expect(withDetail).toBeDefined();
		expect(samplePayroll('tidak-ada')).toBeNull();
	});
	it('riwayat satu ABK mengabaikan bulan', () => {
		const r = samplePayrolls({ employee_id: DIMAS });
		expect(r.items.every((p) => p.employee.id === DIMAS)).toBe(true);
	});
});
