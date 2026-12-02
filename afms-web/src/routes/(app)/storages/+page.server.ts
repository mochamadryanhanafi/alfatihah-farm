import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { firstHref, nextHref, pickQuery } from '#lib/server/list';
import { loadList, requirePermission } from '#lib/gudang/load.server';
import { sampleWarehouses } from '#lib/gudang/sample';
import type { Warehouse, WarehouseSummary } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'inventory.view');

	// Kontrak 04 §5.10: hanya `type`, `limit`, `cursor` (tanpa pencarian kode/nama).
	const query = pickQuery(url, ['type', 'cursor']);
	const list = await loadList<Warehouse, WarehouseSummary>(event, '/v1/warehouses', query, () => sampleWarehouses(permissions, { type: query.type, cursor: query.cursor }));

	return {
		...list,
		// Penerimaan Manual: hanya pemegang inventory.manage (kontrak 04 §5.13).
		canManage: can(permissions, 'inventory.manage'),
		type: query.type ?? '',
		filtered: Boolean(query.type),
		nextHref: list.page.next_cursor ? nextHref(url, list.page.next_cursor) : undefined,
		firstHref: query.cursor ? firstHref(url) : undefined
	};
};
