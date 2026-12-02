import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadDetail, requirePermission } from '#lib/kandang/load.server';
import { sampleBlock } from '#lib/kandang/sample';
import type { BlockDetail } from '#lib/kandang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'farm.view');
	const r = await loadDetail<BlockDetail>(event, `/v1/blocks/${encodeURIComponent(params.id)}`, () => sampleBlock(permissions, params.id), 'Blok tidak ditemukan.');
	return { block: r.item, sample: r.sample, canViewAnimals: can(permissions, 'livestock.view'), canViewTransfers: can(permissions, 'transfer.view') };
};
