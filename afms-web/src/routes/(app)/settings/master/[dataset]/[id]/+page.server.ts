import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { loadDataset, loadRefOptions } from '#lib/pengaturan/dataset.server';
import { failApi, failForm, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { canWriteDataset, withoutEmptyCode } from '#lib/pengaturan/master';
import { sampleRecords } from '#lib/pengaturan/sample';
import type { DatasetRecord } from '#lib/pengaturan/types';
import { parseDatasetRecord, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'master.view');
	const { dataset, sample: catalogSample } = await loadDataset(event, event.params.dataset, permissions);
	const { id } = event.params;
	const r = await api<DatasetRecord>(event, `/v1/master-data/${encodeURIComponent(dataset.key)}/${encodeURIComponent(id)}`);
	const l = fromResult(r, () => sampleRecords(dataset.key, permissions).find((x) => x.id === id) ?? null);
	if (l.sample && !l.data) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	const sample = catalogSample || l.sample;
	return {
		dataset,
		record: l.data,
		sample,
		loadError: l.loadError,
		canWrite: canWriteDataset((p) => can(permissions, p), dataset) && Boolean(l.data?.allowed_actions.includes('edit')),
		refOptions: await loadRefOptions(event, dataset, sample, permissions)
	};
};

export const actions: Actions = {
	default: async (event) => {
		const { dataset: key, id } = event.params;
		const values = toValues(await event.request.formData());
		const { dataset: ds } = await loadDataset(event, key, ['*']);
		const { errors, body } = parseDatasetRecord(values, ds.fields);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, `/v1/master-data/${encodeURIComponent(key)}/${encodeURIComponent(id)}`, {
			method: 'PATCH',
			body: { version: Number(values.version), ...withoutEmptyCode(body) }
		});
		if (!r.ok) return failApi(r.error, values, ['name', 'code', ...ds.fields.map((f) => f.key)]);
		redirect(303, `/settings/master/${key}`);
	}
};
