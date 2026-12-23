// DATA CONTOH modul Penjualan (fiktif) — dipakai HANYA saat API membalas 501 (endpoint belum ada).
// Sumber: dummy-data/05-penjualan/ (daftar + semua detail digabung per sumber daya di sample/*.json).
// Meniru perilaku server: field 💰 hilang tanpa `finance.view`, DocRef tanpa izin sasaran → {number, can_open:false}.
import { can } from '#lib/auth/can';
import customersJson from './sample/customers.json';
import deliveryNotesJson from './sample/delivery-notes.json';
import lookupCustomersJson from './sample/lookups-customers.json';
import salesOrdersJson from './sample/sales-orders.json';
import servicesJson from './sample/services.json';
import shipmentsJson from './sample/shipments.json';
import weighNotesJson from './sample/weigh-notes.json';
import { dateRange, type PeriodKey } from './period';
import type {
	Customer,
	CustomerDetail,
	CustomerHistoryRow,
	CustomerTab,
	DeliveryNote,
	DeliveryNoteDetail,
	LookupCustomer,
	PageMeta,
	SalesOrder,
	SalesOrderDetail,
	SalesOrderSummary,
	ServiceRow,
	ServiceSummary,
	Shipment,
	ShipmentDetail,
	ShipmentSummary,
	WeighNote,
	WeighNoteDetail,
	WeighNoteSummary
} from './types';

type Perms = readonly string[];

// ---------- Penghilangan field 💰 & DocRef (meniru server) ----------

/** Kunci uang (💰): semua `*_amount`, `amount`, `unit_price`, `default_price`, `base_price`, `extra_costs`. */
function isMoneyKey(k: string): boolean {
	return k === 'amount' || k === 'unit_price' || k === 'default_price' || k === 'base_price' || k === 'extra_costs' || k.endsWith('_amount');
}

/** Izin pembuka tiap jenis rujukan (kontrak §2.2). */
const REF_PERM: Record<string, string> = {
	customer: 'customer.view',
	sales_order: 'sales.view',
	weigh_note: 'sales.view',
	invoice: 'invoice.view',
	receipt: 'payment.view',
	delivery_note: 'sales.view',
	shipment: 'shipment.view',
	livestock: 'livestock.view'
};

function isRef(v: unknown): v is Record<string, unknown> {
	return Boolean(v) && typeof v === 'object' && !Array.isArray(v) && typeof (v as Record<string, unknown>).can_open === 'boolean';
}

/** Hilangkan uang bila tanpa `finance.view`; tutup rujukan yang izin sasarannya tidak ada. */
export function pruneSample<T>(data: T, permissions: Perms): T {
	const money = can(permissions, 'finance.view');
	const walk = (node: unknown, key?: string): unknown => {
		if (Array.isArray(node)) return node.map((x) => walk(x, key));
		if (node && typeof node === 'object') {
			const o = node as Record<string, unknown>;
			if (key && REF_PERM[key] && isRef(o) && !can(permissions, REF_PERM[key])) {
				const keep: Record<string, unknown> = { can_open: false };
				if ('number' in o) keep.number = o.number;
				if ('name' in o) keep.name = o.name;
				if ('eartag' in o) keep.eartag = o.eartag;
				return keep;
			}
			const out: Record<string, unknown> = {};
			for (const [k, v] of Object.entries(o)) {
				if (!money && isMoneyKey(k)) continue;
				out[k] = walk(v, k);
			}
			return out;
		}
		return node;
	};
	return walk(data) as T;
}

// ---------- Paging & saringan ----------

export interface SampleQuery {
	q?: string;
	cursor?: string;
	status?: string;
	type?: string;
	customer_id?: string;
	sale_type?: string;
	is_active?: string;
	sort?: string;
	period?: string;
	from?: string;
	to?: string;
	[k: string]: string | undefined;
}

export interface SamplePage<T, S> {
	rows: T[];
	page: PageMeta;
	summary: S | undefined;
}

function page<T>(all: T[], cursor: string | undefined, size = 10): { rows: T[]; page: PageMeta } {
	const start = Math.max(0, Number.parseInt(cursor ?? '0', 10) || 0);
	const rows = all.slice(start, start + size);
	const end = start + rows.length;
	return { rows, page: { total: all.length, has_more: end < all.length, next_cursor: end < all.length ? String(end) : null } };
}

function norm(s: string): string {
	return s.toLowerCase().replace(/[-\s]/g, '');
}

function inRange(dateStr: string, q: SampleQuery, today: string): boolean {
	const period = (q.period || (q.from || q.to ? 'custom' : 'all')) as PeriodKey;
	const r = dateRange(period, today, q.from, q.to);
	if (!r) return true;
	return dateStr >= r.from && dateStr <= r.to;
}

const sum = (xs: number[]) => xs.reduce((a, b) => a + b, 0);

// ---------- Customer ----------

const C = customersJson as unknown as {
	list: Customer[];
	summary: { customer_count: number; receivable_amount: number };
	details: Record<string, CustomerDetail>;
	tabs: Record<string, Partial<Record<CustomerTab, { data?: CustomerHistoryRow[] } | CustomerHistoryRow[]>>>;
};

export function sampleCustomers(permissions: Perms, q: SampleQuery) {
	const needle = q.q ? norm(q.q) : '';
	const rows = C.list.filter((c) => {
		if (q.type && !q.type.split(',').includes(c.type)) return false;
		if (q.is_active === 'true' && !c.is_active) return false;
		if (q.is_active === 'false' && c.is_active) return false;
		if (needle && !norm([c.name, c.company ?? '', c.phone ?? '', c.whatsapp ?? ''].join(' ')).includes(needle)) return false;
		return true;
	});
	if (q.sort === '-receivable_amount') rows.sort((a, b) => (b.receivable_amount ?? 0) - (a.receivable_amount ?? 0));
	const p = page(rows, q.cursor);
	return pruneSample({ rows: p.rows, page: p.page, summary: C.summary }, permissions);
}

export function sampleCustomer(id: string, permissions: Perms): CustomerDetail | null {
	const d = C.details[id];
	if (!d) return null;
	const out = pruneSample(structuredClone(d), permissions);
	// Tanpa izin kelola, server mengirim allowed_actions kosong (peran management/farm-manager).
	if (!can(permissions, 'customer.manage')) out.allowed_actions = [];
	return out;
}

const TAB_PERM: Record<CustomerTab, string> = {
	invoices: 'invoice.view',
	'sales-orders': 'sales.view',
	payments: 'payment.view',
	shipments: 'shipment.view'
};

export function sampleCustomerTab(id: string, tab: CustomerTab, permissions: Perms, cursor?: string) {
	const raw = C.tabs[id]?.[tab];
	const all = (Array.isArray(raw) ? raw : (raw?.data ?? [])) as CustomerHistoryRow[];
	const p = page(all, cursor);
	const canOpen = can(permissions, TAB_PERM[tab]);
	const rows = p.rows.map((r) => {
		if (canOpen) return r;
		const { id: _drop, status: _s, ...rest } = r;
		void _drop;
		void _s;
		return { ...rest, can_open: false };
	});
	return pruneSample({ rows, page: p.page }, permissions);
}

export function sampleLookupCustomers(): LookupCustomer[] {
	return lookupCustomersJson as unknown as LookupCustomer[];
}

// ---------- Sales Order ----------

const SO = salesOrdersJson as unknown as { list: SalesOrder[]; details: Record<string, SalesOrderDetail> };

export function sampleSalesOrders(permissions: Perms, q: SampleQuery, today: string): SamplePage<SalesOrder, SalesOrderSummary> {
	const needle = q.q ? q.q.toLowerCase() : '';
	const rows = SO.list.filter((r) => {
		if (q.status && !q.status.split(',').includes(r.status)) return false;
		if (q.customer_id && r.customer.id !== q.customer_id) return false;
		if (q.sale_type && r.sale_type !== q.sale_type) return false;
		if (!inRange(r.order_date, q, today)) return false;
		const po = SO.details[r.id]?.customer_po ?? '';
		if (needle && !`${r.number} ${r.customer.name} ${po}`.toLowerCase().includes(needle)) return false;
		return true;
	});
	const counted = q.status?.includes('cancelled') ? rows : rows.filter((r) => r.status !== 'cancelled');
	const summary: SalesOrderSummary = {
		order_count: rows.length,
		total_weight_g: sum(counted.map((r) => r.total_weight_g)),
		total_amount: sum(counted.map((r) => r.total_amount ?? 0))
	};
	const p = page(rows, q.cursor);
	return pruneSample({ rows: p.rows, page: p.page, summary }, permissions);
}

export function sampleSalesOrder(id: string, permissions: Perms): SalesOrderDetail | null {
	const d = SO.details[id];
	if (!d) return null;
	const out = pruneSample(structuredClone(d), permissions);
	if (!can(permissions, 'sales.manage')) out.allowed_actions = [];
	return out;
}

// ---------- Nota Timbang ----------

const WN = weighNotesJson as unknown as { list: WeighNote[]; details: Record<string, WeighNoteDetail> };

export function sampleWeighNotes(permissions: Perms, q: SampleQuery, today: string): SamplePage<WeighNote, WeighNoteSummary> {
	const needle = q.q ? q.q.toLowerCase() : '';
	const rows = WN.list.filter((r) => {
		if (q.status && r.status !== q.status) return false;
		if (q.customer_id && r.customer.id !== q.customer_id) return false;
		if (!inRange(r.date, q, today)) return false;
		if (needle) {
			const eartags = (WN.details[r.id]?.lines ?? []).map((l) => l.eartag).join(' ');
			if (!`${r.number} ${r.customer.name} ${eartags}`.toLowerCase().includes(needle)) return false;
		}
		return true;
	});
	const counted = q.status === 'cancelled' ? rows : rows.filter((r) => r.status !== 'cancelled');
	const heads = sum(counted.map((r) => r.head_count));
	const weightG = sum(counted.map((r) => r.total_weight_g ?? 0));
	const summary: WeighNoteSummary = {
		note_count: rows.length,
		head_count: heads,
		total_weight_g: weightG,
		average_weight_g: heads > 0 ? Math.round(weightG / heads) : 0
	};
	const p = page(rows, q.cursor);
	return pruneSample({ rows: p.rows, page: p.page, summary }, permissions);
}

export function sampleWeighNote(id: string, permissions: Perms): WeighNoteDetail | null {
	const d = WN.details[id];
	return d ? pruneSample(structuredClone(d), permissions) : null;
}

// ---------- Surat Jalan ----------

const DN = deliveryNotesJson as unknown as { list: DeliveryNote[]; details: Record<string, DeliveryNoteDetail> };

export function sampleDeliveryNotes(permissions: Perms, q: SampleQuery, today: string): SamplePage<DeliveryNote, undefined> {
	const needle = q.q ? q.q.toLowerCase() : '';
	const rows = DN.list.filter((r) => {
		if (q.type && r.type !== q.type) return false;
		if (q.status && r.status !== q.status) return false;
		if (q.customer_id && r.customer.id !== q.customer_id) return false;
		if (!inRange(r.date, q, today)) return false;
		if (needle && !`${r.number} ${r.customer.name} ${r.driver_name ?? ''} ${r.vehicle ?? ''} ${r.plate_number ?? ''}`.toLowerCase().includes(needle)) return false;
		return true;
	});
	const p = page(rows, q.cursor);
	return pruneSample({ rows: p.rows, page: p.page, summary: undefined }, permissions);
}

export function sampleDeliveryNote(id: string, permissions: Perms): DeliveryNoteDetail | null {
	const d = DN.details[id];
	if (!d) return null;
	const out = pruneSample(structuredClone(d), permissions);
	if (!can(permissions, 'shipment.manage')) out.allowed_actions = out.allowed_actions.filter((a) => a !== 'depart');
	return out;
}

// ---------- Pengiriman ----------

const SH = shipmentsJson as unknown as { list: Shipment[]; details: Record<string, ShipmentDetail> };

/** Aksi pengiriman butuh `shipment.manage`; `view_pdf` butuh `shipment.view`. */
function shipmentActions(actions: string[], permissions: Perms): string[] {
	return can(permissions, 'shipment.manage') ? actions : actions.filter((a) => a === 'view_pdf');
}

export function sampleShipments(permissions: Perms, q: SampleQuery, today: string): SamplePage<Shipment, ShipmentSummary> {
	const needle = q.q ? q.q.toLowerCase() : '';
	// KPI mengikuti period/q/customer tetapi TIDAK status (kontrak §5.8).
	const base = SH.list.filter((r) => {
		if (q.customer_id) {
			const dn = DN.list.find((d) => d.number === r.delivery_note.number);
			if (!dn || dn.customer.id !== q.customer_id) return false;
		}
		if (!inRange(r.date, q, today)) return false;
		if (needle && !`${r.delivery_note.number} ${r.customer_name} ${r.driver_name ?? ''} ${r.vehicle ?? ''} ${r.plate_number ?? ''}`.toLowerCase().includes(needle)) return false;
		return r.status !== 'cancelled' || q.status === 'cancelled';
	});
	const count = (s: string[]) => base.filter((r) => s.includes(r.status)).length;
	const summary: ShipmentSummary = {
		not_departed_count: count(['not_departed']),
		in_transit_count: count(['in_transit']),
		received_count: count(['received', 'completed'])
	};
	const rows = q.status ? base.filter((r) => q.status!.split(',').includes(r.status)) : base;
	const p = page(rows, q.cursor);
	const masked = pruneSample({ rows: p.rows, page: p.page, summary }, permissions);
	masked.rows = masked.rows.map((r) => ({ ...r, allowed_actions: shipmentActions(r.allowed_actions, permissions) }));
	return masked;
}

export function sampleShipment(id: string, permissions: Perms): ShipmentDetail | null {
	const d = SH.details[id];
	if (!d) return null;
	const out = pruneSample(structuredClone(d), permissions);
	out.allowed_actions = shipmentActions(out.allowed_actions, permissions);
	return out;
}

// ---------- Jasa Aqiqah & Pupuk ----------

const SV = servicesJson as unknown as {
	aqiqah: ServiceRow[];
	fertilizer: ServiceRow[];
	summary: ServiceSummary;
};

export function sampleServices(permissions: Perms, kind: string, q: SampleQuery) {
	const all = kind === 'fertilizer' ? SV.fertilizer : SV.aqiqah;
	const needle = q.q ? q.q.toLowerCase() : '';
	const rows = all.filter((r) => !needle || `${r.sales_order.number} ${r.customer_name}`.toLowerCase().includes(needle));
	const filtered = {
		order_count: rows.length,
		qty: String(sum(rows.map((r) => Number(r.qty)))),
		unit: [...new Set(rows.map((r) => r.unit))].join('/'),
		amount: sum(rows.map((r) => r.subtotal_amount ?? 0))
	};
	const summary: ServiceSummary = { ...SV.summary, filtered };
	const p = page(rows, q.cursor);
	return pruneSample({ rows: p.rows, page: p.page, summary }, permissions);
}
