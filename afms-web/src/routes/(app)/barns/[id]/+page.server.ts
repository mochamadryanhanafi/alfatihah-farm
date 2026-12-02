import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadDetail, loadList, requirePermission } from '#lib/kandang/load.server';
import { sampleHandovers, samplePen, sampleTransfers } from '#lib/kandang/sample';
import type { Handover, HandoversSummary, PenDetail, Transfer, TransfersSummary } from '#lib/kandang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'farm.view');

	const pen = await loadDetail<PenDetail>(event, `/v1/pens/${encodeURIComponent(params.id)}`, () => samplePen(permissions, params.id), 'Kandang tidak ditemukan.');

	// Mutasi & serah terima terbaru kandang ini (tidak fatal bila gagal / tanpa izin).
	const q = { pen_id: params.id, limit: '5' };
	const [transfers, handovers] = await Promise.all([
		can(permissions, 'transfer.view')
			? loadList<Transfer, TransfersSummary>(event, '/v1/transfers', { ...q, period: 'all' }, () => sampleTransfers(permissions, { pen_id: params.id }))
			: null,
		can(permissions, 'handover.view')
			? loadList<Handover, HandoversSummary>(event, '/v1/handovers', q, () => sampleHandovers(permissions, { pen_id: params.id }))
			: null
	]);

	return {
		pen: pen.item,
		transfers: transfers && !transfers.loadError ? transfers.rows.slice(0, 5) : null,
		handovers: handovers && !handovers.loadError ? handovers.rows.slice(0, 5) : null,
		canViewAnimals: can(permissions, 'livestock.view'),
		sample: pen.sample || Boolean(transfers?.sample) || Boolean(handovers?.sample)
	};
};
