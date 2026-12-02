// Tipe respons API modul keuangan.
// Kontrak: afms-api/docs/endpoints/06-keuangan-tim-laporan.md §4 dan 07-web-admin.md §6.6, §6.14.

export interface Ref {
	id: string;
	name: string;
}

export interface DocRef {
	id: string;
	number: string;
}

export interface PageMeta {
	next_cursor?: string | null;
	has_more?: boolean;
	total?: number;
}

/** Bagian respons daftar yang dipakai halaman. */
export interface ListResult<T, S = undefined> {
	data: T[];
	page: PageMeta;
	summary: S;
}

// --- Biaya -------------------------------------------------------------------------------------

export interface Expense {
	id: string;
	number: string;
	date: string;
	status: string;
	source: string;
	source_ref: string | null;
	category: Ref;
	group: string;
	amount: number;
	description: string | null;
	supplier: Ref | null;
	allocation: {
		pen: Ref | null;
		livestock: { id: string; eartag: string } | null;
		partner: Ref | null;
		product: Ref | null;
	};
	void_reason?: string | null;
	voided_at?: string | null;
	created_by?: Ref | null;
	created_at?: string;
	updated_at?: string;
	version?: number;
	allowed_actions: string[];
}

export interface ExpenseGroupSummary {
	group: string;
	total_amount: number;
	count: number;
	share_percent: number;
}

export interface ExpenseSummary {
	total_amount: number;
	row_count: number;
	period_from: string | null;
	period_to: string | null;
	groups: ExpenseGroupSummary[];
}

/** Butir `GET /v1/lookups/expense-categories` dan `/lookups/partners`. */
export interface LookupItem {
	id: string;
	label: string;
	sublabel?: string;
	disabled?: boolean;
	group?: string;
	scheme?: string;
}

// --- Pendapatan --------------------------------------------------------------------------------

export interface Revenue {
	id: string;
	number: string;
	date: string;
	status: string;
	party_name: string;
	category_name: string;
	description: string | null;
	total_amount: number;
	source: string;
	invoice: DocRef | null;
	void_reason?: string | null;
	/** Kontrak 07 §6.15: `void` (manual lama) dan `adjust`; bisa tidak dikirim di daftar. */
	allowed_actions?: string[];
}

export interface RevenueSummary {
	total_amount: number;
	posted_count: number;
}

// --- Profitabilitas ----------------------------------------------------------------------------

export interface ProfitabilityRow {
	name: string;
	pen_id: string | null;
	product_group: string | null;
	head_count: number | null;
	revenue_amount: number;
	cost_amount: number;
	profit_amount: number;
	margin_percent: number | null;
}

export interface ProfitabilitySummary {
	revenue_amount: number;
	cost_amount: number;
	profit_amount: number;
	margin_percent: number | null;
}

// --- Mitra -------------------------------------------------------------------------------------

export interface Partner {
	id: string;
	name: string;
	status: string;
	scheme: string;
	pic_name: string | null;
	/** Field detail dari 07 §6.14.1 (tidak semua dikirim di daftar). `bank_account` hanya untuk `partner.manage`. */
	code?: string;
	phone?: string | null;
	email?: string | null;
	address?: string | null;
	notes?: string | null;
	bank_account?: { bank_name: string; account_number: string; account_holder: string } | null;
	version?: number;
	active_livestock_count: number;
	pen_names: string[];
	/** 💰 hanya bila `finance.view`. */
	liability_amount?: number;
	/** Hanya di detail. */
	position?: { in_stock_count: number; dead_count: number; total_weight_g: number; liability_amount?: number };
	allowed_actions?: string[];
}

export interface PartnerSummary {
	partner_count: number;
	livestock_in_stock_count: number;
	liability_amount?: number;
}

export interface PartnerLivestock {
	livestock_id: string;
	eartag: string;
	pen_name: string | null;
	entry_date: string;
	last_weight_g: number | null;
}

export interface PartnerContract {
	id: string;
	number: string;
	status: string;
	scheme: string;
	share_ratio: { first: number; second: number } | null;
	start_date: string;
	end_date: string;
	livestock_count: number;
	active_livestock_count: number;
	pen_names: string[];
	/** Ada di respons tulis; BELUM ada di daftar kontrak (lihat laporan: bug backend). */
	note?: string | null;
	version?: number;
}

export interface PartnerLedgerEntry {
	id: string;
	date: string;
	description: string;
	direction: string;
	amount: number;
	balance_after_amount: number;
}

export interface LedgerSummary {
	balance_amount: number;
	entry_count: number;
}

export interface PartnerClaim {
	id: string;
	number: string;
	kind: string;
	status: string;
	direction: string;
	amount?: number;
	date: string;
	description: string;
	livestock: { id: string; eartag: string } | null;
	contract: DocRef | null;
	decided_by: Ref | null;
	decided_at: string | null;
	decision_note: string | null;
	version: number;
	allowed_actions: string[];
}

export interface ClaimSummary {
	open_count: number;
	open_amount?: number;
}

export interface Settlement {
	id: string;
	number: string;
	status: string;
	contract: DocRef;
	period_from: string;
	period_to: string;
	lines: { kind: string; description: string; amount: number }[];
	net_amount: number;
	paid_amount: number;
	outstanding_amount: number;
	payments: { id: string; date: string; amount: number; method: string; reference_number: string | null; note: string | null }[];
	approved_at: string | null;
	approved_by: Ref | null;
	cancellation: { by: Ref; at: string; reason: string } | null;
	created_at: string;
	version: number;
	allowed_actions: string[];
	note?: string | null;
}

export interface SettlementSummary {
	outstanding_amount: number;
}

export interface SettlementPreview {
	lines: { kind: string; description: string; amount: number }[];
	net_amount: number;
	warnings: { code: string; message: string }[];
}

export interface PeriodClosePreview {
	period: string;
	date_from: string;
	date_to: string;
	can_close: boolean;
	reason_code?: string;
	warnings: { code: string; message: string; count?: number }[];
}

// --- Adjustment --------------------------------------------------------------------------------

export interface Adjustment {
	id: string;
	number: string;
	kind: string;
	status: string;
	source: { type: string; id: string; number: string; date: string };
	source_period: string;
	effective_date: string;
	amount_delta: number;
	category: Ref | null;
	description: string | null;
	reason: string;
	requested_by: Ref;
	requested_at: string;
	decided_by: Ref | null;
	decided_at: string | null;
	decision_note: string | null;
	result: { type: string; id: string; number: string } | null;
	version: number;
	allowed_actions: string[];
}

export interface AdjustmentSummary {
	pending_count: number;
	approved_count: number;
	rejected_count: number;
}

// --- Periode -----------------------------------------------------------------------------------

export interface AccountingPeriod {
	id: string;
	period: string;
	date_from: string;
	date_to: string;
	status: string;
	closed_at: string | null;
	closed_by: Ref | null;
	note: string | null;
	reopened_at: string | null;
	reopened_by: Ref | null;
	reopen_reason: string | null;
	pending_adjustment_count: number;
	version: number;
	allowed_actions: string[];
}

export interface PeriodSummary {
	closed_count: number;
	last_closed_period: string | null;
	pending_adjustment_count: number;
}
