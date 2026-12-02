import type { PageServerLoad } from './$types';
import { loadDetail, requirePermission } from '#lib/kandang/load.server';
import { sampleHandover } from '#lib/kandang/sample';
import type { Handover } from '#lib/kandang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'handover.view');
	const r = await loadDetail<Handover>(event, `/v1/handovers/${encodeURIComponent(params.id)}`, () => sampleHandover(permissions, params.id), 'Serah terima tidak ditemukan.');
	return { handover: r.item, sample: r.sample, saved: event.url.searchParams.get('saved') === '1' };
};
