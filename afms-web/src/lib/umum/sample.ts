// DATA CONTOH modul umum. Dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan); UI wajib
// menandainya "Data contoh". Isi disalin/dipangkas dari dummy-data/01-inti-umum dan 06-keuangan-tim-laporan
// (badan respons API persis) serta contoh di kontrak 07 §6.8 untuk scan/trace. Meniru perilaku server:
// penyaringan menurut izin dan pemangkasan uang.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import type { PageInfo } from '#lib/server/list';
import { NOTIFICATION_PERMISSION, SEARCH_GROUP_ORDER, SEARCH_GROUP_PERMISSION } from './labels';
import { pruneMoney } from './report';
import catalogJson from './sample/reports-catalog.json';
import reportsJson from './sample/reports-data.json';
import notificationsJson from './sample/notifications.json';
import searchPool from './sample/search-pool.json';
import scanJson from './sample/scan.json';
import type { AppNotification, ReportCatalogItem, ReportResult, ScanMatch, SearchGroup, SearchItem, SearchResult, TraceResult } from './types';

// ---------- Laporan ----------
const CATALOG = catalogJson as unknown as { all: ReportCatalogItem[]; finance_ids: string[]; manager_ids: string[] };

/** Katalog menurut izin: ada `finance.view` + `audit.view` → penuh; hanya `finance.view` → daftar Finance; selain itu → Farm Manager. */
export function sampleCatalog(permissions: readonly string[]): ReportCatalogItem[] {
	if (!can(permissions, 'report.view')) return [];
	if (can(permissions, 'finance.view') && can(permissions, 'audit.view')) return CATALOG.all;
	const ids = new Set(can(permissions, 'finance.view') ? CATALOG.finance_ids : CATALOG.manager_ids);
	return CATALOG.all.filter((r) => ids.has(r.id));
}

type Variants = Record<string, ReportResult>;
const REPORTS = reportsJson as unknown as Record<string, Variants>;

/** Laporan contoh yang tersedia (hanya beberapa slug). `status` memilih varian saringan bila ada. */
export function sampleReport(id: string, permissions: readonly string[], filters: Record<string, string> = {}): ReportResult | null {
	if (!sampleCatalog(permissions).some((r) => r.id === id)) return null;
	const v = REPORTS[id];
	if (!v) return null;
	const money = can(permissions, 'finance.view');
	const pick = (!money && v.manager) || (filters.status && v[filters.status]) || v.base;
	const r = structuredClone(pick);
	return money ? r : pruneMoney(r);
}

export function sampleReportSlugs(): string[] {
	return Object.keys(REPORTS);
}

// ---------- Notifikasi ----------
const NOTIFICATIONS = (notificationsJson as unknown as { data: AppNotification[] }).data;

/** Buang bagian 💰 pesan (01 §3.10) untuk pengguna tanpa `finance.view`. */
export function stripMoney(message: string): string {
	return message
		.replace(/\s*·\s*sisa Rp [\d.]+/g, '')
		.replace(/\s*Estimasi kerugian Rp [\d.]+\.?/g, '')
		.trim();
}

export function sampleNotifications(
	permissions: readonly string[],
	opts: { filter?: 'all' | 'unread'; cursor?: string | null } = {}
): { items: AppNotification[]; page: PageInfo; unread: number } {
	const money = can(permissions, 'finance.view');
	const visible = NOTIFICATIONS.filter((n) => can(permissions, NOTIFICATION_PERMISSION[n.type] ?? 'never.view')).map((n) => ({
		...n,
		message: money ? n.message : stripMoney(n.message)
	}));
	const unread = visible.filter((n) => !n.is_read).length;
	const { items, page } = paginateSample(visible, { filter: opts.filter === 'unread' ? (n) => !n.is_read : undefined, cursor: opts.cursor, size: 10 });
	return { items, page, unread };
}

// ---------- Pencarian ----------
const POOL = searchPool as unknown as SearchItem[];
const SEARCH_FIELDS: Record<string, string[]> = {
	livestock: ['eartag', 'code'],
	customer: ['name'],
	invoice: ['number', 'customer_name'],
	partner: ['name'],
	meat_product: ['product_name', 'stock_number'],
	carcass: ['number']
};

/** Grup pencarian yang boleh dicari menurut izin (01 §3.9), urut tampil. */
export function searchScopes(permissions: readonly string[]): string[] {
	return SEARCH_GROUP_ORDER.filter((t) => can(permissions, SEARCH_GROUP_PERMISSION[t]));
}

export function sampleSearch(permissions: readonly string[], q: string, limit = 5): SearchResult {
	const scopes = searchScopes(permissions);
	const needle = q.trim().toLowerCase();
	const money = can(permissions, 'finance.view');
	const groups: SearchGroup[] = [];
	for (const type of scopes) {
		const hits = POOL.filter((i) => i.type === type && (SEARCH_FIELDS[type] ?? []).some((f) => String(i[f] ?? '').toLowerCase().includes(needle)));
		if (!hits.length) continue;
		const items = hits.slice(0, limit).map((i) => {
			const c = { ...i };
			if (!money) delete c.total_amount;
			return c;
		});
		groups.push({ type, total: hits.length, items });
	}
	return { query: q.trim(), total: groups.reduce((s, g) => s + g.total, 0), scopes, groups };
}

// ---------- Scan & Trace (contoh dari kontrak 07 §6.8) ----------
const SCAN = scanJson as unknown as { match: ScanMatch; trace: TraceResult };

export const SAMPLE_SCAN_CODE = SCAN.match.code;

export function sampleScan(code: string, permissions: readonly string[]): ScanMatch[] {
	if (code.trim().toUpperCase() !== SCAN.match.code) return [];
	const m = structuredClone(SCAN.match);
	if (!can(permissions, 'trace.view')) m.allowed_actions = m.allowed_actions.filter((a) => a !== 'trace');
	if (!can(permissions, 'livestock.view')) m.allowed_actions = m.allowed_actions.filter((a) => a !== 'view_detail');
	return m.allowed_actions.length ? [m] : [];
}

/** Trace contoh; bagian tanpa izin → `restricted` dan array dihilangkan (07 §6.8). */
export function sampleTrace(type: string, id: string, permissions: readonly string[]): TraceResult | null {
	if (type !== SCAN.trace.root.type || id !== SCAN.trace.root.id || !can(permissions, 'trace.view')) return null;
	const t = structuredClone(SCAN.trace) as TraceResult;
	const gate: [keyof TraceResult, string, string][] = [
		['livestock', 'livestock.view', 'livestock'],
		['locations', 'farm.view', 'location'],
		['slaughter', 'slaughter.view', 'slaughter'],
		['carcasses', 'carcass.view', 'carcass'],
		['lots', 'inventory.view', 'lot'],
		['shipments', 'shipment.view', 'shipment']
	];
	for (const [field, perm, node] of gate) {
		if (can(permissions, perm)) continue;
		delete t[field];
		for (const n of t.chain) if (n.key === node) n.restricted = true;
	}
	if (!can(permissions, 'customer.view')) for (const n of t.chain) if (n.key === 'customer') n.restricted = true;
	return t;
}
