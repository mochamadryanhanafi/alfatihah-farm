import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import { apiInvalid, farmAccess, idemOf, invalid } from '#lib/ternakform/action.server';
import { emptyExit, EXIT_ERROR_KEYS, EXIT_FIELDS, exitBody, readValues, validateExit } from '#lib/ternakform/forms';

/**
 * Catat Ternak Keluar manual (AFMS-115, POST /v1/livestock-exits): hanya Hibah / Pindah farm / Lainnya.
 * Terjual, Dipotong, dan Mati dicatat otomatis oleh modul masing-masing. Ternak terikat SO aktif/jadwal potong ditolak server (pesan ditampilkan apa adanya).
 */
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'exit.manage');
	const today = jakartaToday();
	return { values: emptyExit(today), idem: crypto.randomUUID(), today };
};

export const actions: Actions = {
	default: async (event) => {
		await farmAccess(event, 'exit.manage');
		const fd = await event.request.formData();
		const values = readValues(fd, EXIT_FIELDS);

		const errors = validateExit(values, jakartaToday());
		if (Object.keys(errors).length) return invalid(values, errors);

		const r = await api<{ id: string }>(event, '/v1/livestock-exits', { method: 'POST', body: exitBody(values), idempotencyKey: idemOf(fd) });
		if (!r.ok) return apiInvalid(r, values, EXIT_ERROR_KEYS);
		redirect(303, `/exits/${r.data.id}?ok=exit`);
	}
};
