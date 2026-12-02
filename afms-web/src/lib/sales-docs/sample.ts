// DATA CONTOH (dari dummy-data/05-penjualan, "hari ini" = 13 Nov 2026) untuk Invoice, Kwitansi, Pembayaran.
// Dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan); halaman wajib menampilkan banner "Data contoh".
// Meniru perilaku server: field 💰 dihilangkan tanpa `finance.view`, aksi tulis dihilangkan tanpa `payment.manage`.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import type { PageInfo } from '#lib/server/list';
import invoicesJson from './sample/invoices.json';
import paymentsJson from './sample/payments.json';
import receiptsJson from './sample/receipts.json';
import type {
	CustomerOption,
	InvoiceDetail,
	InvoiceRow,
	InvoiceSummary,
	OpenInvoiceOption,
	PaymentDetail,
	PaymentRow,
	PaymentSummary,
	ReceiptDetail,
	ReceiptRow,
	ReceiptSummary
} from './types';

/** Field uang 💰 (hanya dengan finance.view). Objek/array di bawah kunci ini ikut hilang. */
export const MONEY_KEYS: ReadonlySet<string> = new Set([
	'total_amount',
	'paid_amount',
	'outstanding_amount',
	'overpaid_amount',
	'received_amount',
	'subtotal_amount',
	'invoice_total_amount',
	'invoice_shipping_amount',
	'amount',
	'amount_in_words',
	'unit_price',
	'extra_costs',
	'invoice_summary'
]);

/** Salinan dalam tanpa kunci uang (dihilangkan, bukan null). */
export function stripMoney<T>(value: T): T {
	if (Array.isArray(value)) return value.map(stripMoney) as T;
	if (value && typeof value === 'object') {
		const out: Record<string, unknown> = {};
		for (const [k, v] of Object.entries(value)) if (!MONEY_KEYS.has(k)) out[k] = stripMoney(v);
		return out as T;
	}
	return value;
}

/** Terapkan izin seperti server: tanpa finance.view → tanpa uang; tanpa payment.manage → tanpa aksi `record_*`. */
export function pruneForPermissions<T>(permissions: readonly string[], value: T): T {
	let v = can(permissions, 'finance.view') ? structuredClone(value) : stripMoney(value);
	if (v && typeof v === 'object' && !Array.isArray(v) && 'allowed_actions' in v) {
		const o = v as { allowed_actions: string[] };
		if (!can(permissions, 'payment.manage')) o.allowed_actions = o.allowed_actions.filter((a) => !a.startsWith('record_'));
	}
	return v;
}

type Query = Record<string, string>;
const inRange = (d: string, q: Query) => (!q.from || d >= q.from) && (!q.to || d <= q.to);
const statusIn = (s: string, q: Query) => !q.status || q.status.split(',').includes(s);
const sum = (rows: readonly InvoiceRow[], key: 'total_amount' | 'paid_amount' | 'outstanding_amount') =>
	rows.filter((r) => r.status !== 'cancelled').reduce((a, r) => a + (r[key] ?? 0), 0);

const INVOICES = invoicesJson.data as unknown as InvoiceRow[];
const INVOICE_DETAILS = invoicesJson.details as unknown as Record<string, InvoiceDetail>;
const RECEIPTS = receiptsJson.data as unknown as ReceiptRow[];
const RECEIPT_DETAILS = receiptsJson.details as unknown as Record<string, ReceiptDetail>;
const PAYMENTS = paymentsJson.data as unknown as PaymentRow[];
const PAYMENT_DETAILS = paymentsJson.details as unknown as Record<string, PaymentDetail>;

export interface SampleList<R, S> {
	items: R[];
	page: PageInfo;
	summary: S;
}

export function sampleInvoices(permissions: readonly string[], q: Query): SampleList<InvoiceRow, InvoiceSummary> {
	const match = (r: InvoiceRow) =>
		inRange(r.invoice_date, q) && statusIn(r.status, q) && (!q.customer_id || r.customer.id === q.customer_id);
	const p = paginateSample(INVOICES, {
		q: q.q,
		cursor: q.cursor,
		filter: match,
		haystack: (r) => `${r.number} ${r.customer.name} ${r.customer_po ?? ''}`
	});
	// Ringkasan mengikuti seluruh saringan (bukan halaman); cancelled dihitung di jumlah tetapi tidak di rupiah.
	const all = paginateSample(INVOICES, { q: q.q, filter: match, size: 1000, haystack: (r) => `${r.number} ${r.customer.name} ${r.customer_po ?? ''}` }).items;
	const summary: InvoiceSummary = {
		invoice_count: all.length,
		total_amount: sum(all, 'total_amount'),
		paid_amount: sum(all, 'paid_amount'),
		outstanding_amount: sum(all, 'outstanding_amount')
	};
	return { items: pruneForPermissions(permissions, p.items), page: p.page, summary: pruneForPermissions(permissions, summary) };
}

export function sampleInvoice(permissions: readonly string[], id: string): InvoiceDetail | null {
	const d = INVOICE_DETAILS[id];
	return d ? pruneForPermissions(permissions, d) : null;
}

export function sampleReceipts(permissions: readonly string[], q: Query): SampleList<ReceiptRow, ReceiptSummary> {
	const hay = (r: ReceiptRow) => `${r.number} ${r.payer_name} ${r.invoice.number}`;
	const match = (r: ReceiptRow) => inRange(r.date, q) && statusIn(r.status, q);
	const p = paginateSample(RECEIPTS, { q: q.q, cursor: q.cursor, filter: match, haystack: hay });
	const all = paginateSample(RECEIPTS, { q: q.q, filter: match, size: 1000, haystack: hay }).items;
	const live = all.filter((r) => r.status !== 'cancelled');
	const summary: ReceiptSummary = {
		receipt_count: all.length,
		total_amount: live.reduce((a, r) => a + (r.amount ?? 0), 0),
		paid_amount: live.filter((r) => r.status === 'paid').reduce((a, r) => a + (r.amount ?? 0), 0)
	};
	return { items: pruneForPermissions(permissions, p.items), page: p.page, summary: pruneForPermissions(permissions, summary) };
}

export function sampleReceipt(permissions: readonly string[], id: string): ReceiptDetail | null {
	const d = RECEIPT_DETAILS[id];
	return d ? pruneForPermissions(permissions, d) : null;
}

export function samplePayments(permissions: readonly string[], q: Query): SampleList<PaymentRow, PaymentSummary> {
	const hay = (r: PaymentRow) => `${r.number} ${r.invoice.number} ${PAYMENT_DETAILS[r.id]?.reference_number ?? ''}`;
	const match = (r: PaymentRow) =>
		inRange(r.payment_date, q) && statusIn(r.status, q) && (!q.method || r.method === q.method) && (!q.customer_id || r.customer.id === q.customer_id);
	const p = paginateSample(PAYMENTS, { q: q.q, cursor: q.cursor, filter: match, haystack: hay });
	const all = paginateSample(PAYMENTS, { q: q.q, filter: match, size: 1000, haystack: hay }).items;
	const live = all.filter((r) => r.status !== 'void'); // yang dibatalkan tidak dihitung (kedua angka)
	const summary: PaymentSummary = {
		transaction_count: live.length,
		received_amount: live.reduce((a, r) => a + (r.amount ?? 0), 0)
	};
	return { items: pruneForPermissions(permissions, p.items), page: p.page, summary: pruneForPermissions(permissions, summary) };
}

export function samplePayment(permissions: readonly string[], id: string): PaymentDetail | null {
	const d = PAYMENT_DETAILS[id];
	return d ? pruneForPermissions(permissions, d) : null;
}

/** Customer unik dari data contoh invoice (untuk saringan Customer bila lookup tidak tersedia). */
export function sampleCustomerOptions(): CustomerOption[] {
	const seen = new Map<string, CustomerOption>();
	for (const r of INVOICES) if (r.customer.id && !seen.has(r.customer.id)) seen.set(r.customer.id, { id: r.customer.id, label: r.customer.name, sublabel: null });
	return [...seen.values()].sort((a, b) => a.label.localeCompare(b.label, 'id'));
}

/** Invoice terbuka (sisa > 0, tidak batal), jatuh tempo terdekat di atas — meniru `lookups/open-invoices`. */
export function sampleOpenInvoices(permissions: readonly string[]): OpenInvoiceOption[] {
	return INVOICES.filter((r) => r.status !== 'cancelled' && (r.outstanding_amount ?? 0) > 0)
		.sort((a, b) => a.due_date.localeCompare(b.due_date))
		.map((r) =>
			pruneForPermissions(permissions, {
				id: r.id,
				label: r.number,
				sublabel: r.customer.name,
				disabled: false,
				customer_name: r.customer.name,
				due_date: r.due_date,
				is_overdue: r.is_overdue,
				status: r.status,
				total_amount: r.total_amount,
				paid_amount: r.paid_amount,
				outstanding_amount: r.outstanding_amount
			})
		);
}
