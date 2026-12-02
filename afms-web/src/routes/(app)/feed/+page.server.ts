import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { readPeriod } from '#lib/kandang/helpers';
import { loadList, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { sampleCategoryLookups, sampleStockItems } from '#lib/kandang/sample';
import type { StockItem, StockSummary } from '#lib/kandang/types';
import { activeFilterCount, pickQuery } from '#lib/server/list';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'feed.view');

	const period = readPeriod(url, 'today');
	const belowMinimum = url.searchParams.get('below_minimum') === 'true';
	const filterOnly: Record<string, string> = { ...pickQuery(url, ['category_id', 'status']), ...(belowMinimum ? { below_minimum: 'true' } : {}) };
	// Daftar stok tanpa pagination (DESIGN §6.4): satu permintaan limit=100.
	const query: Record<string, string> = { ...pickQuery(url, ['q']), ...filterOnly, ...period.query, limit: '100' };
	const filtered = Boolean(query.q) || Object.keys(filterOnly).length > 0;

	const [list, categories] = await Promise.all([
		loadList<StockItem, StockSummary>(event, '/v1/stock-items', query, () => sampleStockItems(permissions, query)),
		loadLookup(event, 'stock-categories', {}, sampleCategoryLookups)
	]);

	return {
		rows: list.rows,
		page: list.page,
		summary: list.summary,
		sample: list.sample,
		loadError: list.loadError,
		categories,
		period: { key: period.key, from: period.from, to: period.to, invalid: period.invalid },
		q: query.q ?? '',
		filters: filterOnly,
		belowMinimum,
		filtered,
		canPurchase: can(permissions, 'master.manage'),
		canPurchaseList: can(permissions, 'master.view'),
		activeCount: activeFilterCount(filterOnly)
	};
};
