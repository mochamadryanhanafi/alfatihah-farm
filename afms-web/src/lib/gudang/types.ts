// Tipe respons API modul Pemotongan & Gudang.
// Kontrak: afms-api/docs/endpoints/04-pemotongan-gudang.md §4. Bobot = gram, uang = rupiah bulat.
// Field 💰 TIDAK dikirim API tanpa izin pembukanya → bertanda opsional; jangan dirender bila undefined.

export interface StorageLocationRef {
	id: string;
	code: string;
	warehouse_id: string;
	warehouse_name: string;
}

// ---- Pemotongan ----
export interface SlaughterBatch {
	id: string;
	number: string;
	status: string; // slaughter_batch_status
	slaughter_date: string;
	reason: string; // slaughter_reason
	head_count: number;
	slaughtered_count: number;
}

export interface SlaughterBatchSummary {
	active_batch_count: number;
	scheduled_today_count: number;
	slaughtered_this_month_count: number;
}

export interface SlaughterItem {
	id: string;
	livestock_id: string;
	eartag: string;
	status: string; // slaughter_item_status
	pen_name: string;
	block_name: string;
	last_weight_g: number | null;
	live_weight_g: number | null;
	carcass_weight_g: number | null;
	yield_percent: number | null;
	carcass: { id: string; number: string } | null;
	version: number;
	allowed_actions: string[];
}

export interface SlaughterBatchDetail extends SlaughterBatch {
	note: string | null;
	pending_count: number;
	total_live_weight_g: number;
	total_carcass_weight_g: number;
	avg_carcass_weight_g: number | null;
	shrinkage_weight_g: number | null;
	yield_percent: number | null;
	receivable_carcass_count: number;
	/** null untuk data impor (tanpa pencatat). */
	created_by: { id: string; name: string } | null;
	created_at: string;
	completed_at: string | null;
	completion_note: string | null;
	/** 💰 finance.view */
	service_fee_per_head_amount?: number | null;
	/** 💰 finance.view */
	service_fee_total_amount?: number | null;
	/** 💰 finance.view */
	cost?: { id: string; number: string } | null;
	items: SlaughterItem[];
	version: number;
	allowed_actions: string[];
}

// ---- Karkas ----
export interface Carcass {
	id: string;
	number: string;
	eartag: string;
	status: string; // carcass_status
	slaughter_date: string;
	live_weight_g: number;
	carcass_weight_g: number;
	location: StorageLocationRef | null;
}

export interface CarcassSummary {
	in_stock_count: number;
	in_stock_weight_g: number;
	not_stored_count: number;
}

export interface CarcassDetail extends Carcass {
	yield_percent?: number;
	livestock?: {
		id: string;
		eartag: string;
		sex: string;
		breed_name: string;
		supplier_name: string | null;
		entry_date: string;
		last_pen_name: string;
		last_block_name: string;
		entry_weight_g: number;
	};
	slaughter_batch?: { id: string; number: string };
	storage?: {
		product_stock_id: string;
		product_stock_number: string;
		product_name: string;
		location: StorageLocationRef | null;
		received_on: string;
		weight_g: number;
	} | null;
}

// ---- Cold Storage ----
export interface Warehouse {
	id: string;
	code: string;
	name: string;
	type: string; // warehouse_type
	location_count: number;
	capacity_weight_g: number;
	stock_weight_g: number;
	utilization_percent: number;
	stock_count: number;
	near_expiry_count: number;
	expired_count: number;
}

export interface PendingBatch {
	id: string;
	number: string;
	slaughter_date: string;
	carcass_count: number;
	total_weight_g: number;
	allowed_actions: string[];
}

export interface WarehouseSummary {
	capacity_weight_g: number;
	stock_weight_g: number;
	utilization_percent: number;
	stock_count: number;
	near_expiry_count: number;
	expired_count: number;
	unplaced_stock_count: number;
	pending_batches: PendingBatch[];
}

export interface LocationStock {
	id: string;
	number: string;
	product_name: string;
	weight_g: number;
	expires_on: string;
	days_to_expiry: number;
	status: string; // product_stock_status
}

export interface WarehouseLocation {
	id: string;
	code: string;
	capacity_weight_g: number;
	stock_weight_g: number;
	stocks: LocationStock[];
}

export interface WarehouseZone {
	name: string;
	location_count: number;
	stock_weight_g: number;
	locations: WarehouseLocation[];
}

export interface WarehouseDetail extends Warehouse {
	zones: WarehouseZone[];
}

// ---- Produk Daging Potong (LOT) ----
export interface ProductStock {
	id: string;
	number: string;
	product_type: { id: string; code: string; name: string; category_name: string };
	status: string; // product_stock_status
	qty: string;
	unit: string;
	weight_g: number;
	location: StorageLocationRef | null;
	received_on: string;
	expires_on: string;
	days_to_expiry: number;
	age_days: number;
}

export interface AgingBucket {
	bucket: string; // d0_7 | d8_30 | d31_90 | d90_plus
	weight_g: number;
	stock_count: number;
}

export interface ProductStockSummary {
	stock_count: number;
	total_qty: string;
	total_weight_g: number;
	/** Hanya untuk condition in_stock/all. */
	aging?: AgingBucket[];
}

export interface StockMovement {
	id: string;
	type: string; // stock_movement_type
	occurred_at: string;
	qty_delta: string;
	weight_delta_g: number;
	balance_qty: string;
	balance_weight_g: number;
	from_location: StorageLocationRef | null;
	to_location: StorageLocationRef | null;
	actor_name: string;
	note: string | null;
}

export interface ProductStockDetail extends ProductStock {
	initial_weight_g: number;
	fefo_rank: number | null;
	production_date: string | null;
	note: string | null;
	slaughter_batch: { id: string; number: string } | null;
	source_carcasses: {
		id: string;
		number: string;
		eartag: string;
		slaughter_date: string;
		supplier_name: string | null;
		carcass_weight_g: number;
	}[];
	/** 💰 finance.view atau inventory.manage; null = HPP belum diisi. */
	cost_per_kg_price?: number | null;
	/** 💰 sama. */
	stock_value_amount?: number;
	recent_movements: StockMovement[];
	shipments: { id: string; number: string; shipped_on: string; weight_g: number }[];
	version: number;
	allowed_actions: string[];
}

export interface PageInfo {
	next_cursor?: string | null;
	has_more?: boolean;
	total?: number;
}

// ---- Lookup & receipt (aksi tulis) ----
/** Bentuk lookup baku (API-CONVENTIONS §10) + `meta` per lookup. */
export interface LookupItem {
	id: string;
	label: string;
	sublabel?: string | null;
	disabled?: boolean;
	meta?: Record<string, unknown>;
}

export interface ReceivableCarcasses {
	slaughter_batch: { id: string; number: string; slaughter_date: string };
	default_product_type: { id: string; code: string; name: string; unit: string; shelf_life_days: number } | null;
	default_expires_on: string | null;
	carcasses: { id: string; number: string; eartag: string; status: string; carcass_weight_g: number }[];
	total_weight_g: number;
	allowed_actions: string[];
}

export interface ReceiptResult {
	carcass_count: number;
	total_weight_g: number;
	location: StorageLocationRef | null;
	product_stocks: { id: string; number: string; weight_g: number; expires_on: string }[];
}

export interface ProcessResult {
	source: { id: string; number: string; status: string; qty: string; weight_g: number };
	input_weight_g: number;
	output_weight_g: number;
	shrinkage_weight_g: number;
	yield_percent: number;
	outputs: { id: string; number: string; product_name: string; qty: string; unit: string; weight_g: number; expires_on: string; location: StorageLocationRef | null }[];
}

export interface LabelDocument {
	url: string;
	filename: string;
	content_type: string;
	size: number;
	page_count: number;
	expires_at: string;
}
export interface LabelResult {
	print_id: string;
	label_count: number;
	document: LabelDocument;
}
export interface LabelHistory {
	id: string;
	print_id: string;
	kind: string;
	target: { id: string; label: string };
	copies: number;
	printed_at: string;
	printed_by: { id: string; name: string };
	reason: string | null;
	is_reprint: boolean;
}
