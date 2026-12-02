import { pickQuery } from '#lib/server/list';
import { loadList, requireView } from '#lib/tim/load';
import { samplePerformance } from '#lib/tim/sample';
import type { PageServerLoad } from './$types';
import type { PerformanceListSummary, PerformanceSummaryRow } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { viewer } = await requireView(event.parent, 'performance.view');
	const query = pickQuery(event.url, ['month', 'q']);
	const res = await loadList<PerformanceSummaryRow, PerformanceListSummary>(event, '/v1/performance', query, () => samplePerformance(query, viewer));
	return { ...res, query, filtered: Boolean(query.q) };
};
