// Tipe respons API modul Kandang & Stok. Sumber: afms-api/docs/endpoints/03-kandang-stok.md §4.
// Field 💰 bersifat opsional: dihilangkan server untuk peran tanpa izin uang (finance.view / master.view).

export interface Ref {
	id: string;
	name: string;
	code: string;
}
export interface UserRef {
	id: string;
	name: string;
}
export interface ItemRef {
	id: string;
	name: string;
	unit: string;
}

export type FillState = 'empty' | 'filled' | 'almost_full' | 'full';

export interface Block {
	id: string;
	name: string;
	code: string;
	pen: Ref;
	is_quarantine: boolean;
	capacity: number;
	population: number;
	remaining: number;
	fill_state: FillState;
	total_weight_g: number;
	sick_count: number;
}

export interface BlockEvent {
	livestock_id: string;
	eartag: string;
	direction: 'in' | 'out';
	from: { pen: Ref | null; block: Ref | null } | null;
	to: { pen: Ref | null; block: Ref | null } | null;
	date: string;
	actor_name: string;
	transfer_id: string | null;
}

export interface LivestockPreview {
	id: string;
	eartag: string;
	sex: string;
	breed: string | null;
	weight_g: number | null;
	health_status: string;
}

export interface BlockDetail extends Block {
	weighed_count: number;
	male_count: number;
	female_count: number;
	quarantined_count: number;
	avg_weight_g: number | null;
	max_weight_g: number | null;
	min_weight_g: number | null;
	last_weighing_date: string | null;
	updated_at: string;
	qr_payload: string;
	livestock_preview: LivestockPreview[];
	recent_events: BlockEvent[];
	allowed_actions: string[];
}

export interface Pen {
	id: string;
	name: string;
	code: string;
	capacity: number;
	population: number;
	utilization_pct: number;
	block_count: number;
	filled_block_count: number;
	avg_weight_g: number | null;
	sick_count: number;
	allowed_actions: string[];
}

export interface PenDetail extends Pen {
	farm_name?: string;
	total_weight_g: number;
	quarantined_count: number;
	unassigned_count: number;
	blocks: Block[];
}

export interface PensSummary {
	pen_count: number;
	block_count: number;
	capacity: number;
	population: number;
	utilization_pct: number;
	utilization_warning_pct: number;
	empty_block_count: number;
	empty_block_capacity: number;
}

export interface BlocksSummary {
	block_count: number;
	empty_block_count: number;
	empty_block_capacity: number;
}

export type TransferType = 'pen' | 'block' | 'animal';

export interface TransferItem {
	livestock_id: string;
	eartag: string;
	current_block: Ref | null;
	weight_g: number | null;
	health_status: string;
	result: string;
}

export interface Transfer {
	id: string;
	number: string;
	type: TransferType;
	status: string;
	date: string;
	source_pen: Ref;
	source_block: Ref | null;
	dest_pen: Ref;
	dest_block: Ref | null;
	livestock_count: number;
	reason: string;
	quarantine_reason: string | null;
	reason_note: string | null;
	notes?: string | null;
	pic: UserRef;
	quarantine_effect: string;
	quarantine_count: number;
	quarantine_items?: { livestock_id: string; eartag: string; quarantine_days?: number }[];
	items?: TransferItem[];
	created_by?: UserRef;
	created_at?: string;
	received_count?: number;
	remaining_count?: number;
	received_at?: string | null;
	allowed_actions: string[];
}

export interface TransfersSummary {
	transfer_count: number;
	count_by_type: Partial<Record<TransferType, number>>;
	livestock_moved_count: number;
}

export interface Shift {
	id: string;
	name: string;
	start_time: string;
	end_time: string;
}

export interface Handover {
	id: string;
	number: string;
	date: string;
	handover_time: string;
	from_shift: Shift;
	to_shift: Shift;
	pen: Ref;
	block: Ref | null;
	system_count: number;
	physical_count: number;
	difference: number;
	sick_count: number;
	quarantine_count: number;
	dead_count: number;
	feed_status: string;
	water_status: string;
	giver: UserRef;
	receiver: UserRef;
	issue?: string | null;
	follow_up?: string | null;
	notes?: string | null;
	variance?: { id: string; number: string } | null;
	created_at?: string;
	allowed_actions: string[];
}

export interface HandoversSummary {
	today_count: number;
	difference_count_this_month: number;
}

export interface StockItem {
	id: string;
	code: string;
	name: string;
	category: { id: string; name: string; kind: string };
	unit: string;
	package_unit: string | null;
	package_size_qty: string | null;
	on_hand_qty: string;
	min_qty: string;
	stock_status: string;
	status: string;
	in_qty?: string;
	out_qty?: string;
	default_supplier?: { id: string; name: string } | null;
	avg_price?: number; // 💰
	last_price?: number | null; // 💰
	stock_value_amount?: number; // 💰
	version: number;
	allowed_actions: string[];
}

export interface StockSummary {
	feed_used_qty: string;
	feed_unit: string;
	feed_used_by_item: { item_id: string; name: string; qty: string }[];
	usage_value_amount?: number; // 💰
	stock_value_amount?: number; // 💰
	below_minimum_count: number;
}

export interface StockDailyRow {
	date: string;
	opening_qty: string;
	in_qty: string;
	out_qty: string;
	closing_qty: string;
}

export interface StockDailySummary {
	unit: string;
	in_qty: string;
	out_qty: string;
}

export interface StockMovement {
	id: string;
	type: string;
	source_type: string;
	source_id: string;
	source_number: string | null;
	date: string;
	qty: string;
	unit: string;
	pen?: Ref | null;
	time_slot?: string | null;
	package_qty?: string | null;
	package_unit?: string | null;
	supplier_name?: string | null; // hanya pemegang master.view
	invoice_no?: string | null; // hanya pemegang master.view
	before_qty?: string | null;
	after_qty?: string | null;
	note?: string | null;
	actor_name: string;
	value_amount?: number; // 💰
	allowed_actions: string[];
}

export interface FeedingItem {
	id: string;
	item: ItemRef;
	qty: string;
	unit: string;
	avg_price?: number; // 💰
	value_amount?: number; // 💰
	allowed_actions?: string[];
}

export interface Feeding {
	id: string;
	number: string;
	date: string;
	time_slot: string;
	pen: Ref;
	block: Ref | null;
	officer: UserRef;
	purpose: string;
	notes: string | null;
	items: FeedingItem[];
	item_count: number;
	total_qty: string;
	unit: string;
	total_value_amount?: number; // 💰
	is_deleted?: boolean;
	created_at?: string;
	allowed_actions?: string[];
}

export interface FeedingsSummary {
	total_qty: string;
	unit: string;
	by_item: { item_id: string; name: string; qty: string }[];
	total_value_amount?: number; // 💰
}

export interface Lookup {
	id: string;
	label: string;
	sublabel?: string | null;
	disabled?: boolean;
	meta?: Record<string, unknown>;
}

export interface ListPayload<T, S> {
	data: T[];
	page: { next_cursor?: string | null; has_more?: boolean; total?: number };
	summary?: S;
}

// Pembelian persediaan (kontrak 03 §4.8). Seluruh field uang selalu dikirim karena endpoint hanya untuk pemegang master.view.
export interface PurchaseLine {
	id: string;
	item: ItemRef;
	qty: string;
	unit: string;
	package_qty?: string | null;
	package_unit?: string | null;
	unit_price?: number; // 💰
	line_amount?: number; // 💰
}

export interface StockPurchase {
	id: string;
	delivery_date: string;
	invoice_no: string | null;
	supplier: { id: string; name: string } | null;
	pen: Ref | null;
	payment_status: string;
	paid_date: string | null;
	pic: UserRef;
	notes: string | null;
	items: PurchaseLine[];
	total_amount?: number; // 💰
	cost?: { id: string; number: string; amount?: number };
	allowed_actions: string[];
}

export interface PurchasesSummary {
	total_amount?: number;
	purchase_count: number;
	active_supplier_count: number;
	unpaid_amount?: number;
	paid_amount?: number;
}

// Data awal formulir Catat Pemberian (kontrak 03 §5.6.2). Tanpa field uang.
export interface FeedingFormData {
	default_time_slot: string;
	default_date: string;
	officer: UserRef;
	default_pen: Ref | null;
	default_purpose: string;
	items: { item_id: string; name: string; unit: string; on_hand_qty: string; package_unit: string | null; package_size_qty: string | null }[];
}

// Kandidat ternak untuk Buat Mutasi (kontrak 03 §5.2.2).
export interface TransferCandidate {
	livestock_id: string;
	eartag: string;
	sex: string;
	weight_g: number;
	pen: Ref;
	block: Ref | null;
	health_status: string;
	is_quarantined: boolean;
	quarantine_day?: number | null;
}
