import { redirect } from '@sveltejs/kit';
import { uploadPhoto } from '#lib/dokumen/foto.server';
import { EMPLOYEE_ERROR_FIELDS, EMPLOYEE_FIELDS, employeeBody, pick, validateEmployee } from '#lib/tim/forms';
import { loadPlacementLookups } from '#lib/tim/lookups.server';
import { requireView } from '#lib/tim/load';
import { invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Employee } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	await requireView(event.parent, 'employee.manage');
	const lookups = await loadPlacementLookups(event);
	const values = Object.fromEntries(EMPLOYEE_FIELDS.map((f) => [f, ''])) as Record<string, string>;
	values.status = 'active';
	return { values, idem: crypto.randomUUID(), ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = pick(fd, EMPLOYEE_FIELDS);
		const errors = validateEmployee(values, true);
		if (Object.keys(errors).length) return invalid(values, errors);
		// Foto ABK (employee_photo) diunggah lebih dulu; id-nya dikirim sebagai photo_upload_id (kontrak 06 §5.5).
		const body = employeeBody(values, { create: true });
		const up = await uploadPhoto(event, fd, 'photo', 'employee_photo');
		if (up.kind === 'error') return invalid(values, { photo_upload_id: up.message });
		if (up.kind === 'ok') body.photo_upload_id = up.id;
		const r = await write<Employee>(event, {
			path: '/v1/employees',
			method: 'POST',
			body,
			known: EMPLOYEE_ERROR_FIELDS,
			values,
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		redirect(303, `/employees/${r.data.id}?dibuat=1`);
	}
};
