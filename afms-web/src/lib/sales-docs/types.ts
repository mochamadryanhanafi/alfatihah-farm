// Tipe respons API (kontrak: afms-api/docs/endpoints/05-penjualan.md §4.1, §4.6, §4.7, §4.9, §5.4, §5.5, §5.7).
// Field bertanda 💰 hanya dikirim bila pengguna punya `finance.view` → semuanya opsional di sini;
// bila tak ada, elemennya TIDAK dirender (bukan "Rp 0").

/** Rujukan dokumen. Bila `can_open: false`, server hanya mengirim `number` + `can_open`. */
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

// ---------- Invoice ----------

export interface InvoiceRow {
	id: string;
	number: string;
	status: string;
	customer: CustomerRef;
	invoice_date: string;
	due_date: string;
	is_overdue: boolean;
	customer_po: string | null;
	total_amount?: number;
	paid_amount?: number;
	outstanding_amount?: number;
}

export interface InvoiceSummary {
	invoice_count: number;
	total_amount?: number;
	paid_amount?: number;
	outstanding_amount?: number;
}

export interface InvoiceItem {
	/** Belum dikirim GET detail (kontrak 05 §4.6) — dibutuhkan `PATCH` untuk mengubah harga satuan; dipakai bila ada. */
	id?: string;
	seq: number;
	title: string;
	subtitle: string | null;
	qty: string;
	unit: string;
	weight_g: number | null;
	price_unit: string | null;
	unit_price?: number;
	subtotal_amount?: number;
}

export interface ExtraCost {
	kind: string;
	amount: number;
	note: string | null;
}

export interface InvoicePayment {
	id?: string;
	number: string;
	payment_date: string;
	method: string;
	reference_number: string | null;
	amount?: number;
	receipt?: DocRef | null;
	can_open: boolean;
}

export interface InvoiceDetail extends InvoiceRow {
	/** Belum ada di GET detail (kontrak 05 §4.6); ada di respons `PATCH`. Dikirim bila tersedia (07 §5.1). */
	version?: number;
	revision?: number;
	term_days: number;
	overdue_days: number;
	items: InvoiceItem[];
	subtotal_amount?: number;
	extra_costs?: ExtraCost[];
	overpaid_amount?: number;
	amount_in_words?: string;
	payments: InvoicePayment[];
	ship_date: string | null;
	ship_address: string | null;
	sale_type: string;
	sales_order: DocRef | null;
	weigh_note: DocRef | null;
	receipt: DocRef | null;
	delivery_note: DocRef | null;
	shipment: DocRef | null;
	issued_at: string;
	/** `null` bila dibuat tanpa pengguna (mis. data historis yang diimpor). */
	created_by: UserRef | null;
	cancellation: { by: UserRef; at: string; reason: string } | null;
	allowed_actions: string[];
}

// ---------- Kwitansi ----------

export interface ReceiptRow {
	id: string;
	number: string;
	status: string;
	payer_name: string;
	date: string;
	invoice: DocRef;
	amount?: number;
	print_count: number;
}

export interface ReceiptSummary {
	receipt_count: number;
	total_amount?: number;
	paid_amount?: number;
}

export interface ReceiptDetail extends ReceiptRow {
	amount_in_words?: string;
	purpose: string;
	/** Pembayaran yang menerbitkan kwitansi ini (05 §3); null = kwitansi lama. */
	payment?: DocRef | null;
	paid_amount?: number;
	outstanding_amount?: number;
	payments: InvoicePayment[];
	sales_order: DocRef | null;
	invoice_total_amount?: number;
	invoice_shipping_amount?: number;
	due_date: string;
	kind: string;
	receiver: UserRef;
	allowed_actions: string[];
}

// ---------- Pembayaran ----------

export interface PaymentRow {
	id: string;
	number: string;
	status: string;
	customer: CustomerRef;
	payment_date: string;
	method: string;
	invoice: DocRef;
	amount?: number;
}

export interface PaymentSummary {
	transaction_count: number;
	received_amount?: number;
}

export interface PaymentProof {
	upload_id: string;
	file_name: string;
	content_type: string;
	size: number;
	url: string;
}

export interface PaymentDetail extends PaymentRow {
	amount_in_words?: string;
	bank_account: string | null;
	reference_number: string | null;
	note: string | null;
	received_by: UserRef;
	proof: PaymentProof | null;
	receipt: DocRef | null;
	invoice_summary?: { total_amount: number; paid_amount: number; outstanding_amount: number };
	outcome: string;
	overpaid_amount?: number;
	void: { reason: string; at: string; by: UserRef } | null;
	allowed_actions: string[];
}

/** `GET /v1/lookups/open-invoices` */
export interface OpenInvoiceOption {
	id: string;
	label: string;
	sublabel: string;
	disabled: boolean;
	customer_name: string;
	due_date: string;
	is_overdue: boolean;
	status: string;
	total_amount?: number;
	paid_amount?: number;
	outstanding_amount?: number;
}

/** `GET /v1/lookups/customers` */
export interface CustomerOption {
	id: string;
	label: string;
	sublabel: string | null;
}
