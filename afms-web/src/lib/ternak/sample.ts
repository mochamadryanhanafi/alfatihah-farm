// DATA CONTOH (fiktif) bentuk respons modul Ternak. Dipakai HANYA saat API membalas 501 (endpoint belum
// diimplementasikan). Disalin/dipangkas dari dummy-data/02-ternak/ (lihat sample/*.json). Meniru server:
// field 💰 dihilangkan bila izin pembukanya tak ada; detail yang tak punya berkas contoh diturunkan dari baris daftar
// (tanpa mengarang field). Angka ringkasan pada saringan dihitung dari baris contoh — di API sungguhan dihitung server.
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import { inRange } from './period';
import livestockList from './sample/livestock.list.json';
import livestockDetails from './sample/livestock.details.json';
import livestockTabs from './sample/livestock.tabs.json';
import intakesList from './sample/intakes.list.json';
import exitsList from './sample/exits.list.json';
import exitsDetails from './sample/exits.details.json';
import mortalitiesList from './sample/mortalities.list.json';
import mortalitiesDetails from './sample/mortalities.details.json';
import type {
	Exit,
	ExitSummary,
	HealthRecord,
	Intake,
	IntakeSummary,
	Livestock,
	LivestockDetail,
	LivestockDocument,
	LivestockSummary,
	Mortality,
	MortalitySummary,
	Movement,
	PageInfo,
	TabData,
	Weighing,
	WeighingsSummary
} from './types';

const SIZE = 20;

/** 💰 Akumulasi biaya & harga beli: finance.view (kontrak 02 §4.3). */
export const canSeeCost = (perms: readonly string[]): boolean => can(perms, 'finance.view');
/** 💰 Kerugian kematian: finance.view ATAU mortality.approve (kontrak 02 §4.9, Q-02). */
export const canSeeLoss = (perms: readonly string[]): boolean => can(perms, 'finance.view') || can(perms, 'mortality.approve');

type Rec = Record<string, unknown>;
function omit<T>(o: T, keys: string[]): T {
	const c = { ...(o as Rec) };
	for (const k of keys) delete c[k];
	return c as T;
}

// ── Master Data ──────────────────────────────────────────────────────────────

const LIVESTOCK = livestockList.data as Livestock[];
const LIVESTOCK_SUMMARY = livestockList.summary as LivestockSummary;

export interface LivestockSampleQuery {
	status?: string; // satu nilai; kosong = semua
	q?: string | null;
	pen_id?: string;
	sex?: string;
	breed?: string;
	condition?: string; // koma
	is_quarantined?: string;
	cursor?: string | null;
}

export function sampleLivestockList(query: LivestockSampleQuery): { items: Livestock[]; page: PageInfo; summary: LivestockSummary } {
	const conds = query.condition ? query.condition.split(',') : null;
	const { items, page } = paginateSample(LIVESTOCK, {
		q: query.q,
		haystack: (r) => r.eartag,
		cursor: query.cursor,
		size: SIZE,
		filter: (r) =>
			(!query.status || r.status === query.status) &&
			(!query.pen_id || r.location?.pen_id === query.pen_id) &&
			(!query.sex || r.sex === query.sex) &&
			(!query.breed || r.breed_name === query.breed) &&
			(!conds || conds.includes(r.condition)) &&
			(query.is_quarantined === undefined || query.is_quarantined === '' || String(r.is_quarantined) === query.is_quarantined)
	});
	return { items, page, summary: LIVESTOCK_SUMMARY };
}

/** Pilihan saringan turunan dari baris contoh (di API sungguhan dari /v1/lookups/*). */
export function sampleLivestockFacets(): { pens: { id: string; label: string }[]; breeds: string[] } {
	const pens = new Map<string, string>();
	const breeds = new Set<string>();
	for (const r of LIVESTOCK) {
		if (r.location) pens.set(r.location.pen_id, r.location.pen_name);
		if (r.breed_name) breeds.add(r.breed_name);
	}
	return {
		pens: [...pens].map(([id, label]) => ({ id, label })).sort((a, b) => a.label.localeCompare(b.label, 'id')),
		breeds: [...breeds].sort((a, b) => a.localeCompare(b, 'id'))
	};
}

export function sampleLivestockDetail(id: string, perms: readonly string[]): LivestockDetail | null {
	const details = livestockDetails.data as Record<string, LivestockDetail>;
	let d: LivestockDetail | undefined = details[id];
	if (!d) {
		const row = LIVESTOCK.find((r) => r.id === id);
		if (!row) return null;
		// Tidak ada berkas contoh detail: hanya field yang memang ada di baris daftar (tanpa aksi).
		d = { ...row, allowed_actions: [] };
	}
	return canSeeCost(perms) ? d : omit(d, ['purchase_price_amount', 'accumulated_cost_amount']);
}

interface SampleTabs {
	weighings?: { data: Weighing[]; summary: WeighingsSummary; page: PageInfo };
	health?: { data: HealthRecord[]; summary: { quarantine_episode_count: number }; page: PageInfo };
	movements?: { data: Movement[]; page: PageInfo };
	documents?: { data: LivestockDocument[]; page: PageInfo };
}

export function sampleLivestockTab(id: string, tab: Exclude<TabData['tab'], 'ringkasan'>): TabData {
	const t = (livestockTabs as unknown as Record<string, SampleTabs>)[id] ?? {};
	const none: PageInfo = { total: 0, has_more: false, next_cursor: null };
	switch (tab) {
		case 'bobot':
			return { tab, rows: t.weighings?.data ?? [], summary: t.weighings?.summary ?? null, page: t.weighings?.page ?? none };
		case 'kesehatan':
			return { tab, rows: t.health?.data ?? [], episodes: t.health?.summary.quarantine_episode_count ?? null, page: t.health?.page ?? none };
		case 'mutasi':
			return { tab, rows: t.movements?.data ?? [], page: t.movements?.page ?? none };
		case 'dokumen':
			return { tab, rows: t.documents?.data ?? [], page: t.documents?.page ?? none };
	}
}

// ── Ternak Masuk ─────────────────────────────────────────────────────────────

const INTAKES = intakesList.data as Intake[];

export interface IntakeSampleQuery {
	range: { from: string; to: string } | null;
	q?: string | null;
	pen_id?: string;
	origin?: string;
	cursor?: string | null;
}

export function sampleIntakes(query: IntakeSampleQuery): { items: Intake[]; page: PageInfo; summary: IntakeSummary } {
	const inPeriod = (r: Intake) =>
		inRange(r.entry_date, query.range) && (!query.pen_id || r.placement.pen_id === query.pen_id) && (!query.origin || r.origin === query.origin);
	const scope = INTAKES.filter(inPeriod); // ringkasan mengikuti periode + saringan, tidak mengikuti q
	const { items, page } = paginateSample(scope, { q: query.q, haystack: (r) => r.livestock.eartag, cursor: query.cursor, size: SIZE });
	const bySupplier = new Map<string, number>();
	const byDate = new Map<string, number>();
	let total = 0;
	for (const r of scope) {
		total += r.initial_weight_g;
		byDate.set(r.entry_date, (byDate.get(r.entry_date) ?? 0) + 1);
		if (r.source_name && r.origin === 'purchase') bySupplier.set(r.source_name, (bySupplier.get(r.source_name) ?? 0) + 1);
	}
	const top = [...bySupplier].sort((a, b) => b[1] - a[1])[0];
	const fromFile = (intakesList.summary as IntakeSummary).top_supplier;
	return {
		items,
		page,
		summary: {
			intake_count: scope.length,
			total_initial_weight_g: total,
			avg_initial_weight_g: scope.length ? Math.round(total / scope.length) : 0,
			top_supplier: top ? { id: fromFile && fromFile.name === top[0] ? fromFile.id : `sample-${top[0]}`, name: top[0], count: top[1] } : null,
			by_date: [...byDate].sort((a, b) => (a[0] < b[0] ? 1 : -1)).map(([date, count]) => ({ date, count }))
		}
	};
}

export function sampleIntakeFacets(): { pens: { id: string; label: string }[] } {
	const pens = new Map<string, string>();
	for (const r of INTAKES) pens.set(r.placement.pen_id, r.placement.pen_name);
	return { pens: [...pens].map(([id, label]) => ({ id, label })) };
}

// ── Ternak Keluar ────────────────────────────────────────────────────────────

const EXITS = exitsList.data as Exit[];

export interface ExitSampleQuery {
	range: { from: string; to: string } | null;
	q?: string | null;
	category?: string;
	pen_id?: string;
	cursor?: string | null;
}

export function sampleExits(query: ExitSampleQuery): { items: Exit[]; page: PageInfo; summary: ExitSummary } {
	const scope = EXITS.filter((r) => inRange(r.date, query.range)); // ringkasan: periode saja
	const cats = query.category ? query.category.split(',') : null;
	const { items, page } = paginateSample(scope, {
		q: query.q,
		haystack: (r) => `${r.livestock.eartag} ${r.number}`,
		cursor: query.cursor,
		size: SIZE,
		filter: (r) => (!cats || cats.includes(r.category)) && (!query.pen_id || r.origin_location?.pen_id === query.pen_id)
	});
	const count = (c: string) => scope.filter((r) => r.category === c).length;
	return { items, page, summary: { sold_count: count('sold'), dead_count: count('dead'), slaughtered_count: count('slaughtered'), total_count: scope.length } };
}

export function sampleExitFacets(): { pens: { id: string; label: string }[] } {
	const pens = new Map<string, string>();
	for (const r of EXITS) if (r.origin_location) pens.set(r.origin_location.pen_id, r.origin_location.pen_name);
	return { pens: [...pens].map(([id, label]) => ({ id, label })) };
}

export function sampleExitDetail(id: string): Exit | null {
	const details = exitsDetails.data as Record<string, Exit>;
	const d = details[id];
	if (d) return d;
	const row = EXITS.find((r) => r.id === id);
	return row ? { ...row, allowed_actions: [] } : null;
}

// ── Kematian ─────────────────────────────────────────────────────────────────

const MORTALITIES = mortalitiesList.data as Mortality[];
const MONEY_MORTALITY = ['loss_amount', 'price_per_kg_amount'];

export interface MortalitySampleQuery {
	range: { from: string; to: string } | null;
	status?: string;
	q?: string | null;
	pen_id?: string;
	cursor?: string | null;
}

export function sampleMortalities(query: MortalitySampleQuery, perms: readonly string[]): { items: Mortality[]; page: PageInfo; summary: MortalitySummary } {
	const scope = MORTALITIES.filter((r) => inRange(r.date, query.range)); // ringkasan: periode saja
	const statuses = query.status ? query.status.split(',') : null;
	const { items, page } = paginateSample(scope, {
		q: query.q,
		haystack: (r) => `${r.livestock.eartag} ${r.number} ${r.cause}`,
		cursor: query.cursor,
		size: SIZE,
		filter: (r) => (!statuses || statuses.includes(r.status)) && (!query.pen_id || r.livestock.location?.pen_id === query.pen_id)
	});
	const money = canSeeLoss(perms);
	const summary: MortalitySummary = {
		dead_count: scope.length,
		pending_approval_count: scope.filter((r) => r.status === 'reported').length
	};
	if (money) summary.loss_amount = scope.reduce((s, r) => s + (r.loss_amount ?? 0), 0);
	return { items: money ? items : items.map((r) => omit(r, MONEY_MORTALITY)), page, summary };
}

export function sampleMortalityFacets(): { pens: { id: string; label: string }[] } {
	const pens = new Map<string, string>();
	for (const r of MORTALITIES) if (r.livestock.location) pens.set(r.livestock.location.pen_id, r.livestock.location.pen_name);
	return { pens: [...pens].map(([id, label]) => ({ id, label })) };
}

export function sampleMortalityDetail(id: string, perms: readonly string[]): Mortality | null {
	const details = mortalitiesDetails.data as Record<string, Mortality>;
	let d: Mortality | undefined = details[id];
	if (!d) {
		const row = MORTALITIES.find((r) => r.id === id);
		if (!row) return null;
		d = { ...row, allowed_actions: [] };
	}
	const allowed = can(perms, 'mortality.approve') ? d.allowed_actions : (d.allowed_actions ?? []).filter((a) => a !== 'approve');
	d = { ...d, allowed_actions: allowed };
	return canSeeLoss(perms) ? d : omit(d, MONEY_MORTALITY);
}

