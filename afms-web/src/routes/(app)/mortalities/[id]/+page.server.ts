import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { loadDetail, requirePermission } from '#lib/ternak/load.server';
import { sampleMortalityDetail } from '#lib/ternak/sample';
import type { Mortality } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'mortality.view');

	const { item, sample } = await loadDetail<Mortality>(event, `/v1/mortalities/${encodeURIComponent(params.id)}`, () => sampleMortalityDetail(params.id, permissions));
	return { mortality: item, sample, canViewLivestock: can(permissions, 'livestock.view'), canViewExit: can(permissions, 'exit.view') };
};

export const actions: Actions = {
	/** Setujui laporan kematian (POST /v1/mortalities/{id}/approve). Izin & status ditegakkan server; tombol hanya tampil bila `allowed_actions` memuat `approve`. */
	approve: async (event) => {
		const r = await api<Mortality>(event, `/v1/mortalities/${encodeURIComponent(event.params.id)}/approve`, { method: 'POST', body: {} });
		if (r.ok) return { approved: true };
		if (r.error.status === 501) {
			// Jangan pura-pura berhasil.
			return fail(501, { message: 'Persetujuan belum dapat diproses: fitur ini belum tersedia di server.' });
		}
		return fail(r.error.status === 0 ? 503 : r.error.status, { message: r.error.message });
	}
};
