import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { activeFilterCount, firstHref, nextHref, pickQuery } from '#lib/server/list';
import { apiFailure, readForm, validationFailure, versionOf } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import type { Adjustment, AdjustmentSummary } from '#lib/keuangan/types';

type Page = { next_cursor?: string | null; has_more?: boolean; total?: number };

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'period.view');

	const q = pickQuery(url, ['q', 'cursor', 'status', 'kind', 'period']);
	if (q.status && !['pending', 'approved', 'rejected'].includes(q.status)) delete q.status;
	if (q.kind && !['expense_correction', 'revenue_correction'].includes(q.kind)) delete q.kind;
	if (q.period && !/^\d{4}-\d{2}$/.test(q.period)) delete q.period;

	// Seluruh Adjustment adalah uang: tanpa finance.view API membalas 403 → ditampilkan sebagai galat halaman.
	const r = await api<Adjustment[]>(event, '/v1/adjustments', { query: q });
	const page = (r.ok ? (r.page ?? {}) : {}) as Page;
	return {
		rows: r.ok ? r.data : [],
		page,
		summary: r.ok ? ((r.summary ?? null) as AdjustmentSummary | null) : null,
		loadError: r.ok ? null : r.error.message,
		forbidden: !r.ok && r.error.status === 403,
		filtered: Boolean(q.q || q.status || q.kind || q.period),
		activeCount: activeFilterCount(q),
		q,
		canAdjust: can(permissions, 'period.adjust'),
		flash: url.searchParams.get('adjusted') ? 'adjusted' : null,
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	};
};

// TODO(design): kalimat sukses di bawah belum ada di dokumen desain.
export const actions: Actions = {
	approve: async (event) => {
		const f = await readForm(event);
		const note = f.str('note').trim();
		if (note.length > 300) return validationFailure({ note: 'Catatan maksimal 300 karakter.' });
		const r = await api<Adjustment>(event, `/v1/adjustments/${encodeURIComponent(f.str('adjustment_id'))}/approve`, {
			method: 'POST',
			body: { ...(note ? { note } : {}), version: versionOf(f) },
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error);
		return { notice: `Adjustment ${r.data.number} disetujui${r.data.result ? `; entri koreksi ${r.data.result.number} dibuat` : ''}.` };
	},
	reject: async (event) => {
		const f = await readForm(event);
		// Catatan tolak wajib 5–500 karakter: pesan galat dari API (kontrak tidak menuliskan kalimatnya).
		const r = await api<Adjustment>(event, `/v1/adjustments/${encodeURIComponent(f.str('adjustment_id'))}/reject`, {
			method: 'POST',
			body: { note: f.str('note').trim(), version: versionOf(f) },
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error);
		return { notice: `Adjustment ${r.data.number} ditolak.` };
	}
};
