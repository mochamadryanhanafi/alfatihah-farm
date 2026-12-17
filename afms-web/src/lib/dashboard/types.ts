// Tipe respons GET /v1/dashboard dan /v1/dashboard/trends
// (kontrak: afms-api/docs/endpoints/07-web-admin.md §6.7). Blok yang izinnya tidak ada DIHILANGKAN server.

export type PeriodKey = 'today' | 'this_week' | 'this_month' | 'this_year' | 'custom';

export interface Intake {
	head_count: number;
	initial_weight_g: number;
}

export interface DashboardAlert {
	id: string;
	type: string;
	severity: 'important' | 'warning' | 'info';
	title: string;
	message: string;
	is_read: boolean;
	created_at: string;
}

export interface OverdueInvoice {
	id: string;
	number: string;
	customer_name: string;
	due_date: string;
	days_overdue: number;
	/** 💰 */
	outstanding_amount: number;
}

export interface Dashboard {
	meta: { period: { key: PeriodKey; from: string; to: string }; filters_honored?: Record<string, string[]> };
	population?: {
		in_stock_count: number;
		male_count: number;
		female_count: number;
		active_count: number;
		ready_to_slaughter_count: number | null;
		sick_count: number;
		quarantined_count: number;
		sold_count: number;
		slaughtered_count: number;
		exited_count: number;
		dead_count: number;
	};
	intakes?: {
		today: Intake;
		this_week: Intake;
		this_month: Intake;
		top_supplier: { id: string; name: string; head_count: number } | null;
	};
	conditions?: { items: { condition: string; count: number }[]; quarantined_count: number };
	operations?: {
		pen_count?: number;
		capacity?: number;
		utilization_percent?: number;
		block_count?: number;
		empty_block_count?: number;
		weighed_today_count?: number;
		transferred_today_count?: number;
	};
	finance?: {
		revenue_amount: number;
		expense_amount: number;
		profit_amount: number;
		margin_percent: number;
		receivable_amount: number;
	};
	slaughter_storage?: {
		slaughtered_count?: number;
		yield_percent?: number | null;
		carcass_count?: number;
		cold_storage_stock_weight_g?: number;
		utilization_percent?: number;
		near_expiry_count?: number;
		expired_count?: number;
	};
	latest_alerts?: DashboardAlert[];
	overdue_invoices?: { count: number; outstanding_amount: number; items: OverdueInvoice[] };
}

export interface Trends {
	finance_monthly?: { month: string; revenue_amount: number; expense_amount: number; profit_amount: number }[];
	population_vs_capacity?: { pen: { id: string; name: string }; population: number; capacity: number }[];
	status_composition?: { status: string; count: number }[];
	intake_exit?: { granularity: 'day' | 'month'; points: { bucket: string; intake_count: number; exit_count: number }[] };
}
