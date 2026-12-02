// DATA CONTOH (fiktif; disalin dari dummy-data/06-keuangan-tim-laporan/). Dipakai HANYA saat API membalas 501.
// Meniru perilaku server: field sensitif dibuang menurut izin (lihat prune* di bawah) — kontrak §4.5, §5.8, §5.9.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import employeesList from './sample/employees.list.json';
import dimasManager from './sample/employees.get.dimas.manager.json';
import dimasFinance from './sample/employees.get.dimas.finance.json';
import transfersList from './sample/employee-transfers.list.json';
import tasksList from './sample/tasks.list.all-all.json';
import taskNotStarted from './sample/tasks.get.not-started.json';
import taskInProgress from './sample/tasks.get.in-progress.json';
import taskOverdue from './sample/tasks.get.overdue.json';
import taskCompleted from './sample/tasks.get.completed.json';
import taskRejected from './sample/tasks.get.rejected.json';
import taskVerified from './sample/tasks.get.verified.json';
import taskCancelled from './sample/tasks.get.cancelled.json';
import perfNov from './sample/performance.list.team-nov.json';
import perfOct from './sample/performance.list.team-oct.json';
import perfDimasNov from './sample/performance.get.dimas-nov.manager.json';
import perfDimasOct from './sample/performance.get.dimas-oct.manager.json';
import payrollsList from './sample/payrolls.list.json';
import payrollPaid from './sample/payrolls.get.paid.json';
import payrollDraft from './sample/payrolls.get.draft.json';
import payrollApproved from './sample/payrolls.get.approved.json';
import type {
	Employee,
	EmployeeSummary,
	ListResult,
	Payroll,
	PayrollSummary,
	PerformanceDetail,
	PerformanceListSummary,
	PerformanceSummaryRow,
	StaffTransfer,
	Task,
	TaskSummary,
	TransferSummary
} from './types';

/** Konteks peminta: izin farm aktif + id Data ABK yang terhubung ke akun (`farm.employee.id`) bila ada. */
export interface Viewer {
	permissions: readonly string[];
	selfEmployeeId: string | null;
}

type Params = Record<string, string | undefined>;
const clone = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T;

/** Lingkup performa dihitung server (kontrak §5.8). */
export function performanceScope(v: Viewer): 'team' | 'self' {
	return can(v.permissions, 'performance.manage') || !v.selfEmployeeId ? 'team' : 'self';
}

const isTeamManager = (v: Viewer) => can(v.permissions, 'employee.manage');

// ---------------------------------------------------------------- ABK

const employeesAll = employeesList.data as unknown as Employee[];

export function sampleEmployees(p: Params): ListResult<Employee, EmployeeSummary> {
	const { items, page } = paginateSample(employeesAll, {
		q: p.q,
		cursor: p.cursor,
		filter: (e) => !p.status || e.status === p.status,
		haystack: (e) => `${e.name} ${e.position?.name ?? ''}`
	});
	return { items: clone(items), page, summary: employeesList.summary };
}

export function sampleEmployee(id: string, v: Viewer): Employee | null {
	const perfRow = (perfNov.data as unknown as PerformanceSummaryRow[]).find((r) => r.employee_id === id);
	const base = id === (dimasManager.data as { id: string }).id ? clone(dimasManager.data as unknown as Employee) : null;
	let e: Employee | null = base;
	if (!e) {
		const row = employeesAll.find((x) => x.id === id);
		if (!row) return null;
		e = clone(row);
		e.version = 1;
		if (perfRow) {
			e.monthly_performance = {
				month: perfRow.month,
				task_count: perfRow.task_total_count,
				completed_count: perfRow.task_completed_count,
				on_time_count: perfRow.on_time_count,
				performance_score: perfRow.score
			};
		}
	}
	const self = id === v.selfEmployeeId;
	if (e.id === (dimasFinance.data as { id: string }).id) e.salary = (dimasFinance.data as unknown as Employee).salary;
	// Pangkas sesuai aturan visibilitas §5.5.
	if (!isTeamManager(v) && !self) {
		delete e.phone;
	}
	if (!isTeamManager(v)) delete e.notes;
	if (!can(v.permissions, 'payroll.view')) delete e.salary;
	if (e.monthly_performance && !(performanceScope(v) === 'team' || self)) delete e.monthly_performance.performance_score;
	e.allowed_actions = isTeamManager(v) ? (e.status === 'active' ? ['edit', 'record_transfer'] : ['edit']) : [];
	return e;
}

// ---------------------------------------------------------------- Tugas

const OPEN = ['not_started', 'in_progress', 'overdue', 'rejected'];
const DONE = ['completed', 'verified'];
const tasksAll = tasksList.data as unknown as Task[];
const taskDetails = [taskNotStarted, taskInProgress, taskOverdue, taskCompleted, taskRejected, taskVerified, taskCancelled].map((f) => f.data as unknown as Task);

/** Aksi yang diizinkan = izin × syarat pelaku (petugas atau pengelola) × status (kontrak §5.6). */
function pruneTaskActions(t: Task, v: Viewer): Task {
	const actions = t.allowed_actions ?? [];
	if (!can(v.permissions, 'task.manage')) t.allowed_actions = [];
	else if (!isTeamManager(v)) {
		const mine = t.pic.id === v.selfEmployeeId || (t.assignees ?? []).some((a) => a.employee_id === v.selfEmployeeId);
		t.allowed_actions = mine ? actions.filter((a) => a === 'start' || a === 'complete') : [];
	}
	return t;
}

export function sampleTasks(p: Params, v: Viewer): ListResult<Task, TaskSummary> {
	const defaultScope = v.selfEmployeeId && !isTeamManager(v) ? 'mine' : 'all';
	const scope = p.scope ?? defaultScope;
	const group = p.status_group ?? 'open';
	const { items, page } = paginateSample(tasksAll, {
		cursor: p.cursor,
		filter: (t) => {
			if (p.employee_id) {
				if (t.pic.id !== p.employee_id) return false;
			} else if (scope === 'mine' && t.pic.id !== v.selfEmployeeId) return false;
			if (group === 'open') return OPEN.includes(t.status);
			if (group === 'done') return DONE.includes(t.status);
			if (group === 'overdue') return t.status === 'overdue';
			return true;
		}
	});
	const mine = tasksAll.filter((t) => OPEN.includes(t.status) && t.pic.id === v.selfEmployeeId).length;
	return {
		items: items.map((t) => pruneTaskActions(clone(t), v)),
		page,
		summary: { ...tasksList.summary, mine_open_count: mine }
	};
}

export function sampleTask(id: string, v: Viewer): Task | null {
	const found = taskDetails.find((t) => t.id === id);
	if (found) return pruneTaskActions(clone(found), v);
	const row = tasksAll.find((t) => t.id === id);
	if (!row) return null;
	const t = clone(row);
	t.source = 'custom';
	t.assignees = [{ employee_id: t.pic.id, name: t.pic.name, shift: null, role: 'primary' }];
	t.history = [];
	return pruneTaskActions(t, v);
}

// ---------------------------------------------------------------- Perpindahan

const transfersAll = transfersList.data as unknown as StaffTransfer[];

export function sampleTransfers(p: Params): ListResult<StaffTransfer, TransferSummary> {
	const { items, page } = paginateSample(transfersAll, {
		q: p.q,
		cursor: p.cursor,
		filter: (t) => !p.employee_id || t.employee.id === p.employee_id,
		haystack: (t) => `${t.employee.name} ${t.from?.pen.name ?? ''} ${t.to.pen.name}`
	});
	return { items: clone(items), page, summary: transfersList.summary };
}

// ---------------------------------------------------------------- Performa

const perfByMonth: Record<string, typeof perfNov> = { '2026-11': perfNov, '2026-10': perfOct as unknown as typeof perfNov };
const perfDetails = [perfDimasNov, perfDimasOct].map((f) => f.data as unknown as PerformanceDetail);

export function sampleLatestMonth(): string {
	return perfNov.summary.month;
}

export function samplePerformance(p: Params, v: Viewer): ListResult<PerformanceSummaryRow, PerformanceListSummary> {
	const month = p.month && perfByMonth[p.month] ? p.month : perfNov.summary.month;
	const src = perfByMonth[month];
	const scope = performanceScope(v);
	let rows = clone(src.data as unknown as PerformanceSummaryRow[]);
	if (scope === 'self') rows = rows.filter((r) => r.employee_id === v.selfEmployeeId);
	else if (p.q) rows = rows.filter((r) => r.employee_name.toLowerCase().includes(p.q!.trim().toLowerCase()));
	const summary = clone(src.summary) as unknown as PerformanceListSummary;
	if (scope === 'self') {
		delete summary.total_task_count;
		delete summary.completion_percent;
		delete summary.on_time_percent;
		delete summary.average_score;
		summary.scope = 'self';
	}
	return { items: rows, page: { total: rows.length, has_more: false, next_cursor: null }, summary };
}

export function samplePerformanceDetail(id: string, month: string | undefined, v: Viewer): PerformanceDetail | null {
	if (performanceScope(v) === 'self' && id !== v.selfEmployeeId) return null; // §5.8: 404, tak membocorkan
	const m = month && perfByMonth[month] ? month : perfNov.summary.month;
	const exact = perfDetails.find((d) => d.employee_id === id && d.month === m);
	let d: PerformanceDetail | null = exact ? clone(exact) : null;
	if (!d) {
		const row = (perfByMonth[m].data as unknown as PerformanceSummaryRow[]).find((r) => r.employee_id === id);
		if (!row) return null;
		d = { ...clone(row), attendance_percent: null, kpis: [] };
	}
	if (can(v.permissions, 'performance.manage')) d.allowed_actions = ['add_note'];
	else {
		delete d.notes;
		d.allowed_actions = [];
	}
	return d;
}

// ---------------------------------------------------------------- Gaji

const payrollsAll = payrollsList.data as unknown as Payroll[];
const payrollDetails = [payrollPaid, payrollDraft, payrollApproved].map((f) => f.data as unknown as Payroll);

export function samplePayrolls(p: Params): ListResult<Payroll, PayrollSummary> {
	const month = p.employee_id ? null : (p.month ?? payrollsList.summary.month);
	const { items, page } = paginateSample(payrollsAll, {
		cursor: p.cursor,
		filter: (r) => (!month || r.month === month) && (!p.status || r.status === p.status) && (!p.employee_id || r.employee.id === p.employee_id)
	});
	return { items: clone(items), page, summary: clone(payrollsList.summary) as unknown as PayrollSummary };
}

export function samplePayroll(id: string): Payroll | null {
	const found = payrollDetails.find((r) => r.id === id);
	if (found) return clone(found);
	const row = payrollsAll.find((r) => r.id === id);
	return row ? clone(row) : null; // rincian komponen tak ada di contoh → tak dirender (bukan "Rp 0")
}
