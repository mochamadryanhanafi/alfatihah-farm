import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { canExport, importKeys, listExport } from '#lib/ternakform/list.server';
import { loadList, loadLookup, requirePermission } from '#lib/ternak/load.server';
import { pickQuery } from '#lib/server/list';
import { INTAKE_PERIODS, jakartaToday, resolvePeriod } from '#lib/ternak/period';
import { sampleIntakeFacets, sampleIntakes } from '#lib/ternak/sample';
import type { Intake, IntakeSummary } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'livestock.view');

	const today = jakartaToday();
	const period = resolvePeriod(url, INTAKE_PERIODS, today);
	const filters = pickQuery(url, ['q', 'supplier_id', 'pen_id', 'origin']);
	const cursor = url.searchParams.get('cursor');
	const query: Record<string, string> = { ...period.query, ...filters };
	if (cursor) query.cursor = cursor;

	const res = await loadList<Intake, IntakeSummary>(event, '/v1/livestock-intakes', query, () =>
		sampleIntakes({ range: period.range, q: filters.q, pen_id: filters.pen_id, origin: filters.origin, cursor })
	);

	let pens: { id: string; label: string }[] | null;
	let suppliers: { id: string; label: string }[] | null = null;
	if (res.sample) pens = sampleIntakeFacets().pens;
	else [pens, suppliers] = await Promise.all([loadLookup(event, 'pens'), loadLookup(event, 'suppliers')]);

	const advanced = Object.keys(filters).filter((k) => k !== 'q').length;
	const imports = await importKeys(event, permissions);
	return {
		...res,
		canExport: canExport(permissions),
		canIntake: can(permissions, 'livestock.manage'),
		importHref: imports.includes('livestock-intakes') ? '/imports?template=livestock-intakes' : null,
		period: { key: period.key, range: period.range, customInvalid: period.customInvalid },
		today,
		filters,
		pens,
		suppliers,
		advanced,
		filtered: Boolean(filters.q) || advanced > 0
	};
};

/** Saringan ekspor = query daftar (periode + saringan), tanpa kursor. */
function exportFilters(url: URL): Record<string, string> {
	const period = resolvePeriod(url, INTAKE_PERIODS, jakartaToday());
	return { ...period.query, ...pickQuery(url, ['q', 'supplier_id', 'pen_id', 'origin']) };
}

export const actions: Actions = {
	/** Export Excel/CSV (POST /v1/exports resource=livestock_intakes). */
	export: listExport('livestock_intakes', exportFilters)
};
