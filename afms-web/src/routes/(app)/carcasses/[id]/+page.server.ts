import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { printLabelAction } from '#lib/gudang/actions.server';
import { can } from '#lib/auth/can';
import { loadDetail, requirePermission } from '#lib/gudang/load.server';
import { sampleCarcassDetail } from '#lib/gudang/sample';
import type { CarcassDetail, LabelHistory } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'carcass.view');

	const { item, sample } = await loadDetail<CarcassDetail>(event, `/v1/carcasses/${encodeURIComponent(params.id)}`, {}, () => sampleCarcassDetail(params.id));
	const canLabel = can(permissions, 'label.print');
	// Riwayat Cetak Label (GET /v1/labels); kegagalan tidak boleh menjatuhkan halaman.
	let history: LabelHistory[] = [];
	let historyError = false;
	if (canLabel) {
		const h = await api<LabelHistory[]>(event, '/v1/labels', { query: { kind: 'carcass', target_id: params.id, limit: 50 } });
		if (h.ok) history = h.data;
		else historyError = true;
	}
	// Tautan hanya aktif bila sesi punya izin lihat tujuannya (kontrak 04 §5.9).
	return {
		carcass: item,
		sample,
		canLabel,
		history,
		historyError,
		links: { slaughter: can(permissions, 'slaughter.view'), inventory: can(permissions, 'inventory.view') }
	};
};

export const actions: Actions = {
	/** Cetak Label Karkas (POST /v1/labels, kind carcass). */
	print: (event) => printLabelAction(event, 'carcass')
};
