import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { startExport } from '#lib/impor/export.server';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { parseReportQuery } from '#lib/umum/report';
import type { LookupItem, ReportCatalogItem, ReportResult } from '#lib/umum/types';

const FORBIDDEN = 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';
const NOT_FOUND = 'Data tidak ditemukan. Data yang Anda buka mungkin sudah dihapus atau dipindahkan.';

/** Query ke API laporan: periode (+ rentang bila custom) dan saringan khusus laporan. */
function reportQuery(url: URL) {
	const q = parseReportQuery(url);
	const query: Record<string, string> = { period: q.period, ...q.filters };
	if (q.period === 'custom' && q.from && q.to) {
		query.from = q.from;
		query.to = q.to;
	}
	return { q, query };
}

export const load: PageServerLoad = async (event) => {
	const { url, params, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'report.view')) error(403, FORBIDDEN, { code: 'forbidden' });

	const id = params.code;
	const { q, query } = reportQuery(url);

	const [run, cat] = await Promise.all([
		api<ReportResult>(event, `/v1/reports/${encodeURIComponent(id)}`, { query }),
		api<ReportCatalogItem[]>(event, '/v1/reports')
	]);

	const sample = false;
	const sampleMissing = false;
	let loadError: string | null = null;
	let result: ReportResult | null = null;
	const catalog: ReportCatalogItem[] = cat.ok ? cat.data : [];

	if (run.ok) result = run.data;
	else if (run.error.status === 404) error(404, NOT_FOUND, { code: 'not_found' });
	else if (run.error.status === 403) error(403, FORBIDDEN, { code: 'forbidden' });
	else loadError = run.error.message;

	const item = catalog.find((r) => r.id === id) ?? null;

	// Saringan bertipe lookup: isi pilihan dari /v1/lookups/{nama}. Gagal → saringan itu dinyatakan belum tersedia.
	const lookups: Record<string, LookupItem[] | null> = {};
	if (result) {
		await Promise.all(
			result.filters
				.filter((f) => f.type === 'lookup' && f.lookup)
				.map(async (f) => {
					const parentValue = f.depends_on ? q.filters[f.depends_on] : undefined;
					const r = await api<LookupItem[]>(event, `/v1/lookups/${encodeURIComponent(f.lookup!)}`, {
						query: { limit: 100, ...(f.depends_on && parentValue ? { [f.depends_on]: parentValue } : {}) }
					});
					lookups[f.key] = r.ok ? r.data : null;
				})
		);
	}

	return { id, item, result, sample, sampleMissing, loadError, lookups, q: { period: q.period, from: q.from, to: q.to, filters: q.filters }, invalidRange: q.invalidRange };
};

export const actions: Actions = {
	/** Ekspor: POST /v1/reports/{id}/exports → URL bertanda tangan → redirect ke unduhan (06 §5.10). */
	export: async (event) => {
		// Izin ditegakkan API (report.view + izin laporan); aksi ini hanya meneruskan.
		const fd = await event.request.formData();
		const format = String(fd.get('format') ?? '');
		if (!['pdf', 'xlsx', 'csv'].includes(format)) return fail(422, { exportError: 'Format tidak didukung untuk laporan ini.' });

		const { q } = reportQuery(event.url);
		const body: Record<string, unknown> = { format, period: q.period };
		if (q.period === 'custom') {
			body.from = q.from;
			body.to = q.to;
		}
		if (Object.keys(q.filters).length) body.filters = q.filters;

		const r = await api<{ url: string; filename: string }>(event, `/v1/reports/${encodeURIComponent(event.params.code)}/exports`, { method: 'POST', body });
		if (r.ok) {
			if (!/^https?:\/\//.test(r.data.url)) return fail(502, { exportError: 'Berkas ekspor tidak dapat dibuka. Coba lagi.' });
			redirect(303, r.data.url, { external: true });
		}
		if (isNotImplemented(r)) {
			return fail(501, { exportError: 'Ekspor belum tersedia: endpoint ekspor laporan belum diimplementasikan di API.' });
		}
		return fail(r.error.status || 500, { exportError: r.error.message });
	},

	/**
	 * Cetak Laporan: PDF dibuat server (kop farm + logo), dibuka di tab baru untuk dilihat/dicetak — bukan cetak halaman
	 * browser. Sama dengan ekspor PDF, hanya URL-nya ditandai `inline=1` agar tampil di penampil PDF.
	 */
	print: async (event) => {
		const { q } = reportQuery(event.url);
		const body: Record<string, unknown> = { format: 'pdf', period: q.period };
		if (q.period === 'custom') {
			body.from = q.from;
			body.to = q.to;
		}
		if (Object.keys(q.filters).length) body.filters = q.filters;
		const r = await api<{ url: string }>(event, `/v1/reports/${encodeURIComponent(event.params.code)}/exports`, { method: 'POST', body });
		if (r.ok) {
			if (!/^https?:\/\//.test(r.data.url)) return fail(502, { exportError: 'Berkas ekspor tidak dapat dibuka. Coba lagi.' });
			redirect(303, r.data.url + (r.data.url.includes('?') ? '&' : '?') + 'inline=1', { external: true });
		}
		return fail(r.error.status || 500, { exportError: r.error.message });
	},

	/**
	 * Ekspor besar (asinkron): POST /v1/reports/{id}/export-jobs → selalu 202 + Job (07 §6.9).
	 * Halaman lalu polling /jobs/{id} dan mengunduh URL bertanda tangan saat `succeeded`.
	 */
	exportAsync: async (event) => {
		const fd = await event.request.formData();
		const format = String(fd.get('format') ?? '');
		if (!['pdf', 'xlsx', 'csv'].includes(format)) return fail(422, { exportError: 'Format tidak didukung untuk laporan ini.' });
		const { q } = reportQuery(event.url);
		const body: Record<string, unknown> = { format, period: q.period };
		if (q.period === 'custom') {
			body.from = q.from;
			body.to = q.to;
		}
		if (Object.keys(q.filters).length) body.filters = q.filters;
		return startExport(event, `/v1/reports/${encodeURIComponent(event.params.code)}/export-jobs`, body);
	}
};
