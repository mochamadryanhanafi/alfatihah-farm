import type { Actions, PageServerLoad } from './$types';
import { invalid, runAction } from '#lib/kandang/actions.server';
import { pick, validateReason } from '#lib/kandang/formkit';
import { loadDetail, requirePermission } from '#lib/kandang/load.server';
import { sampleFeeding } from '#lib/kandang/sample';
import type { Feeding } from '#lib/kandang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'feed.view');
	const r = await loadDetail<Feeding>(event, `/v1/feedings/${encodeURIComponent(params.id)}`, () => sampleFeeding(permissions, params.id), 'Catatan pemberian pakan tidak ditemukan.');
	return { feeding: r.item, sample: r.sample, saved: event.url.searchParams.get('saved') === '1' };
};

export const actions: Actions = {
	/** Hapus satu baris pakan dari catatan (AFMS-310 "Hapus catatan"): stok dikembalikan; alasan wajib 1–200 karakter. */
	removeItem: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, ['feeding_item_id', 'reason']);
		const errors: Record<string, string> = {};
		if (!v.feeding_item_id) errors.feeding_item_id = 'Baris pakan tidak ditemukan.';
		const re = validateReason(v.reason);
		if (re) errors.reason = re;
		if (Object.keys(errors).length) return invalid('removeItem', v, errors);
		return runAction<Feeding>(event, {
			action: 'removeItem',
			path: `/v1/feedings/${encodeURIComponent(event.params.id)}/remove-item`,
			body: { feeding_item_id: v.feeding_item_id, reason: v.reason.trim() },
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known: (f) => f === 'feeding_item_id' || f === 'reason',
			ok: () => 'Baris pakan dihapus. Stok dikembalikan.' // TODO(design): teks sukses hapus catatan pakan
		});
	}
};
