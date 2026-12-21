import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { exportAction } from '#lib/dokumen/export.server';
import { api } from '#lib/server/api';
import type { Trends } from '#lib/dashboard/types';
import { requireAny } from '#lib/keuangan/guard';
import { resolvePeriod } from '#lib/keuangan/period';
import type { ProfitabilityRow, ProfitabilitySummary } from '#lib/keuangan/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'finance.view');

	const p = resolvePeriod(url);
	const view = url.searchParams.get('view') === 'product' ? 'product' : 'pen';

	const [r, trends] = await Promise.all([
		api<ProfitabilityRow[]>(event, '/v1/profitability', { query: { ...p.query, view } }),
		// Tren Bulanan memakai seri keuangan dashboard (6 bulan terakhir, tidak mengikuti filter periode halaman).
		api<Trends>(event, '/v1/dashboard/trends', { query: { period: 'this_month', months: 6 } })
	]);

	let rows: ProfitabilityRow[] = [];
	let summary: ProfitabilitySummary | null = null;
	const sample = false;
	let loadError: string | null = null;

	if (r.ok) {
		rows = r.data ?? [];
		summary = (r.summary ?? null) as ProfitabilitySummary | null;
	} else loadError = r.error.message;

	const monthly: NonNullable<Trends['finance_monthly']> | null = trends.ok ? (trends.data.finance_monthly ?? null) : null;
	const monthlySample = false;

	return { rows, summary, sample, loadError, view, period: p, monthly, monthlySample, canExport: can(permissions, 'export.run') };
};

// Cetak/PDF · Excel · CSV: POST /v1/exports resource=profitability (pdf hanya untuk sumber ini, 07 §6.9). Filter: periode + tab.
export const actions: Actions = {
	export: exportAction('profitability', ['view'], ['pdf', 'xlsx', 'csv'], (f) => {
		if (f.view !== 'product') f.view = 'pen';
	})
};
