import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import type { LivestockDetail } from '#lib/ternak/types';
import { apiInvalid, farmAccess, invalid, uploadOptional, type FormFail } from '#lib/ternakform/action.server';
import { canAction, EDIT_ERROR_KEYS, EDIT_FIELDS, editPatch, editValues, isEmptyPatch, readValues, validateEdit } from '#lib/ternakform/forms';

/** Ubah Ternak (AFMS-103, PATCH /v1/livestock/{id}). Kandang, blok, status, kondisi, dan bobot awal TIDAK diubah di sini (kontrak 02 §5.4). */
export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'livestock.manage');

	const r = await api<LivestockDetail>(event, `/v1/livestock/${encodeURIComponent(params.id)}`);
	if (!r.ok) error(r.error.status >= 400 && r.error.status < 600 ? r.error.status : 503, r.error.status === 404 ? 'Data tidak ditemukan.' : r.error.message, { code: r.error.code });
	const a = r.data;

	// Sudah keluar → tidak dapat diubah (kontrak 409 state_conflict). `allowed_actions` dibaca bila server mengirimnya.
	const blocked = a.status !== 'active' ? 'Ternak sudah keluar dan tidak dapat diubah.' : !canAction('edit', a.allowed_actions, true) ? 'Anda tidak dapat mengubah ternak ini.' : null; // TODO(design): pesan kedua
	// 💰 harga beli: hanya bila berizin DAN field dikirim server.
	const canPrice = can(permissions, 'finance.view') && typeof a.purchase_price_amount === 'number';
	const values = editValues(a);
	if (!canPrice) values.purchase_price = '';
	return {
		id: params.id,
		eartag: a.eartag,
		blocked,
		values,
		orig: JSON.stringify(values),
		version: a.version ?? 0,
		canPrice,
		hasPhoto: Boolean(a.photo_url),
		today: jakartaToday()
	};
};

export const actions: Actions = {
	default: async (event) => {
		const { permissions } = await farmAccess(event, 'livestock.manage');
		const ctx = { today: jakartaToday(), canPrice: can(permissions, 'finance.view') };
		const fd = await event.request.formData();
		const values = readValues(fd, EDIT_FIELDS);
		values.eartag = values.eartag.toUpperCase();
		let orig: Record<string, string> = {};
		try {
			orig = JSON.parse(String(fd.get('orig') ?? '{}')) as Record<string, string>;
		} catch {
			/* diff terhadap kosong: semua field terkirim */
		}
		const version = Number(fd.get('version'));
		const hold = { orig: JSON.stringify(orig), version: String(version) };

		const errors = validateEdit(values, ctx);
		if (Object.keys(errors).length) return invalid({ ...values, ...hold }, errors);

		const up = await uploadOptional(event, fd);
		if (up.error) return invalid({ ...values, ...hold }, { photo_upload_id: up.error });

		const patch = editPatch(values, orig, version, ctx, { uploadId: up.id, remove: fd.get('remove_photo') === 'on' });
		if (isEmptyPatch(patch)) {
			return fail(422, { values: { ...values, ...hold }, errors: {}, banner: 'Tidak ada perubahan untuk disimpan.', extra: [], reload: false, keep: false } satisfies FormFail); // TODO(design)
		}

		const r = await api<LivestockDetail>(event, `/v1/livestock/${encodeURIComponent(event.params.id)}`, { method: 'PATCH', body: patch });
		if (!r.ok) return apiInvalid(r, { ...values, ...hold }, EDIT_ERROR_KEYS);
		redirect(303, `/animals/${event.params.id}?ok=edit`);
	}
};
