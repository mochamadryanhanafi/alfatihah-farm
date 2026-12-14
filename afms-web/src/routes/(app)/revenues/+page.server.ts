import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { exportAction } from '#lib/dokumen/export.server';
import { api } from '#lib/server/api';
import { activeFilterCount, firstHref, isNotImplemented, nextHref, pickQuery } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { checkReason } from '#lib/keuangan/act';
import { apiFailure, readForm, validationFailure } from '#lib/keuangan/actions.server';
import { closedPeriods } from '#lib/keuangan/closed.server';
import { requireAny } from '#lib/keuangan/guard';
import { jakartaToday, resolvePeriod } from '#lib/keuangan/period';
import { sampleRevenues } from '#lib/keuangan/sample';
import type { Revenue, RevenueSummary } from '#lib/keuangan/types';

type Page = { next_cursor?: string | null; has_more?: boolean; total?: number };

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'finance.view');

	const p = resolvePeriod(url);
	const q = pickQuery(url, ['q', 'cursor', 'status']);
	if (q.status && q.status !== 'posted' && q.status !== 'void') delete q.status;

	const r = await api<Revenue[]>(event, '/v1/revenues', { query: { ...q, ...p.query } });

	let rows: Revenue[] = [];
	let page: Page = {};
	let summary: RevenueSummary | null = null;
	let sample = false;
	let loadError: string | null = null;

	const dummy = !url.searchParams.has('period') && (await showDummy(event, r, q, '/v1/revenues'));
	if (r.ok && !dummy) {
		rows = r.data;
		page = (r.page ?? {}) as Page;
		summary = (r.summary ?? null) as RevenueSummary | null;
	} else if (r.ok || isNotImplemented(r)) {
		const s = sampleRevenues({ q: q.q, status: q.status, period: p.period, from: p.from, to: p.to, today: jakartaToday(), cursor: q.cursor });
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
		filtered: Boolean(q.q || q.status || p.period !== 'this_month'),
		activeCount: activeFilterCount(q) + (p.period !== 'this_month' ? 1 : 0),
		period: p,
		q,
		canInvoice: can(permissions, 'invoice.view'),
		canVoid: can(permissions, 'finance.void'),
		canAdjust: can(permissions, 'period.adjust'),
		canExport: can(permissions, 'export.run'),
		closed: await closedPeriods(event, permissions),
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	};
};

// Void pendapatan manual (data lama) — kontrak 07 §6.15. `Revenue` tidak punya `version`.
// TODO(design): kalimat sukses belum ada di dokumen desain.
export const actions: Actions = {
	// Excel · CSV: POST /v1/exports resource=revenues; saringan = query GET /v1/revenues (07 §6.9).
	export: exportAction('revenues', ['q', 'status'], ['xlsx', 'csv'], (f) => {
		if (f.status && f.status !== 'posted' && f.status !== 'void') delete f.status;
	}),
	void: async (event) => {
		const f = await readForm(event);
		const m = checkReason(f.str('reason'));
		if (m) return validationFailure({ reason: m });
		const r = await api<Revenue>(event, `/v1/revenues/${encodeURIComponent(f.str('revenue_id'))}/void`, {
			method: 'POST',
			body: { reason: f.str('reason').trim() },
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error);
		return { notice: `Pendapatan ${r.data.number} berhasil di-void.` };
	}
};
