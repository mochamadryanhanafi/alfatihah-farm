import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { activeFilterCount, firstHref, isNotImplemented, nextHref, pickQuery } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { requireAny } from '#lib/keuangan/guard';
import { samplePartners } from '#lib/keuangan/sample';
import type { Partner, PartnerSummary } from '#lib/keuangan/types';

type Page = { next_cursor?: string | null; has_more?: boolean; total?: number };

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'partner.view');

	const q = pickQuery(url, ['q', 'cursor', 'status']);
	if (q.status && q.status !== 'active' && q.status !== 'settled') delete q.status;

	const r = await api<Partner[]>(event, '/v1/partners', { query: q });

	let rows: Partner[] = [];
	let page: Page = {};
	let summary: PartnerSummary | null = null;
	let sample = false;
	let loadError: string | null = null;

	const dummy = await showDummy(event, r, q, '/v1/partners');
	if (r.ok && !dummy) {
		rows = r.data;
		page = (r.page ?? {}) as Page;
		summary = (r.summary ?? null) as PartnerSummary | null;
	} else if (r.ok || isNotImplemented(r)) {
		const s = samplePartners(permissions, { q: q.q, status: q.status, cursor: q.cursor });
		rows = s.items;
		page = s.page;
		summary = s.summary;
		sample = true;
	} else loadError = r.error.message;

	return {
		rows,
		page,
		summary,
		sample,
		loadError,
		filtered: Boolean(q.q || q.status),
		activeCount: activeFilterCount(q),
		q,
		canManage: can(permissions, 'partner.manage'),
		// Kolom Kewajiban hanya bila server mengirim nilainya (finance.view).
		showLiability: summary?.liability_amount !== undefined || rows.some((p) => p.liability_amount !== undefined),
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	};
};
