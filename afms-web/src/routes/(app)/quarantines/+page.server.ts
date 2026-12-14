import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { sampleQuarantines, type QuarantineTab } from '#lib/kesehatan/sample';
import type { Quarantine, QuarantineSummary } from '#lib/kesehatan/types';

const STATUS_BY_TAB: Record<QuarantineTab, string | undefined> = {
	active: 'active',
	history: 'cleared,dead',
	all: undefined
};

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'health.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}

	const rawTab = url.searchParams.get('tab');
	const tab: QuarantineTab = rawTab === 'history' || rawTab === 'all' ? rawTab : 'active';
	const query = pickQuery(url, ['q', 'cursor']);
	const filtered = Boolean(query.q);

	const r = await api<Quarantine[]>(event, '/v1/quarantines', { query: { ...query, status: STATUS_BY_TAB[tab] } });

	let sample = false;
	let loadError: string | null = null;
	let rows: Quarantine[] = [];
	let page: PageInfo = {};
	let summary: QuarantineSummary | null = null;

	const dummy = await showDummy(event, r, query, '/v1/quarantines');
	if (r.ok && !dummy) {
		rows = r.data;
		page = (r.page ?? {}) as PageInfo;
		summary = (r.summary ?? null) as QuarantineSummary | null;
	} else if (r.ok || isNotImplemented(r)) {
		sample = true;
		const s = sampleQuarantines({ tab, q: query.q, cursor: query.cursor });
		rows = s.items;
		page = s.page;
		summary = s.summary;
	} else loadError = r.error.message;

	return { rows, page, summary, sample, loadError, filtered, tab, q: query.q ?? '' };
};
