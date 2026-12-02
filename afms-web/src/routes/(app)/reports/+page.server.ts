import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { jakartaDate, periodRange } from '#lib/dashboard/period';
import { parseReportQuery } from '#lib/umum/report';
import { sampleCatalog } from '#lib/umum/sample';
import type { ReportCatalogItem } from '#lib/umum/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'report.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}

	const q = parseReportQuery(url);
	// "Semua" hanya ada di halaman laporan (06 §3.4); di Pusat Laporan jatuh ke Bulan Ini.
	const period = q.period === 'all' ? 'this_month' : q.period;
	const today = jakartaDate(new Date());
	const range = periodRange(period, today, q.from, q.to) ?? periodRange('this_month', today)!;

	// Katalog = seluruh laporan yang diizinkan, tanpa paging (≤ 44); pencarian/saring dilakukan di halaman.
	const r = await api<ReportCatalogItem[]>(event, '/v1/reports');
	let catalog: ReportCatalogItem[] = [];
	let sample = false;
	let loadError: string | null = null;
	if (r.ok) catalog = r.data;
	else if (isNotImplemented(r)) {
		catalog = sampleCatalog(permissions);
		sample = true;
	} else loadError = r.error.message;

	return { catalog, sample, loadError, period, from: range.from, to: range.to, invalidRange: q.invalidRange };
};
