import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { readDateRange } from '#lib/kandang/helpers';
import { loadList, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { samplePenLookups, sampleHandovers, sampleShiftLookups } from '#lib/kandang/sample';
import type { Handover, HandoversSummary } from '#lib/kandang/types';
import { activeFilterCount, pickQuery } from '#lib/server/list';

const FILTERS = ['pen_id', 'shift_id'] as const;

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'handover.view');

	const range = readDateRange(url);
	const hasDifference = url.searchParams.get('has_difference') === 'true';
	const filterOnly: Record<string, string> = { ...pickQuery(url, [...FILTERS]), ...(hasDifference ? { has_difference: 'true' } : {}) };
	const query: Record<string, string> = { ...pickQuery(url, ['q', 'cursor']), ...filterOnly, ...range.query };
	const filtered = Boolean(query.q) || Object.keys(filterOnly).length > 0 || Object.keys(range.query).length > 0;

	const [list, pens, shifts] = await Promise.all([
		loadList<Handover, HandoversSummary>(event, '/v1/handovers', query, () => sampleHandovers(permissions, query)),
		loadLookup(event, 'pens', {}, samplePenLookups),
		loadLookup(event, 'shifts', {}, sampleShiftLookups)
	]);

	return {
		canCreate: can(permissions, 'handover.manage'),
		rows: list.rows,
		page: list.page,
		summary: list.summary,
		sample: list.sample,
		loadError: list.loadError,
		pens,
		shifts,
		q: query.q ?? '',
		filters: filterOnly,
		hasDifference,
		filtered,
		from: range.from,
		to: range.to,
		rangeInvalid: range.invalid,
		activeCount: activeFilterCount({ ...filterOnly, ...(range.query.from ? { from: range.from } : {}) })
	};
};
