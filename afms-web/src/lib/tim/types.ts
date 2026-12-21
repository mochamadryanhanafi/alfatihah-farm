// Tipe respons API modul Tim Kandang. Kontrak: afms-api/docs/endpoints/06-keuangan-tim-laporan.md §4.5–§4.9.
import type { PageInfo } from '#lib/server/list';

export interface Ref {
	id: string;
	name: string;
}

export type Shift = 'morning' | 'afternoon' | 'night';

export interface Placement {
	pen: Ref;
	block: Ref;
	shift: Shift;
	since_date: string;
}

export interface MonthlyPerformance {
	month: string;
	task_count: number;
	completed_count: number;
	on_time_count: number;
	/** Tidak dikirim bila peminta tak berhak melihat skor ABK ini. */
	performance_score?: number;
}

/** Daftar tidak pernah memuat `phone`, `notes`, `salary`. */
export interface Employee {
	id: string;
	name: string;
	photo_url: string | null;
	status: 'active' | 'inactive' | string;
	position: Ref | null;
	placement: Placement | null;
	has_login_account: boolean;
	// Hanya detail:
	phone?: string | null;
	join_date?: string | null;
	notes?: string | null;
	monthly_performance?: MonthlyPerformance;
	/** 💰 hanya bila `payroll.view`. */
	salary?: { base_salary_amount: number; incentive_amount: number; deduction_amount: number };
	version?: number;
	allowed_actions?: string[];
}

export interface EmployeeSummary {
	active_count: number;
	linked_account_count: number;
	inactive_count: number;
}

export interface TaskAssignee {
	employee_id: string;
	name: string;
	shift: Shift | null;
	role: 'primary' | 'assistant' | string;
}

export interface TaskEvent {
	event: string;
	at: string;
	actor_name: string | null;
	note: string | null;
}

export interface Task {
	id: string;
	number: string;
	title: string;
	description?: string | null;
	status: string;
	category: Ref | null;
	date: string;
	pen: Ref | null;
	block: Ref | null;
	pic: Ref;
	started_at: string | null;
	completed_at: string | null;
	is_on_time: boolean | null;
	allowed_actions?: string[];
	// Hanya detail:
	source?: 'template' | 'custom' | string;
	template?: Ref | null;
	assignees?: TaskAssignee[];
	created_by?: Ref;
	completion_note?: string | null;
	proof_photo_url?: string | null;
	verification?: { by_name: string; at: string; note: string | null } | null;
	rejection?: { by_name: string; at: string; note: string } | null;
	cancellation?: { by_name: string; at: string; reason: string } | null;
	history?: TaskEvent[];
	version?: number;
}

export interface TaskSummary {
	total_count: number;
	done_count: number;
	overdue_count: number;
	not_done_count: number;
	mine_open_count: number;
}

export interface TransferSide {
	pen: Ref;
	block: Ref;
	shift: Shift;
}

export interface StaffTransfer {
	id: string;
	employee: Ref;
	effective_date: string;
	type: string;
	from: TransferSide | null;
	to: TransferSide;
	reason: string;
	/** null untuk data impor (tanpa pencatat). */
	created_by: Ref | null;
	created_at: string;
}

export interface TransferSummary {
	month_transfer_count: number;
	month_employee_count: number;
}

export type Tone = 'success' | 'warning' | 'danger' | 'info' | 'neutral';

export interface PerformanceSummaryRow {
	employee_id: string;
	employee_name: string;
	month: string;
	score: number;
	score_tone?: Tone;
	task_completed_count: number;
	task_total_count: number;
	on_time_count: number;
}

export interface PerformanceListSummary {
	scope: 'team' | 'self';
	month: string;
	available_months: string[];
	// Hanya lingkup `team`:
	total_task_count?: number;
	completion_percent?: number;
	on_time_percent?: number;
	average_score?: number;
}

export interface Kpi {
	key: string;
	weight: number;
	value: number;
	points: number;
	basis_numerator: number;
	basis_denominator: number;
}

export interface PerformanceNote {
	id: string;
	note: string | null;
	bonus_score: number | null;
	author_name: string;
	created_at: string;
}

export interface PerformanceDetail extends PerformanceSummaryRow {
	attendance_percent: number | null;
	kpis: Kpi[];
	/** Tidak dikirim tanpa `performance.manage` (bukan `[]`). */
	notes?: PerformanceNote[];
	allowed_actions?: string[];
}

/** Seluruh objek 💰: hanya dikirim kepada pemegang `payroll.view`. */
export interface Payroll {
	id: string;
	employee: Ref;
	month: string;
	status: 'draft' | 'approved' | 'paid' | 'cancelled' | string;
	performance_score: number | null;
	total_amount?: number;
	has_slip: boolean;
	approved_at: string | null;
	paid_date: string | null;
	payment_method: 'transfer' | 'cash' | string | null;
	// Hanya detail:
	base_salary_amount?: number;
	incentive_amount?: number;
	overtime_amount?: number;
	performance_bonus_amount?: number;
	deduction_amount?: number;
	// Penambahan 07 §7 (GET lama belum memuat; hanya dirender bila ada):
	number?: string;
	period_from?: string;
	period_to?: string;
	note?: string | null;
	cancelled_at?: string | null;
	cancel_reason?: string | null;
	approved_by_name?: string | null;
	paid_by_name?: string | null;
	version?: number;
	allowed_actions?: string[];
}

export interface PayrollSummary {
	month: string | null;
	available_months: string[];
	total_amount?: number;
	employee_count: number;
	approved_count: number;
	paid_count: number;
}

export interface ListResult<T, S> {
	items: T[];
	page: PageInfo;
	summary: S | null;
}
