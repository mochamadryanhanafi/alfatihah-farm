import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { pick, jakartaToday, TASK_ERROR_FIELDS, TASK_FIELDS, taskFormBody, validateTask } from '#lib/tim/forms';
import { loadTaskLookups } from '#lib/tim/lookups.server';
import { FORBIDDEN_MESSAGE, requireView } from '#lib/tim/load';
import { invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { Task } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await requireView(event.parent, 'task.manage');
	// Membuat tugas = pengelola tim (kontrak 06 §5.6); API tetap penegak akhir.
	if (!can(permissions, 'employee.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	const lookups = await loadTaskLookups(event);
	const values = Object.fromEntries(TASK_FIELDS.map((f) => [f, ''])) as Record<string, string>;
	values.source = 'template';
	values.date = jakartaToday();
	return { values: { ...values, assistant_employee_ids: '' }, idem: crypto.randomUUID(), ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = pick(fd, TASK_FIELDS);
		const assistants = fd.getAll('assistant_employee_ids').map(String).filter(Boolean);
		values.assistant_employee_ids = assistants.join(',');
		const errors = validateTask(values, assistants);
		if (Object.keys(errors).length) return invalid(values, errors);
		const r = await write<Task>(event, {
			path: '/v1/tasks',
			method: 'POST',
			body: taskFormBody(values, assistants),
			known: TASK_ERROR_FIELDS,
			values,
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		redirect(303, `/tasks/${r.data.id}?dibuat=1`);
	}
};
