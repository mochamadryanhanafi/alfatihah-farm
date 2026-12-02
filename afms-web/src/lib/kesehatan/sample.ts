// DATA CONTOH (dipangkas dari dummy-data/02-ternak/) — dipakai HANYA saat API membalas 501.
// "Hari ini" pada data contoh = 13 Nov 2026 (README dummy-data).
import { paginateSample } from '#lib/server/sample';
import type { PageInfo } from '#lib/server/list';
import weighingsRaw from './sample/weighings.json';
import overdueRaw from './sample/overdue.json';
import healthRaw from './sample/health.json';
import healthDetailsRaw from './sample/health-details.json';
import quarantinesRaw from './sample/quarantines.json';
import quarantineDetailsRaw from './sample/quarantine-details.json';
import type { HealthRecord, HealthSummary, OverdueLivestock, Quarantine, QuarantineSummary, Weighing, WeighingSummary } from './types';

export const SAMPLE_DATE = '2026-11-13';
const PAGE = 10;

const weighings = weighingsRaw.data as unknown as Weighing[];
const overdue = overdueRaw.data as unknown as OverdueLivestock[];
const health = healthRaw.data as unknown as HealthRecord[];
const healthDetails = healthDetailsRaw as unknown as Record<string, HealthRecord>;
const quarantines = quarantinesRaw.data as unknown as Quarantine[];
const quarantineDetails = quarantineDetailsRaw as unknown as Record<string, Quarantine>;

export function sampleWeighings(opts: { date: string; q?: string | null; includeSuperseded?: boolean; cursor?: string | null }): {
	items: Weighing[];
	page: PageInfo;
	summary: WeighingSummary;
} {
	const base = weighingsRaw.summary as WeighingSummary;
	const sameDay = opts.date === SAMPLE_DATE;
	const { items, page } = paginateSample(sameDay ? weighings : [], {
		q: opts.q,
		haystack: (w) => w.livestock.eartag,
		filter: (w) => opts.includeSuperseded || w.correction_state !== 'superseded',
		cursor: opts.cursor,
		size: PAGE
	});
	const summary: WeighingSummary = sameDay ? base : { ...base, weighed_count: 0, avg_weight_g: 0 };
	return { items, page, summary };
}

export function sampleOverdue(): { items: OverdueLivestock[]; total: number } {
	return { items: overdue, total: overdue.length };
}

export function sampleHealth(opts: { q?: string | null; statusAfter?: string | null; cursor?: string | null }): {
	items: HealthRecord[];
	page: PageInfo;
	summary: HealthSummary;
} {
	const { items, page } = paginateSample(health, {
		q: opts.q,
		haystack: (h) => [h.livestock.eartag, h.complaint, h.action, h.treatment_type.name].filter(Boolean).join(' '),
		filter: (h) => !opts.statusAfter || h.status_after === opts.statusAfter,
		cursor: opts.cursor,
		size: PAGE
	});
	return { items, page, summary: healthRaw.summary as HealthSummary };
}

/** Detail contoh: fixture bila ada; selain itu dirangkai dari butir daftar (field khusus detail diberi nilai netral). */
export function sampleHealthDetail(id: string): HealthRecord | null {
	if (healthDetails[id]) return healthDetails[id];
	const row = health.find((h) => h.id === id);
	if (!row) return null;
	const canRecover = !row.is_recovered && row.livestock.status === 'active' && (Boolean(row.complaint) || row.status_after === 'quarantine');
	return {
		...row,
		quarantine: null,
		recovered_at: null,
		recovered_by: null,
		recorded_by: row.officer,
		allowed_actions: canRecover ? ['mark_recovered'] : []
	};
}

export type QuarantineTab = 'active' | 'history' | 'all';

export function sampleQuarantines(opts: { tab: QuarantineTab; q?: string | null; cursor?: string | null }): {
	items: Quarantine[];
	page: PageInfo;
	summary: QuarantineSummary;
} {
	const { items, page } = paginateSample(quarantines, {
		q: opts.q,
		haystack: (x) => [x.livestock.eartag, x.complaint].filter(Boolean).join(' '),
		filter: (x) => (opts.tab === 'all' ? true : opts.tab === 'active' ? x.status === 'active' : x.status !== 'active'),
		cursor: opts.cursor,
		size: PAGE
	});
	return { items, page, summary: quarantinesRaw.summary as QuarantineSummary };
}

export function sampleQuarantineDetail(id: string): Quarantine | null {
	if (quarantineDetails[id]) return quarantineDetails[id];
	const row = quarantines.find((x) => x.id === id);
	if (!row) return null;
	return {
		...row,
		is_health_cleared: row.status === 'active' ? null : row.status === 'cleared',
		destination: null,
		end_transfer: null,
		end_notes: null,
		health_records: row.last_health_record ? [row.last_health_record] : [],
		allowed_actions: row.status === 'active' ? ['end'] : []
	};
}
