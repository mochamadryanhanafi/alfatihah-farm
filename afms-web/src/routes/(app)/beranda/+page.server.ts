import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { isFieldManager, pickPen } from '#lib/beranda/helpers';
import type { Home } from '#lib/beranda/types';
import { api } from '#lib/server/api';
import type { Pen, PenDetail } from '#lib/kandang/types';

/**
 * Beranda Denah (Farm Manager). Peran lain — atau varian beranda selain `manager` dari server — diarahkan ke Dashboard.
 * Data: GET /v1/home (perhatian, ringkasan farm, aksi cepat, tugas, serah terima), GET /v1/pens (tab), GET /v1/pens/{id}.
 * Tiap sumber gagal sendiri-sendiri; galat tidak disamarkan dengan data contoh.
 */
export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!isFieldManager(permissions)) redirect(303, '/dashboard');

	const [home, pens] = await Promise.all([api<Home>(event, '/v1/home'), api<Pen[]>(event, '/v1/pens', { query: { limit: '100' } })]);
	if (home.ok && home.data.variant !== 'manager') redirect(303, '/dashboard');

	const penList = pens.ok ? pens.data : [];
	const chosen = pickPen(penList, url.searchParams.get('kandang'));
	const detail = chosen ? await api<PenDetail>(event, `/v1/pens/${encodeURIComponent(chosen.id)}`) : null;

	return {
		home: home.ok ? home.data : null,
		homeError: home.ok || home.error.status === 403 ? null : home.error.message,
		pens: penList,
		pensError: pens.ok ? null : pens.error.message,
		pen: detail?.ok ? detail.data : null,
		penError: detail && !detail.ok ? detail.error.message : null,
		selectedId: chosen?.id ?? null
	};
};
