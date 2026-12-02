import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { activeFilterCount, firstHref, isNotImplemented, nextHref, pickQuery } from '#lib/server/list';
import { periodKey, checkReason } from '#lib/keuangan/act';
import { apiFailure, readForm, validationFailure, versionOf } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import { jakartaToday } from '#lib/keuangan/period';
import { samplePeriods } from '#lib/keuangan/sample';
import type { AccountingPeriod, PeriodClosePreview, PeriodSummary } from '#lib/keuangan/types';

type Page = { next_cursor?: string | null; has_more?: boolean; total?: number };

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	// Izin lihat periode = `period.view` (kontrak 07 §3); pemegang `period.manage` (Finance) ikut diizinkan.
	requireAny(permissions, 'period.view', 'period.manage');

	const q = pickQuery(url, ['q', 'cursor', 'status', 'year']);
	if (q.status && q.status !== 'closed' && q.status !== 'open') delete q.status;
	if (q.year && !/^\d{4}$/.test(q.year)) delete q.year;

	const r = await api<AccountingPeriod[]>(event, '/v1/accounting-periods', { query: q });

	let rows: AccountingPeriod[] = [];
	let page: Page = {};
	let summary: PeriodSummary | null = null;
	let sample = false;
	let loadError: string | null = null;

	if (r.ok) {
		rows = r.data;
		page = (r.page ?? {}) as Page;
		summary = (r.summary ?? null) as PeriodSummary | null;
	} else if (isNotImplemented(r)) {
		const s = samplePeriods({ q: q.q, status: q.status, year: q.year, cursor: q.cursor });
		rows = s.items;
		page = s.page;
		summary = s.summary;
		sample = true;
	} else loadError = r.error.message;

	return {
		// Tutup/Buka Kembali: period.manage. Adjustment: period.view + finance.view (semua nilainya uang; 07 §6.6).
		canManage: can(permissions, 'period.manage'),
		canAdjustments: can(permissions, 'period.view') && can(permissions, 'finance.view'),
		today: jakartaToday(),
		flash: url.searchParams.get('adjusted') ? 'adjusted' : null,
		rows,
		page,
		summary,
		sample,
		loadError,
		filtered: Boolean(q.q || q.status || q.year),
		activeCount: activeFilterCount(q),
		q,
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	};
};

// --- Aksi tulis (07 §6.6) --------------------------------------------------------------------
// TODO(design): kalimat sukses di bawah belum ada di dokumen desain.
export const actions: Actions = {
	/** Pratinjau penutupan (tanpa efek tulis): peringatan nasihat dari server. */
	preview: async (event) => {
		const f = await readForm(event);
		const period = periodKey(f.str('year'), f.str('month'));
		if (!period) return validationFailure({ period: 'Periode tidak valid.' });
		const r = await api<PeriodClosePreview>(event, '/v1/accounting-periods/preview', { query: { period } });
		if (!r.ok) return apiFailure(r.error);
		return { preview: r.data };
	},
	close: async (event) => {
		const f = await readForm(event);
		const period = periodKey(f.str('year'), f.str('month'));
		if (!period) return validationFailure({ period: 'Periode tidak valid.' });
		const note = f.str('note').trim();
		const r = await api<AccountingPeriod>(event, '/v1/accounting-periods', {
			method: 'POST',
			body: { period, ...(note ? { note } : {}), acknowledge_warnings: f.str('acknowledge_warnings') === 'on' },
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error);
		return { notice: `Periode ${r.data.period} berhasil ditutup.` };
	},
	reopen: async (event) => {
		const f = await readForm(event);
		const m = checkReason(f.str('reason'));
		if (m) return validationFailure({ reason: m });
		const r = await api<AccountingPeriod>(event, `/v1/accounting-periods/${encodeURIComponent(f.str('period_id'))}/reopen`, {
			method: 'POST',
			body: { reason: f.str('reason').trim(), version: versionOf(f) },
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error);
		return { notice: `Periode ${r.data.period} dibuka kembali.` };
	}
};
