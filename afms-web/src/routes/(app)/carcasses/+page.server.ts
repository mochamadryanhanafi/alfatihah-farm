import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { printLabelAction } from '#lib/gudang/actions.server';
import { firstHref, nextHref, pickQuery } from '#lib/server/list';
import { dateQuery } from '#lib/gudang/labels';
import { loadList, requirePermission } from '#lib/gudang/load.server';
import { sampleCarcasses } from '#lib/gudang/sample';
import type { Carcass, CarcassSummary } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'carcass.view');

	const picked = pickQuery(url, ['status', 'q', 'slaughter_batch_id', 'cursor']);
	const dates = dateQuery(url.searchParams.get('from'), url.searchParams.get('to'));
	const query = { ...picked, ...dates };

	const list = await loadList<Carcass, CarcassSummary>(event, '/v1/carcasses', query, () =>
		sampleCarcasses({ status: query.status, q: query.q, slaughter_batch_id: query.slaughter_batch_id, from: dates.from, to: dates.to, cursor: query.cursor })
	);

	return {
		...list,
		// Cetak label: izin label.print + lihat karkas (kontrak 07 §6.12).
		canLabel: can(permissions, 'label.print'),
		filter: { q: query.q ?? '', status: query.status ?? '', from: dates.from ?? '', to: dates.to ?? '', batch: query.slaughter_batch_id ?? '' },
		filtered: Boolean(query.q || query.status || dates.from || query.slaughter_batch_id),
		nextHref: list.page.next_cursor ? nextHref(url, list.page.next_cursor) : undefined,
		firstHref: query.cursor ? firstHref(url) : undefined
	};
};

export const actions: Actions = {
	/** Cetak Label Karkas (POST /v1/labels, kind carcass). */
	print: (event) => printLabelAction(event, 'carcass')
};
