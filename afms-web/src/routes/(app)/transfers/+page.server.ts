import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { readDateRange } from '#lib/kandang/helpers';
import { loadList, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { samplePenLookups, sampleSentTransfers, sampleTransfers } from '#lib/kandang/sample';
import type { Transfer, TransfersSummary } from '#lib/kandang/types';
import { activeFilterCount, pickQuery } from '#lib/server/list';

const FILTERS = ['type', 'pen_id', 'block_id', 'status'] as const;

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'transfer.view');

	const range = readDateRange(url);
	const query = { ...pickQuery(url, ['q', 'cursor', ...FILTERS]), ...range.query };
	const filterOnly = pickQuery(url, [...FILTERS]);
	const filtered = Boolean(query.q) || Object.keys(filterOnly).length > 0 || Object.keys(range.query).length > 0;

	// Banner "mutasi lama belum selesai" (status Dikirim, semua periode) — tidak fatal bila gagal.
	const [list, sent, pens] = await Promise.all([
		loadList<Transfer, TransfersSummary>(event, '/v1/transfers', query, () => sampleTransfers(permissions, query)),
		loadList<Transfer, TransfersSummary>(event, '/v1/transfers', { status: 'sent', period: 'all', limit: '5' }, () => ({
			data: sampleSentTransfers(),
			page: { total: sampleSentTransfers().length, has_more: false, next_cursor: null }
		})),
		loadLookup(event, 'pens', {}, samplePenLookups)
	]);

	return {
		canCreate: can(permissions, 'transfer.manage'),
		rows: list.rows,
		page: list.page,
		summary: list.summary,
		sample: list.sample || sent.sample,
		loadError: list.loadError,
		sentOld: sent.loadError ? [] : sent.rows,
		pens,
		q: query.q ?? '',
		filters: filterOnly,
		filtered,
		from: range.from,
		to: range.to,
		rangeInvalid: range.invalid,
		activeCount: activeFilterCount({ ...filterOnly, ...(range.query.from ? { from: range.from } : {}) })
	};
};
