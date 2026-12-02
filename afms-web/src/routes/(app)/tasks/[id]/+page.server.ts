import { taskActions } from '#lib/tim/actions';
import { loadOne, requireView } from '#lib/tim/load';
import { sampleTask } from '#lib/tim/sample';
import type { PageServerLoad } from './$types';
import type { Task } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { viewer } = await requireView(event.parent, 'task.view');
	const id = event.params.id;
	const r = await loadOne<Task>(event, `/v1/tasks/${id}`, {}, () => sampleTask(id, viewer));
	return { task: r.item, sample: r.sample, loadError: r.loadError };
};

export const actions = taskActions();
