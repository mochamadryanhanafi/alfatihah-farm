// DATA CONTOH (fiktif) modul Pemotongan & Gudang — dipakai HANYA saat API membalas 501.
// Berkas JSON disalin dari dummy-data/04-pemotongan-gudang (badan respons persis kontrak 04).
// Meniru perilaku server: field 💰 dihilangkan tanpa izin, saringan/urutan/ringkasan dihitung ulang.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import batchesList from './sample/slaughter-batches.list.json';
import batchScheduled from './sample/slaughter-batches.get.scheduled.json';
import batchSlaughtering from './sample/slaughter-batches.get.slaughtering.json';
import batchRecorded from './sample/slaughter-batches.get.carcass-recorded.json';
import batchCompleted from './sample/slaughter-batches.get.completed.super-admin.json';
import batchSick from './sample/slaughter-batches.get.completed-sick.json';
import batchCancelled from './sample/slaughter-batches.get.cancelled.json';
import carcassList from './sample/carcasses.list.json';
import carcassFresh from './sample/carcasses.get.fresh.json';
import carcassStored from './sample/carcasses.get.stored.json';
import carcassProcessed from './sample/carcasses.get.processed.json';
import carcassShipped from './sample/carcasses.get.shipped.json';
import carcassRejected from './sample/carcasses.get.rejected.json';
import warehouseList from './sample/warehouses.list.json';
import whUtama from './sample/warehouses.get.cold-storage-utama.json';
import whChiller from './sample/warehouses.get.chiller-cadangan.json';
import whFreezer from './sample/warehouses.get.freezer-1.json';
import stockAll from './sample/product-stocks.list.condition-all.json';
import stFefo from './sample/product-stocks.get.fefo-first.json';
import stNear from './sample/product-stocks.get.near-expiry.cold-storage.json';
import stProcess from './sample/product-stocks.get.from-process.json';
import stMany from './sample/product-stocks.get.many-movements.json';
import stOut from './sample/product-stocks.get.out-of-stock.json';
import stReserved from './sample/product-stocks.get.reserved.json';
import stUnplaced from './sample/product-stocks.get.unplaced.json';
import type {
	AgingBucket,
	Carcass,
	CarcassDetail,
	CarcassSummary,
	PageInfo,
	ProductStock,
	ProductStockDetail,
	ProductStockSummary,
	SlaughterBatch,
	SlaughterBatchDetail,
	SlaughterBatchSummary,
	Warehouse,
	WarehouseDetail,
	WarehouseSummary
} from './types';

const clone = <T>(v: unknown): T => structuredClone(v) as T;
const data = <T>(file: unknown): T => (file as { data: T }).data;
const asList = <T, S>(file: unknown) => file as { data: T[]; summary: S };

export interface SampleList<T, S> {
	items: T[];
	page: PageInfo;
	summary: S;
	filteredTotal: number;
}

const csv = (v: string | undefined): string[] | null => (v ? v.split(',').map((s) => s.trim()).filter(Boolean) : null);
const inRange = (d: string, q: { from?: string; to?: string }) => (!q.from || d >= q.from) && (!q.to || d <= q.to);

// ---------------- Pemotongan ----------------
const BATCH_ROWS = asList<SlaughterBatch, SlaughterBatchSummary>(batchesList);
const BATCH_DETAILS = [batchScheduled, batchSlaughtering, batchRecorded, batchCompleted, batchSick, batchCancelled].map((f) => data<SlaughterBatchDetail>(f));

export function sampleBatches(q: { status?: string; from?: string; to?: string; cursor?: string }): SampleList<SlaughterBatch, SlaughterBatchSummary> {
	const statuses = csv(q.status);
	const r = paginateSample(BATCH_ROWS.data, {
		cursor: q.cursor,
		filter: (b) => (!statuses || statuses.includes(b.status)) && inRange(b.slaughter_date, q)
	});
	return { ...r, summary: BATCH_ROWS.summary };
}

/** Hilangkan field 💰 (finance.view) dan aksi di luar izin — meniru server. */
export function sampleBatchDetail(permissions: readonly string[], id: string): SlaughterBatchDetail | null {
	const src = BATCH_DETAILS.find((b) => b.id === id);
	if (!src) return null;
	const b = clone<SlaughterBatchDetail>(src);
	if (!can(permissions, 'finance.view')) {
		delete b.service_fee_per_head_amount;
		delete b.service_fee_total_amount;
		delete b.cost;
	}
	if (!can(permissions, 'slaughter.manage')) {
		b.allowed_actions = [];
		for (const it of b.items) it.allowed_actions = [];
	}
	return b;
}

// ---------------- Karkas ----------------
const CARCASS_ROWS = asList<Carcass, CarcassSummary>(carcassList);
const CARCASS_DETAILS = [carcassFresh, carcassStored, carcassProcessed, carcassShipped, carcassRejected].map((f) => data<CarcassDetail>(f));

export function sampleCarcasses(q: { status?: string; q?: string; from?: string; to?: string; slaughter_batch_id?: string; cursor?: string }): SampleList<Carcass, CarcassSummary> {
	const statuses = csv(q.status);
	const r = paginateSample(CARCASS_ROWS.data, {
		q: q.q,
		cursor: q.cursor,
		haystack: (c) => `${c.eartag} ${c.number}`,
		filter: (c) => (!statuses || statuses.includes(c.status)) && inRange(c.slaughter_date, q)
	});
	return { ...r, summary: CARCASS_ROWS.summary };
}

/** Karkas tanpa berkas detail contoh: detail ringkas dari baris daftar (tanpa asal ternak/penyimpanan). */
export function sampleCarcassDetail(id: string): CarcassDetail | null {
	const full = CARCASS_DETAILS.find((c) => c.id === id);
	if (full) return clone<CarcassDetail>(full);
	const row = CARCASS_ROWS.data.find((c) => c.id === id);
	return row ? clone<CarcassDetail>(row) : null;
}

// ---------------- Cold Storage ----------------
const WH_ROWS = asList<Warehouse, WarehouseSummary>(warehouseList);
const WH_DETAILS = [whUtama, whChiller, whFreezer].map((f) => data<WarehouseDetail>(f));

export function sampleWarehouses(permissions: readonly string[], q: { type?: string; cursor?: string }): SampleList<Warehouse, WarehouseSummary> {
	const r = paginateSample(WH_ROWS.data, { cursor: q.cursor, filter: (w) => !q.type || w.type === q.type });
	const summary = clone<WarehouseSummary>(WH_ROWS.summary);
	const manage = can(permissions, 'inventory.manage');
	for (const p of summary.pending_batches) p.allowed_actions = manage ? p.allowed_actions : [];
	return { ...r, summary };
}

export function sampleWarehouseDetail(id: string, occupancy: string | undefined): WarehouseDetail | null {
	const src = WH_DETAILS.find((w) => w.id === id);
	if (!src) return null;
	const w = clone<WarehouseDetail>(src);
	if (occupancy === 'occupied' || occupancy === 'empty') {
		for (const z of w.zones) {
			z.locations = z.locations.filter((l) => (occupancy === 'occupied' ? l.stocks.length > 0 : l.stocks.length === 0));
			z.location_count = z.locations.length;
			z.stock_weight_g = z.locations.reduce((s, l) => s + l.stock_weight_g, 0);
		}
		w.zones = w.zones.filter((z) => z.locations.length > 0);
	}
	return w;
}

// ---------------- Produk Daging Potong (LOT) ----------------
const STOCK_ROWS = asList<ProductStock, ProductStockSummary>(stockAll).data;
const STOCK_DETAILS = [stFefo, stNear, stProcess, stMany, stOut, stReserved, stUnplaced].map((f) => data<ProductStockDetail>(f));

const BUCKETS: { bucket: string; max: number }[] = [
	{ bucket: 'd0_7', max: 7 },
	{ bucket: 'd8_30', max: 30 },
	{ bucket: 'd31_90', max: 90 },
	{ bucket: 'd90_plus', max: Infinity }
];

function matchCondition(s: ProductStock, condition: string): boolean {
	switch (condition) {
		case 'in_stock':
			return s.weight_g > 0;
		case 'near_expiry':
			return s.weight_g > 0 && s.days_to_expiry >= 0 && s.days_to_expiry <= 7;
		case 'expired':
			return s.weight_g > 0 && s.days_to_expiry < 0;
		case 'out_of_stock':
			return s.weight_g === 0;
		default:
			return true; // all
	}
}

function matchQuery(s: ProductStock, q: string): boolean {
	const text = q.trim().toLowerCase().replace(/^no\.?\s*/, '');
	if (!text) return true;
	if (s.product_type.name.toLowerCase().includes(text)) return true;
	return /^\d+$/.test(text) ? Number(text) === Number(s.number) || s.number.includes(text) : false;
}

const SORTS: Record<string, (a: ProductStock, b: ProductStock) => number> = {
	fefo: (a, b) => a.expires_on.localeCompare(b.expires_on) || a.received_on.localeCompare(b.received_on) || a.number.localeCompare(b.number),
	fifo: (a, b) => a.received_on.localeCompare(b.received_on) || a.number.localeCompare(b.number),
	newest: (a, b) => b.number.localeCompare(a.number)
};

export function sampleStocks(q: { condition?: string; sort?: string; q?: string; cursor?: string }): SampleList<ProductStock, ProductStockSummary> {
	const condition = q.condition ?? 'in_stock';
	const byCondition = STOCK_ROWS.filter((s) => matchCondition(s, condition)); // ringkasan ikut kondisi, bukan pencarian
	const sorted = [...byCondition].sort(SORTS[q.sort ?? 'fefo'] ?? SORTS.fefo);
	const r = paginateSample(sorted, { cursor: q.cursor, filter: (s) => matchQuery(s, q.q ?? '') });

	const totalQty = byCondition.reduce((sum, s) => sum + Number(s.qty), 0);
	const summary: ProductStockSummary = {
		stock_count: byCondition.length,
		total_qty: String(Math.round(totalQty * 100) / 100),
		total_weight_g: byCondition.reduce((sum, s) => sum + s.weight_g, 0)
	};
	if (condition === 'in_stock' || condition === 'all') {
		summary.aging = BUCKETS.map<AgingBucket>(({ bucket, max }, i) => {
			const min = i === 0 ? -Infinity : BUCKETS[i - 1].max;
			const rows = byCondition.filter((s) => s.age_days > min && s.age_days <= max);
			return { bucket, weight_g: rows.reduce((sum, s) => sum + s.weight_g, 0), stock_count: rows.length };
		});
	}
	return { ...r, summary };
}

/** Stok tanpa berkas detail contoh: detail ringkas dari baris daftar. HPP/nilai stok hanya untuk finance.view / inventory.manage. */
export function sampleStockDetail(permissions: readonly string[], id: string): ProductStockDetail | null {
	const src = STOCK_DETAILS.find((s) => s.id === id);
	let d: ProductStockDetail;
	if (src) d = clone<ProductStockDetail>(src);
	else {
		const row = STOCK_ROWS.find((s) => s.id === id);
		if (!row) return null;
		d = {
			...clone<ProductStock>(row),
			initial_weight_g: row.weight_g,
			fefo_rank: null,
			production_date: null,
			note: null,
			slaughter_batch: null,
			source_carcasses: [],
			recent_movements: [],
			shipments: [],
			version: 1,
			allowed_actions: []
		};
	}
	if (!can(permissions, 'finance.view') && !can(permissions, 'inventory.manage')) {
		delete d.cost_per_kg_price;
		delete d.stock_value_amount;
	}
	if (!can(permissions, 'inventory.manage')) d.allowed_actions = [];
	return d;
}
