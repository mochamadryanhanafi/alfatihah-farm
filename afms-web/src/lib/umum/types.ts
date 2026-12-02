// Tipe respons API modul umum.
// Kontrak: afms-api/docs/endpoints/01-inti-umum.md (§4.10–4.12, §5.13–5.17), 06-keuangan-tim-laporan.md (§4.10, §5.10),
// 07-web-admin.md (§6.8).

export type Tone = 'neutral' | 'info' | 'success' | 'warning' | 'danger';

// ---------- Laporan ----------
export type ReportGroup = 'livestock' | 'operations' | 'slaughter_warehouse' | 'sales_finance' | 'partner' | 'control';
export type ReportPeriod = 'today' | 'this_week' | 'this_month' | 'this_year' | 'all' | 'custom';
export type ColumnType = 'text' | 'date' | 'datetime' | 'integer' | 'number' | 'percent' | 'money' | 'weight' | 'boolean' | 'status';

export interface ReportCatalogItem {
	id: string;
	title: string;
	description: string;
	group: ReportGroup;
	can_export: boolean;
}

export interface ReportKpi {
	key: string;
	label: string;
	type: ColumnType;
	value: number | string | boolean | null;
	sub: string | null;
	tone: Tone | null;
}

export interface ReportColumn {
	key: string;
	label: string;
	type: ColumnType;
	width?: number;
	options?: { value: string; label: string; tone: Tone | null }[];
}

export type Cell = string | number | boolean | null;

export interface ReportRow {
	cells: Cell[];
	tones?: Record<string, Tone>;
}

export interface ReportFilter {
	key: string;
	label: string;
	type: 'select' | 'lookup' | 'boolean';
	lookup: string | null;
	options: { value: string; label: string }[];
	default: string | null;
	depends_on: string | null;
	help: string | null;
}

export interface ReportResult {
	id: string;
	title: string;
	group: ReportGroup;
	period_from: string | null;
	period_to: string | null;
	kpis: ReportKpi[];
	columns: ReportColumn[];
	rows: ReportRow[];
	totals: Cell[] | null;
	row_count: number;
	total_row_count: number;
	is_truncated: boolean;
	filters: ReportFilter[];
	active_filters: { key: string; label: string; value: string; value_label: string }[];
	export: { formats: { format: 'pdf' | 'xlsx' | 'csv'; max_rows: number | null }[] } | null;
}

export interface LookupItem {
	id: string;
	label: string;
	sublabel: string | null;
	disabled: boolean;
}

// ---------- Notifikasi ----------
export type NotificationType =
	| 'invoice_overdue'
	| 'weight_anomaly'
	| 'livestock_sick'
	| 'feed_stock_low'
	| 'handover_variance'
	| 'pen_almost_full'
	| 'livestock_death';

export interface NotificationTarget {
	screen: string;
	id?: string | null;
	params?: Record<string, string>;
}

export interface AppNotification {
	id: string;
	type: NotificationType | string;
	severity: 'important' | 'warning' | 'info' | string;
	title: string;
	message: string;
	is_read: boolean;
	created_at: string;
	target?: NotificationTarget;
}

// ---------- Pencarian ----------
export type SearchType = 'livestock' | 'customer' | 'invoice' | 'partner' | 'meat_product' | 'carcass';

export interface SearchItem {
	type: SearchType | string;
	id: string;
	[field: string]: unknown;
}

export interface SearchGroup {
	type: SearchType | string;
	total: number;
	items: SearchItem[];
}

export interface SearchResult {
	query: string;
	total: number;
	scopes: string[];
	groups: SearchGroup[];
}

// ---------- Scan & Trace ----------
export interface ScanFact {
	key: string;
	label: string;
	value: string;
}

export interface ScanMatch {
	kind: string;
	id: string;
	code: string;
	qr_payload: string;
	title: string;
	subtitle: string | null;
	facts: ScanFact[];
	allowed_actions: string[];
}

export interface TraceNode {
	key: string;
	state: 'present' | 'empty';
	count: number;
	title: string | null;
	restricted: boolean;
}

export interface DocRef {
	id: string;
	number?: string | null;
	[k: string]: unknown;
}

export interface TraceResult {
	root: { type: string; id: string; title: string };
	chain: TraceNode[];
	livestock?: {
		id: string;
		eartag: string;
		sex: string;
		breed_name: string;
		status: string;
		origin: string;
		source_name: string | null;
		entry_date: string;
		initial_weight_g: number | null;
		last_weight_g: number | null;
	}[];
	locations?: {
		livestock_id: string;
		eartag: string;
		pen: { id: string; name: string } | null;
		block: { id: string; name: string } | null;
		from_date: string;
		to_date: string | null;
		transfer: DocRef | null;
	}[];
	slaughter?: {
		livestock_id: string;
		batch: DocRef | null;
		slaughter_date: string;
		live_weight_g: number | null;
		carcass_weight_g: number | null;
		yield_percent: number | null;
	}[];
	carcasses?: { id: string; number: string; eartag: string | null; weight_g: number | null; grade: string | null; status: string; storage_location: string | null }[];
	lots?: { id: string; number: string; product_name: string; weight_g: number | null; expires_on: string | null; status: string; warehouse: string | null; location: string | null }[];
	shipments?: {
		id: string;
		number: string | null;
		delivery_note: DocRef | null;
		status: string;
		date: string;
		destination_city: string | null;
		customer: { id: string; name: string } | null;
	}[];
	is_truncated: boolean;
}
