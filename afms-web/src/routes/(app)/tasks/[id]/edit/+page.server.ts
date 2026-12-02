import { error, redirect } from '@sveltejs/kit';
import { pick, TASK_ERROR_FIELDS, TASK_FIELDS, taskFormBody, validateTask } from '#lib/tim/forms';
import { loadTaskLookups } from '#lib/tim/lookups.server';
import { can } from '#lib/auth/can';
import { FORBIDDEN_MESSAGE, loadOne, requireView } from '#lib/tim/load';
import { UUID, invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Task } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await requireView(event.parent, 'task.manage');
	// Ubah tugas = pengelola tim (kontrak 06 §5.6).
	if (!can(permissions, 'employee.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	const id = event.params.id;
	const r = await loadOne<Task>(event, `/v1/tasks/${id}`, {}, () => null);
	const t = r.item;
	if (!t) error(404, r.loadError ?? 'Data tidak ditemukan.', { code: 'not_found' });
	// Ubah hanya bila server mengizinkan `edit` (status + syarat pelaku). Tidak 403 di sini agar banner galat server tetap terbaca.
	const locked = !t.allowed_actions?.includes('edit');
	const lookups = await loadTaskLookups(event);
	const assistants = (t.assignees ?? []).filter((a) => a.role !== 'primary').map((a) => a.employee_id);
	const values: Record<string, string> = {
		source: t.source ?? 'custom',
		template_id: t.template?.id ?? '',
		title: t.source === 'custom' ? t.title : '',
		category_id: t.category?.id ?? '',
		date: t.date,
		pic_employee_id: t.pic.id,
		assistant_employee_ids: assistants.join(','),
		pen_id: t.pen?.id ?? '',
		block_id: t.block?.id ?? '',
		notes: t.description ?? ''
	};
	return { id, number: t.number, version: t.version ?? 0, values, locked, ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, TASK_FIELDS);
		const assistants = fd.getAll('assistant_employee_ids').map(String).filter(Boolean);
		values.assistant_employee_ids = assistants.join(',');
		const errors = validateTask(values, assistants);
		if (Object.keys(errors).length) return invalid(values, errors);
		const r = await write<Task>(event, {
			path: `/v1/tasks/${id}`,
			method: 'PATCH',
			body: taskFormBody(values, assistants, Number(fd.get('version'))),
			known: TASK_ERROR_FIELDS,
			values
		});
		if (!r.ok) return r.failure;
		redirect(303, `/tasks/${id}?diubah=1`);
	}
};
