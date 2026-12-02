import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { readPeriod } from '#lib/kandang/helpers';
import { loadList, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { sampleFeedItemLookups, sampleFeedings, samplePenLookups } from '#lib/kandang/sample';
import type { Feeding, FeedingsSummary } from '#lib/kandang/types';
import { activeFilterCount, pickQuery } from '#lib/server/list';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'feed.view');

	const period = readPeriod(url, 'today');
	const filterOnly = pickQuery(url, ['pen_id', 'time_slot', 'item_id']);
	const query = { ...pickQuery(url, ['cursor']), ...filterOnly, ...period.query };
	const filtered = Object.keys(filterOnly).length > 0;

	const [list, pens, items] = await Promise.all([
		loadList<Feeding, FeedingsSummary>(event, '/v1/feedings', query, () => sampleFeedings(permissions, query)),
		loadLookup(event, 'pens', {}, samplePenLookups),
		loadLookup(event, 'stock-items', { is_feed: 'true' }, sampleFeedItemLookups)
	]);

	return {
		canCreate: can(permissions, 'feed.manage'),
		rows: list.rows,
		page: list.page,
		summary: list.summary,
		sample: list.sample,
		loadError: list.loadError,
		pens,
		items,
		period: { key: period.key, from: period.from, to: period.to, invalid: period.invalid },
		filters: filterOnly,
		filtered,
		activeCount: activeFilterCount(filterOnly)
	};
};
