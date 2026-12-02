import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { loadDataset, loadRefOptions } from '#lib/pengaturan/dataset.server';
import { failApi, failForm, FORBIDDEN_MESSAGE, requirePermission } from '#lib/pengaturan/guard.server';
import { canWriteDataset, withoutEmptyCode } from '#lib/pengaturan/master';
import { parseDatasetRecord, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'master.view');
	const { dataset, sample } = await loadDataset(event, event.params.dataset, permissions);
	if (!dataset.can_create || !canWriteDataset((p) => can(permissions, p), dataset)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return { dataset, sample, refOptions: await loadRefOptions(event, dataset, sample, permissions) };
};

export const actions: Actions = {
	default: async (event) => {
		const key = event.params.dataset;
		const values = toValues(await event.request.formData());
		// Skema field dari katalog server (bukan dari klien); izin sebenarnya ditegakkan API.
		const { dataset: ds } = await loadDataset(event, key, ['*']);
		const { errors, body } = parseDatasetRecord(values, ds.fields);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, `/v1/master-data/${encodeURIComponent(key)}`, { method: 'POST', body: withoutEmptyCode(body) });
		if (!r.ok) return failApi(r.error, values, ['name', 'code', ...ds.fields.map((f) => f.key)]);
		redirect(303, `/settings/master/${key}`);
	}
};
