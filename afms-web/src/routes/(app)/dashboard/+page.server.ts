import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isPeriodKey, jakartaDate, periodRange } from '#lib/dashboard/period';
import { sampleDashboard, sampleTrends } from '#lib/dashboard/sample';
import type { Dashboard, PeriodKey, Trends } from '#lib/dashboard/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'dashboard.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}

	const today = jakartaDate(new Date());
	const rawKey = url.searchParams.get('period');
	let key: PeriodKey = isPeriodKey(rawKey) ? rawKey : 'this_month';
	const fromQ = url.searchParams.get('from');
	const toQ = url.searchParams.get('to');

	// Custom: tanpa rentang → isian tanggal terbuka dengan data Bulan Ini; rentang salah (mis. mulai > akhir)
	// → kembali ke Bulan Ini dan beri tahu. Server tetap menjadi penentu (from > to → 400).
	const month = periodRange('this_month', today)!;
	let customInvalid = false;
	let range = periodRange(key, today, fromQ, toQ);
	if (!range) {
		customInvalid = Boolean(fromQ || toQ);
		if (customInvalid) key = 'this_month';
		range = month;
	}

	const query = key === 'custom' ? { period: key, from: range.from, to: range.to } : { period: key };
	const [dash, trends] = await Promise.all([
		api<Dashboard>(event, '/v1/dashboard', { query }),
		api<Trends>(event, '/v1/dashboard/trends', { query: { ...query, months: 6 } })
	]);

	// 501 = endpoint belum diimplementasikan di API → data contoh (ditandai jelas di UI). Galat lain tidak disamarkan.
	const notImplemented = (r: { ok: boolean; error?: { status: number } }) => !r.ok && r.error?.status === 501;
	let sample = false;
	let loadError: string | null = null;

	let dashboard: Dashboard | null = null;
	if (dash.ok) dashboard = dash.data;
	else if (notImplemented(dash)) {
		dashboard = sampleDashboard(permissions, key, range.from, range.to);
		sample = true;
	} else loadError = dash.error.message;

	let trendData: Trends = {};
	if (trends.ok) trendData = trends.data;
	else if (notImplemented(trends)) {
		trendData = sampleTrends(permissions);
		sample = true;
	}

	return { dashboard, trends: trendData, sample, loadError, key, range, customInvalid, today };
};
