import { can } from '#lib/auth/can';
import type { PageServerLoad } from './$types';
import { loadList, loadLookup, requirePermission } from '#lib/ternak/load.server';
import { pickQuery } from '#lib/server/list';
import { MORTALITY_PERIODS, jakartaToday, resolvePeriod } from '#lib/ternak/period';
import { sampleMortalities, sampleMortalityFacets } from '#lib/ternak/sample';
import type { Mortality, MortalitySummary } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'mortality.view');

	const today = jakartaToday();
	const period = resolvePeriod(url, MORTALITY_PERIODS, today);
	const filters = pickQuery(url, ['q', 'status', 'pen_id']);
	const cursor = url.searchParams.get('cursor');
	const query: Record<string, string> = { ...period.query, ...filters };
	if (cursor) query.cursor = cursor;

	const res = await loadList<Mortality, MortalitySummary>(event, '/v1/mortalities', query, () =>
		sampleMortalities({ range: period.range, q: filters.q, status: filters.status, pen_id: filters.pen_id, cursor }, permissions)
	);

	const pens = res.sample ? sampleMortalityFacets().pens : await loadLookup(event, 'pens');

	const advanced = Object.keys(filters).filter((k) => k !== 'q').length;
	return {
		...res,
		canCreate: can(permissions, 'mortality.manage'),
		period: { key: period.key, range: period.range, customInvalid: period.customInvalid },
		today,
		filters,
		pens,
		advanced,
		filtered: Boolean(filters.q) || advanced > 0
	};
};
