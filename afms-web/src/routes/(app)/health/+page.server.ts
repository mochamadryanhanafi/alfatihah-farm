import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { sampleHealth } from '#lib/kesehatan/sample';
import type { HealthRecord, HealthSummary } from '#lib/kesehatan/types';

const PERIODS = ['today', 'this_week', 'this_month', 'last_month', 'this_year', 'all'];
const ISO = /^\d{4}-\d{2}-\d{2}$/;

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'health.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}

	const query = pickQuery(url, ['q', 'period', 'from', 'to', 'status_after', 'cursor']);
	if (query.period && !PERIODS.includes(query.period)) delete query.period;
	if (query.status_after && !['active', 'quarantine'].includes(query.status_after)) delete query.status_after;
	// Rentang tanggal bebas: butuh keduanya yang valid, lalu period=custom (KONV §4).
	if (query.from && query.to && ISO.test(query.from) && ISO.test(query.to)) query.period = 'custom';
	else {
		delete query.from;
		delete query.to;
	}
	// Server menentukan bawaan (this_month); hanya kirim bila pengguna memilih.
	const filtered = Boolean(query.q || query.status_after || query.period);

	const r = await api<HealthRecord[]>(event, '/v1/health-records', { query });

	let sample = false;
	let loadError: string | null = null;
	let rows: HealthRecord[] = [];
	let page: PageInfo = {};
	let summary: HealthSummary | null = null;

	const dummy = await showDummy(event, r, query, '/v1/health-records');
	if (r.ok && !dummy) {
		rows = r.data;
		page = (r.page ?? {}) as PageInfo;
		summary = (r.summary ?? null) as HealthSummary | null;
	} else if (r.ok || isNotImplemented(r)) {
		sample = true;
		const s = sampleHealth({ q: query.q, statusAfter: query.status_after, cursor: query.cursor });
		rows = s.items;
		page = s.page;
		summary = s.summary;
	} else loadError = r.error.message;

	return {
		canCreate: can(permissions, 'health.manage'),
		rows,
		page,
		summary,
		sample,
		loadError,
		filtered,
		q: query.q ?? '',
		period: query.period ?? '',
		from: query.from ?? '',
		to: query.to ?? '',
		statusAfter: query.status_after ?? '',
		activeCount: [query.period, query.status_after].filter(Boolean).length
	};
};
