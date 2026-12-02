import { error, redirect } from '@sveltejs/kit';
import { uploadPhoto } from '#lib/dokumen/foto.server';
import { EMPLOYEE_ERROR_FIELDS, EMPLOYEE_FIELDS, employeeBody, pick, validateEmployee } from '#lib/tim/forms';
import { loadPlacementLookups } from '#lib/tim/lookups.server';
import { loadOne, requireView } from '#lib/tim/load';
import { UUID, invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Employee } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	await requireView(event.parent, 'employee.manage');
	const id = event.params.id;
	const r = await loadOne<Employee>(event, `/v1/employees/${id}`, {}, () => null);
	const e = r.item;
	if (!e) error(404, r.loadError ?? 'Data tidak ditemukan.', { code: 'not_found' });
	const lookups = await loadPlacementLookups(event);
	const values: Record<string, string> = {
		name: e.name,
		phone: e.phone ?? '',
		position_id: e.position?.id ?? '',
		join_date: e.join_date ?? '',
		status: e.status,
		notes: e.notes ?? '',
		pen_id: '',
		block_id: '',
		shift: ''
	};
	return { id, name: e.name, version: e.version ?? 0, hasPhoto: Boolean(e.photo_url), values, ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, EMPLOYEE_FIELDS);
		const errors = validateEmployee(values, false);
		if (Object.keys(errors).length) return invalid(values, errors);
		// Foto: berkas baru → photo_upload_id = id unggahan; "Hapus foto" → null; selain itu tidak dikirim (foto tetap).
		const body = employeeBody(values, { create: false, version: Number(fd.get('version')) });
		const up = await uploadPhoto(event, fd, 'photo', 'employee_photo');
		if (up.kind === 'error') return invalid(values, { photo_upload_id: up.message });
		if (up.kind === 'ok') body.photo_upload_id = up.id;
		else if (fd.get('remove_photo') === '1') body.photo_upload_id = null;
		const r = await write<Employee>(event, {
			path: `/v1/employees/${id}`,
			method: 'PATCH',
			body,
			known: EMPLOYEE_ERROR_FIELDS,
			values
		});
		if (!r.ok) return r.failure;
		redirect(303, `/employees/${id}?diubah=1`);
	}
};
