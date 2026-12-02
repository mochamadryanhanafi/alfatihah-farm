import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import { apiInvalid, farmAccess, idemOf, invalid, uploadOptional } from '#lib/ternakform/action.server';
import { emptyIntake, INTAKE_ERROR_KEYS, INTAKE_FIELDS, intakeBody, readValues, validateIntake } from '#lib/ternakform/forms';

/** Catat Ternak Masuk (AFMS-105, POST /v1/livestock-intakes). Satu permintaan = satu ekor; "Catat Lagi" = percobaan baru. */
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'livestock.manage');
	const today = jakartaToday();
	return { values: emptyIntake(today), idem: crypto.randomUUID(), canPrice: can(permissions, 'finance.view'), today };
};

export const actions: Actions = {
	default: async (event) => {
		const { permissions } = await farmAccess(event, 'livestock.manage');
		const ctx = { today: jakartaToday(), canPrice: can(permissions, 'finance.view') };
		const fd = await event.request.formData();
		const values = readValues(fd, INTAKE_FIELDS);
		values.eartag = values.eartag.toUpperCase();

		// Validasi saat simpan: semua galat sekaligus, pesan persis dari kontrak.
		const errors = validateIntake(values, ctx);
		if (Object.keys(errors).length) return invalid(values, errors);

		const up = await uploadOptional(event, fd);
		if (up.error) return invalid(values, { photo_upload_id: up.error });

		const r = await api<{ livestock: { id: string; eartag: string }; quarantine_id?: string | null }>(event, '/v1/livestock-intakes', {
			method: 'POST',
			body: intakeBody(values, ctx, up.id),
			idempotencyKey: idemOf(fd)
		});
		if (!r.ok) return apiInvalid(r, values, INTAKE_ERROR_KEYS);
		const q = new URLSearchParams({ ok: 'intake', e: r.data.livestock.eartag });
		// TODO(design): catatan karantina setelah simpan; teks banner pra-simpan ada di kontrak §5.10 (butir 3).
		if (r.data.quarantine_id) q.set('note', 'Ternak ini langsung tercatat sedang dikarantina.');
		redirect(303, `/animals/${r.data.livestock.id}?${q}`);
	}
};
