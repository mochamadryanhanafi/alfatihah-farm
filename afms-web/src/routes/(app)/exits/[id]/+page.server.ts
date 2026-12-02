import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadDetail, requirePermission } from '#lib/ternak/load.server';
import { sampleExitDetail } from '#lib/ternak/sample';
import type { Exit } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'exit.view');

	const { item, sample } = await loadDetail<Exit>(event, `/v1/livestock-exits/${encodeURIComponent(params.id)}`, () => sampleExitDetail(params.id));
	return { exit: item, sample, canViewLivestock: can(permissions, 'livestock.view') };
};
