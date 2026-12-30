// Tipe respons modul Penjualan — dari afms-api/docs/endpoints/05-penjualan.md §4.
// Field 💰 bersifat opsional: server menghilangkannya bila pengguna tak punya `finance.view`.
// Uang = int64 rupiah, bobot = int64 gram, qty = string desimal.

export interface DocRef {
	id?: string;
	number: string;
	status?: string;
	can_open: boolean;
}

export interface CustomerRef {
	id?: string;
	name: string;
	can_open: boolean;
}

export interface UserRef {
	id: string;
	name: string;
}

export interface PageMeta {
	next_cursor?: string | null;
	has_more?: boolean;
	total?: number;
}

export interface ExtraCost {
	kind: string;
	amount?: number;
	note?: string | null;
}

// ---------- Customer ----------
export interface Customer {
	id: string;
	name: string;
	type: string;
	company: string | null;
	phone: string | null;
	whatsapp: string | null;
	is_active: boolean;
	receivable_amount?: number;
}

export interface CustomerDetail extends Customer {
	email: string | null;
	tax_id: string | null;
	address: string | null;
	note: string | null;
	total_purchase_amount?: number;
	issued_invoice_count: number;
	total_paid_amount?: number;
	overdue_amount?: number;
	average_order_amount?: number | null;
	last_purchase_date: string | null;
	version: number;
	allowed_actions: string[];
}

export type CustomerTab = 'invoices' | 'sales-orders' | 'payments' | 'shipments';

export interface CustomerHistoryRow {
	id?: string;
	number: string | null;
	can_open: boolean;
	status?: string;
	invoice_date?: string;
	due_date?: string;
	order_date?: string;
	payment_date?: string;
	date?: string;
	method?: string;
	invoice_number?: string;
	receipt_number?: string;
	delivery_note_number?: string;
	destination_city?: string | null;
	total_qty?: string;
	qty_unit?: string | null;
	total_weight_g?: number;
	shipped_qty?: string;
	shipped_weight_g?: number;
	weight_diff_g?: number | null;
	total_amount?: number;
	outstanding_amount?: number;
	amount?: number;
}

// ---------- Sales Order ----------
export interface SalesOrder {
	id: string;
	number: string;
	status: string;
	customer: CustomerRef;
	order_date: string;
	sale_type: string;
	total_qty: string;
	qty_unit: string | null;
	total_weight_g: number;
	total_amount?: number;
	has_documents: boolean;
}

export interface SalesOrderSummary {
	order_count: number;
	total_weight_g: number;
	total_amount?: number;
}

export interface SalesOrderItem {
	id: string;
	type: string;
	title: string;
	subtitle: string | null;
	livestock?: { id?: string; eartag: string; can_open: boolean } | null;
	qty: string;
	unit: string;
	weight_g: number | null;
	last_weight_g: number | null;
	is_weight_overridden: boolean;
	price_unit: string;
	unit_price?: number;
	price_source: string;
	subtotal_amount?: number;
	expires_on?: string | null;
}

export interface DocumentFlow {
	weigh_note?: (DocRef & { head_count?: number; total_weight_g?: number | null }) | null;
	invoice?: (DocRef & { total_amount?: number | null }) | null;
	receipt?: (DocRef & { amount?: number | null }) | null;
	delivery_note?: (DocRef & { date?: string | null }) | null;
	shipment?: (DocRef & { date?: string | null }) | null;
	completion_state: string;
}

export interface SalesOrderDetail extends SalesOrder {
	price_basis: string;
	base_price?: number | null;
	customer_po: string | null;
	note: string | null;
	sales_batch_number: string | null;
	has_weight_override: boolean;
	items: SalesOrderItem[];
	subtotal_amount?: number;
	extra_costs?: ExtraCost[];
	submitted_at: string | null;
	cancelled_at: string | null;
	document_flow: DocumentFlow;
	/** `null` bila dibuat tanpa pengguna (mis. data historis yang diimpor). */
	created_by: UserRef | null;
	created_at: string;
	updated_at: string;
	version: number;
	allowed_actions: string[];
}

// ---------- Nota Timbang ----------
export interface WeighNote {
	id: string;
	number: string;
	status: string;
	customer: CustomerRef;
	date: string;
	sales_order: DocRef | null;
	head_count: number;
	total_weight_g: number | null;
	average_weight_g: number | null;
}

export interface WeighNoteSummary {
	note_count: number;
	head_count: number;
	total_weight_g: number;
	average_weight_g: number;
}

export interface WeighNoteLine {
	seq: number;
	eartag: string;
	livestock: { id?: string; eartag: string; can_open: boolean } | null;
	is_registered: boolean;
	category_name: string | null;
	weight_g: number;
}

export interface WeighNoteDetail extends WeighNote {
	lines: WeighNoteLine[];
	customer_address: string | null;
	customer_po: string | null;
	checker_name: string | null;
	/** null pada nota lama hasil migrasi. */
	created_by: UserRef | null;
	note: string | null;
	invoice: DocRef | null;
	receipt: DocRef | null;
	allowed_actions: string[];
}

// ---------- Surat Jalan ----------
export interface DeliveryNote {
	id: string;
	number: string;
	status: string;
	type: string;
	customer: CustomerRef;
	date: string;
	destination: string;
	destination_city: string | null;
	driver_name: string | null;
	vehicle: string | null;
	plate_number: string | null;
	shipment_status: string | null;
	line_count: number;
	total_qty: string;
	total_weight_g: number;
}

export interface DeliveryNoteItem {
	id: string;
	seq: number;
	source_type: string;
	title: string;
	subtitle: string | null;
	qty: string;
	unit: string;
	weight_g: number | null;
	note: string | null;
	/** `null` = baris manual. */
	invoice_item_id?: string | null;
}

export interface DeliveryNoteDetail extends DeliveryNote {
	shipment: (DocRef & { departed_at: string | null; received_at: string | null }) | null;
	items: DeliveryNoteItem[];
	purpose: string | null;
	origin_unit: string | null;
	destination_unit: string | null;
	invoice: DocRef | null;
	sales_order: DocRef | null;
	/** `null` bila dibuat tanpa pengguna (mis. data historis yang diimpor). */
	created_by: UserRef | null;
	note: string | null;
	void_reason: string | null;
	/** Untuk `PATCH` (Ubah Surat Jalan). */
	version?: number;
	allowed_actions: string[];
}

/** `GET /v1/delivery-notes/prefill` (05 §5.6). */
export interface DeliveryPrefill {
	invoice: DocRef;
	type: string;
	customer: { id: string; name: string; can_open: boolean };
	destination: string | null;
	purpose: string | null;
	origin_unit: string | null;
	destination_unit: string | null;
	items: { invoice_item_id: string; source_type: string; title: string; subtitle: string | null; qty: string; unit: string; weight_g: number | null }[];
}

// ---------- Pengiriman (tanpa field uang) ----------
export interface Shipment {
	id: string;
	number: string | null;
	status: string;
	delivery_note: DocRef;
	type: string;
	customer_name: string;
	date: string;
	destination: string;
	destination_city: string | null;
	driver_name: string | null;
	vehicle: string | null;
	plate_number: string | null;
	shipped_qty: string;
	shipped_weight_g: number;
	received_qty: string | null;
	received_weight_g: number | null;
	qty_diff: string | null;
	weight_diff_g: number | null;
	has_variance: boolean;
	allowed_actions: string[];
}

export interface ShipmentSummary {
	not_departed_count: number;
	in_transit_count: number;
	received_count: number;
}

export interface ShipmentItem {
	id: string;
	seq: number;
	title: string;
	subtitle: string | null;
	unit: string;
	shipped_qty: string;
	shipped_weight_g: number;
	received_qty: string | null;
	received_weight_g: number | null;
	is_different: boolean;
}

export interface ShipmentDetail extends Shipment {
	variance: { number: string; qty_diff: string; weight_diff_g: number } | null;
	items: ShipmentItem[];
	invoice: DocRef | null;
	sales_order: DocRef | null;
	departed_at: string | null;
	received_at: string | null;
	recipient_name: string | null;
	receive_note: string | null;
	/** `null` bila dibuat tanpa pengguna (mis. data historis yang diimpor). */
	created_by: UserRef | null;
	note: string | null;
}

// ---------- Jasa Aqiqah & Pupuk ----------
export interface ServiceRow {
	sales_order: DocRef;
	customer_name: string;
	order_date: string;
	kind: string;
	service_name: string;
	qty: string;
	unit: string;
	unit_price?: number;
	subtotal_amount?: number;
	invoice: DocRef | null;
}

export interface ServiceStat {
	amount?: number;
	order_count: number;
	qty: string;
	unit: string;
	/** Jumlah per satuan; satuan jasa bisa diganti di Master Data, jadi satu periode bisa memuat beberapa satuan. */
	quantities?: { qty: string; unit: string }[];
}

export interface ServiceSummary {
	aqiqah_this_month: ServiceStat;
	fertilizer_this_month: ServiceStat;
	filtered: ServiceStat;
}

export interface LookupCustomer {
	id: string;
	label: string;
	sublabel?: string;
	disabled?: boolean;
	type?: string;
	city?: string;
	is_active?: boolean;
}

// ---------- Catatan Jasa Aqiqah & Pupuk lama (07 §6.13.8) — hanya baca ----------
export interface LegacyServiceNoteItem {
	name: string;
	qty: string;
	unit: string;
	unit_price?: number;
	subtotal_amount?: number;
}

export interface LegacyServiceNote {
	id: string;
	number: string;
	date: string;
	customer: { id: string | null; name: string };
	kind: string;
	items: LegacyServiceNoteItem[];
	total_amount?: number;
	note: string | null;
	allowed_actions: string[];
}
