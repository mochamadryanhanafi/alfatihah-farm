import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { firstHref, nextHref, pickQuery } from '#lib/server/list';
import { dateQuery } from '#lib/gudang/labels';
import { loadList, requirePermission } from '#lib/gudang/load.server';
import { sampleBatches } from '#lib/gudang/sample';
import type { SlaughterBatch, SlaughterBatchSummary } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'slaughter.view');

	// Kontrak 04 §5.1: status (boleh koma), period/from/to, cursor. Tidak ada pencarian `q` → tidak ada kotak cari.
	const picked = pickQuery(url, ['status', 'cursor']);
	const dates = dateQuery(url.searchParams.get('from'), url.searchParams.get('to'));
	const query = { ...picked, ...dates };

	const list = await loadList<SlaughterBatch, SlaughterBatchSummary>(event, '/v1/slaughter-batches', query, () =>
		sampleBatches({ status: query.status, from: dates.from, to: dates.to, cursor: query.cursor })
	);

	return {
		...list,
		canManage: can(permissions, 'slaughter.manage'),
		filter: { status: query.status ?? '', from: dates.from ?? '', to: dates.to ?? '' },
		filtered: Boolean(query.status || dates.from),
		nextHref: list.page.next_cursor ? nextHref(url, list.page.next_cursor) : undefined,
		firstHref: query.cursor ? firstHref(url) : undefined
	};
};
