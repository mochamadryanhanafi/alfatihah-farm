import type { PageServerLoad } from './$types';
import { loadDetail, requirePermission } from '#lib/gudang/load.server';
import { sampleWarehouseDetail } from '#lib/gudang/sample';
import type { WarehouseDetail } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { params, url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'inventory.view');

	const raw = url.searchParams.get('occupancy');
	const occupancy = raw === 'occupied' || raw === 'empty' ? raw : 'all';
	const query: Record<string, string> = occupancy === 'all' ? {} : { occupancy };

	const { item, sample } = await loadDetail<WarehouseDetail>(event, `/v1/warehouses/${encodeURIComponent(params.id)}`, query, () =>
		sampleWarehouseDetail(params.id, occupancy)
	);
	return { warehouse: item, sample, occupancy };
};
