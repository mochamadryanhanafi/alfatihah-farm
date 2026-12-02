import { can } from '#lib/auth/can';
import { pickQuery } from '#lib/server/list';
import { taskActions } from '#lib/tim/actions';
import { loadList, requireView } from '#lib/tim/load';
import { sampleTasks } from '#lib/tim/sample';
import type { PageServerLoad } from './$types';
import type { Task, TaskSummary } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { viewer, permissions } = await requireView(event.parent, 'task.view');
	const query = pickQuery(event.url, ['scope', 'status_group', 'cursor']);
	const res = await loadList<Task, TaskSummary>(event, '/v1/tasks', query, () => sampleTasks(query, viewer));
	// Saringan aktif = selain bawaan (status_group=open dan scope bawaan server).
	const filtered = Boolean(query.scope || (query.status_group && query.status_group !== 'open'));
	// Membuat tugas: task.manage + pengelola tim (employee.manage) — kontrak 06 §5.6; API tetap penegak akhir.
	return { ...res, query, filtered, canManage: can(permissions, 'task.manage'), canCreate: can(permissions, 'task.manage') && can(permissions, 'employee.manage') };
};

// Aksi baris: hanya Mulai Kerjakan dan Selesai (tanpa foto/catatan). Aksi lain ada di halaman detail.
export const actions = taskActions(['start', 'complete']);
