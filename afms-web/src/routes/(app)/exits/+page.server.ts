import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { canExport, listExport } from '#lib/ternakform/list.server';
import { loadList, loadLookup, requirePermission } from '#lib/ternak/load.server';
import { pickQuery } from '#lib/server/list';
import { EXIT_PERIODS, jakartaToday, resolvePeriod } from '#lib/ternak/period';
import { sampleExitFacets, sampleExits } from '#lib/ternak/sample';
import type { Exit, ExitSummary } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'exit.view');

	const today = jakartaToday();
	const period = resolvePeriod(url, EXIT_PERIODS, today);
	const filters = pickQuery(url, ['q', 'category', 'pen_id']);
	const cursor = url.searchParams.get('cursor');
	const query: Record<string, string> = { ...period.query, ...filters };
	if (cursor) query.cursor = cursor;

	const res = await loadList<Exit, ExitSummary>(event, '/v1/livestock-exits', query, () =>
		sampleExits({ range: period.range, q: filters.q, category: filters.category, pen_id: filters.pen_id, cursor })
	);

	const pens = res.sample ? sampleExitFacets().pens : await loadLookup(event, 'pens');

	const advanced = Object.keys(filters).filter((k) => k !== 'q').length;
	return {
		...res,
		canExport: canExport(permissions),
		canCreate: can(permissions, 'exit.manage'),
		period: { key: period.key, range: period.range, customInvalid: period.customInvalid },
		today,
		filters,
		pens,
		advanced,
		filtered: Boolean(filters.q) || advanced > 0
	};
};

function exportFilters(url: URL): Record<string, string> {
	const period = resolvePeriod(url, EXIT_PERIODS, jakartaToday());
	return { ...period.query, ...pickQuery(url, ['q', 'category', 'pen_id']) };
}

export const actions: Actions = {
	/** Export Excel/CSV (POST /v1/exports resource=livestock_exits). */
	export: listExport('livestock_exits', exportFilters)
};
