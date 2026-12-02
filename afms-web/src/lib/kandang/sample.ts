// DATA CONTOH modul Kandang & Stok. Dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan);
// halaman wajib menampilkan banner "Data contoh". Sumber: dummy-data/03-kandang-stok (disalin seperlunya ke ./sample).
// Meniru perilaku server: field 💰 dihilangkan untuk peran tanpa izin uang; pembelian di Kartu Stok tanpa
// supplier/nota untuk peran tanpa master.view.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import { canSeeMoney } from './helpers';
import type {
	Block,
	BlockDetail,
	BlocksSummary,
	Feeding,
	FeedingsSummary,
	Handover,
	HandoversSummary,
	ListPayload,
	Lookup,
	Pen,
	PenDetail,
	PensSummary,
	StockDailyRow,
	StockDailySummary,
	StockItem,
	StockMovement,
	StockSummary,
	Transfer,
	TransfersSummary
} from './types';

import pensList from './sample/pens-list.json';
import pensDetail from './sample/pens-detail.json';
import blocksList from './sample/blocks-list.json';
import blocksDetail from './sample/blocks-detail.json';
import transfersList from './sample/transfers-list.json';
import transfersDetail from './sample/transfers-detail.json';
import handoversList from './sample/handovers-list.json';
import handoversDetail from './sample/handovers-detail.json';
import stockListToday from './sample/stock-list-today.json';
import stockListMonth from './sample/stock-list-month.json';
import stockDetail from './sample/stock-detail.json';
import stockDaily from './sample/stock-daily.json';
import stockMovements from './sample/stock-movements.json';
import feedingsMonth from './sample/feedings-month.json';
import feedingsToday from './sample/feedings-today.json';
import feedingsDetail from './sample/feedings-detail.json';

type Q = Record<string, string>;

const MONEY_KEY = /(_amount|^avg_price|^last_price)$/;

/** Hapus field 💰 (rekursif) bila peran tanpa izin uang; baris pembelian tanpa supplier/nota bila tanpa master.view. */
export function pruneKandang<T>(value: T, permissions: readonly string[]): T {
	const money = canSeeMoney(permissions);
	const purchase = can(permissions, 'master.view');
	const walk = (o: unknown): unknown => {
		if (Array.isArray(o)) return o.map(walk);
		if (o && typeof o === 'object') {
			const rec = o as Record<string, unknown>;
			const isPurchaseRow = rec.type === 'purchase' && rec.source_type === 'purchase';
			const out: Record<string, unknown> = {};
			for (const [k, v] of Object.entries(rec)) {
				if (!money && MONEY_KEY.test(k)) continue;
				if (!purchase && isPurchaseRow && (k === 'supplier_name' || k === 'invoice_no')) continue;
				out[k] = walk(v);
			}
			return out;
		}
		return o;
	};
	return walk(value) as T;
}

const clone = <T>(v: T): T => structuredClone(v);
const finish = <T>(v: T, perms: readonly string[]): T => pruneKandang(clone(v), perms);

// --- Kandang & blok ---------------------------------------------------------------------------
export function samplePens(perms: readonly string[], q: Q): ListPayload<Pen, PensSummary> {
	const all = pensList.data as unknown as Pen[];
	const p = paginateSample(all, { q: q.q, haystack: (r) => `${r.name} ${r.code}`, size: 100 });
	return finish({ data: p.items, page: p.page, summary: pensList.summary as PensSummary }, perms);
}

export function samplePen(perms: readonly string[], id: string): PenDetail | null {
	const hit = (pensDetail as unknown as PenDetail[]).find((p) => p.id === id);
	return hit ? finish(hit, perms) : null;
}

export function sampleBlocks(perms: readonly string[], q: Q): ListPayload<Block, BlocksSummary> {
	const all = blocksList.data as unknown as Block[];
	const p = paginateSample(all, {
		filter: (b) => (!q.pen_id || b.pen.id === q.pen_id) && (q.is_empty !== 'true' || b.population === 0),
		size: 100
	});
	return finish({ data: p.items, page: p.page, summary: blocksList.summary as BlocksSummary }, perms);
}

export function sampleBlock(perms: readonly string[], id: string): BlockDetail | null {
	const hit = (blocksDetail as unknown as BlockDetail[]).find((b) => b.id === id);
	return hit ? finish(hit, perms) : null;
}

// --- Mutasi ------------------------------------------------------------------------------------
export function sampleTransfers(perms: readonly string[], q: Q): ListPayload<Transfer, TransfersSummary> {
	const all = transfersList.data as unknown as Transfer[];
	const types = q.type ? q.type.split(',') : null;
	const p = paginateSample(all, {
		q: q.q,
		haystack: (t) => `${t.number} ${t.source_pen.name} ${t.dest_pen.name} ${t.source_block?.code ?? ''} ${t.dest_block?.code ?? ''}`,
		filter: (t) =>
			(!types || types.includes(t.type)) &&
			(!q.status || t.status === q.status) &&
			(!q.pen_id || t.source_pen.id === q.pen_id || t.dest_pen.id === q.pen_id) &&
			(!q.block_id || t.source_block?.id === q.block_id || t.dest_block?.id === q.block_id),
		cursor: q.cursor
	});
	return finish({ data: p.items, page: p.page, summary: transfersList.summary as TransfersSummary }, perms);
}

export function sampleTransfer(perms: readonly string[], id: string): Transfer | null {
	const detail = (transfersDetail as unknown as Transfer[]).find((t) => t.id === id);
	if (detail) return finish(detail, perms);
	// Tanpa berkas detail: tampilkan butir daftar apa adanya (tanpa `items`); halaman menangani ketiadaannya.
	const row = (transfersList.data as unknown as Transfer[]).find((t) => t.id === id);
	return row ? finish(row, perms) : null;
}

// --- Serah terima ------------------------------------------------------------------------------
export function sampleHandovers(perms: readonly string[], q: Q): ListPayload<Handover, HandoversSummary> {
	const all = handoversList.data as unknown as Handover[];
	const p = paginateSample(all, {
		q: q.q,
		haystack: (h) => `${h.number} ${h.pen.name} ${h.block?.code ?? ''}`,
		filter: (h) =>
			(!q.pen_id || h.pen.id === q.pen_id) &&
			(!q.shift_id || h.from_shift.id === q.shift_id) &&
			(q.has_difference !== 'true' || h.difference !== 0),
		cursor: q.cursor
	});
	return finish({ data: p.items, page: p.page, summary: handoversList.summary as HandoversSummary }, perms);
}

export function sampleHandover(perms: readonly string[], id: string): Handover | null {
	const detail = (handoversDetail as unknown as Handover[]).find((h) => h.id === id);
	if (detail) return finish(detail, perms);
	const row = (handoversList.data as unknown as Handover[]).find((h) => h.id === id);
	return row ? finish(row, perms) : null;
}

// --- Stok --------------------------------------------------------------------------------------
export function sampleStockItems(perms: readonly string[], q: Q): ListPayload<StockItem, StockSummary> {
	const file = q.period && q.period !== 'today' ? stockListMonth : stockListToday;
	const all = file.data as unknown as StockItem[];
	const p = paginateSample(all, {
		q: q.q,
		haystack: (i) => i.name,
		filter: (i) =>
			(!q.category_id || i.category.id === q.category_id) &&
			(q.below_minimum !== 'true' || i.stock_status === 'low' || i.stock_status === 'out') &&
			(!q.status || i.status === q.status),
		size: 100
	});
	return finish({ data: p.items, page: p.page, summary: file.summary as unknown as StockSummary }, perms);
}

export function sampleStockItem(perms: readonly string[], id: string): StockItem | null {
	const detail = (stockDetail as unknown as StockItem[]).find((i) => i.id === id);
	if (detail) return finish(detail, perms);
	const row = (stockListToday.data as unknown as StockItem[]).find((i) => i.id === id);
	return row ? finish(row, perms) : null;
}

const itemKey = (id: string): 'kons' | 'vitamin' | null => {
	if (id.endsWith('0101')) return 'kons';
	if (id.endsWith('0107')) return 'vitamin';
	return null;
};

export function sampleStockDaily(perms: readonly string[], id: string): ListPayload<StockDailyRow, StockDailySummary> {
	const k = itemKey(id);
	const unit = (sampleStockItem(perms, id)?.unit ?? 'kg') as string;
	if (!k) return { data: [], page: { total: 0, has_more: false, next_cursor: null }, summary: { unit, in_qty: '0', out_qty: '0' } };
	return finish(stockDaily[k] as unknown as ListPayload<StockDailyRow, StockDailySummary>, perms);
}

export function sampleStockMovements(perms: readonly string[], id: string, q: Q): ListPayload<StockMovement, never> {
	const k = itemKey(id);
	const all = k ? (stockMovements[k].data as unknown as StockMovement[]) : [];
	const types = q.type ? q.type.split(',') : null;
	const p = paginateSample(all, { filter: (m) => !types || types.includes(m.type), cursor: q.cursor, size: 20 });
	return finish({ data: p.items, page: p.page }, perms);
}

// --- Pemberian pakan ---------------------------------------------------------------------------
export function sampleFeedings(perms: readonly string[], q: Q): ListPayload<Feeding, FeedingsSummary> {
	const file = !q.period || q.period === 'today' ? feedingsToday : feedingsMonth;
	const all = file.data as unknown as Feeding[];
	const slots = q.time_slot ? q.time_slot.split(',') : null;
	const filtered = Boolean(q.pen_id || q.time_slot || q.item_id);
	const rows = all.filter(
		(f) =>
			(!q.pen_id || f.pen.id === q.pen_id) && (!slots || slots.includes(f.time_slot)) && (!q.item_id || f.items.some((i) => i.item.id === q.item_id))
	);
	const p = paginateSample(rows, { cursor: q.cursor, size: 20 });
	let summary = file.summary as unknown as FeedingsSummary;
	if (filtered) {
		// Server menghitung ulang ringkasan menurut saringan; contoh ini meniru jumlahnya (nilai rupiah tak bisa dihitung ulang → dihilangkan).
		const by = new Map<string, { item_id: string; name: string; qty: number }>();
		let total = 0;
		for (const f of rows)
			for (const i of f.items) {
				const n = Number(i.qty);
				total += n;
				const cur = by.get(i.item.id) ?? { item_id: i.item.id, name: i.item.name, qty: 0 };
				cur.qty += n;
				by.set(i.item.id, cur);
			}
		summary = {
			total_qty: String(total),
			unit: summary.unit,
			by_item: [...by.values()].sort((a, b) => b.qty - a.qty).map((r) => ({ ...r, qty: String(r.qty) }))
		};
	}
	return finish({ data: p.items, page: p.page, summary }, perms);
}

export function sampleFeeding(perms: readonly string[], id: string): Feeding | null {
	const detail = (feedingsDetail as unknown as Feeding[]).find((f) => f.id === id);
	if (detail) return finish(detail, perms);
	const row = (feedingsMonth.data as unknown as Feeding[]).find((f) => f.id === id);
	return row ? finish(row, perms) : null;
}

// --- Lookup & banner mutasi lama (turunan dari contoh di atas) ----------------------------------

export function samplePenLookups(): Lookup[] {
	return (pensList.data as unknown as Pen[]).map((p) => ({ id: p.id, label: p.name, sublabel: `${p.code} · ${p.block_count} blok` }));
}

export function sampleShiftLookups(): Lookup[] {
	const seen = new Map<string, Lookup>();
	for (const h of handoversList.data as unknown as Handover[]) {
		if (!seen.has(h.from_shift.id)) seen.set(h.from_shift.id, { id: h.from_shift.id, label: h.from_shift.name, sublabel: `${h.from_shift.start_time}–${h.from_shift.end_time}` });
	}
	return [...seen.values()];
}

export function sampleCategoryLookups(): Lookup[] {
	const seen = new Map<string, Lookup>();
	for (const i of stockListToday.data as unknown as StockItem[]) if (!seen.has(i.category.id)) seen.set(i.category.id, { id: i.category.id, label: i.category.name, sublabel: null });
	return [...seen.values()];
}

export function sampleFeedItemLookups(): Lookup[] {
	return (stockListToday.data as unknown as StockItem[])
		.filter((i) => i.category.kind === 'feed' && i.status === 'active')
		.map((i) => ({ id: i.id, label: `${i.name} (${i.unit})`, sublabel: i.code }));
}

/** Mutasi lama berstatus Dikirim (banner di daftar Mutasi). */
export function sampleSentTransfers(): Transfer[] {
	return (transfersDetail as unknown as Transfer[]).filter((t) => t.status === 'sent');
}
