import { fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { parseListFormat, startExport } from '#lib/impor/export.server';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';
import { loadDataset } from '#lib/pengaturan/dataset.server';
import { failApi, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { canWriteDataset } from '#lib/pengaturan/master';
import type { DatasetRecord } from '#lib/pengaturan/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'master.view');
	const { dataset, sample: catalogSample } = await loadDataset(event, event.params.dataset, permissions);
	const query = pickQuery(event.url, ['q', 'is_active', 'sort', 'cursor', ...dataset.filters]);

	const r = await api<DatasetRecord[]>(event, `/v1/master-data/${encodeURIComponent(dataset.key)}`, { query });
	let rows: DatasetRecord[] = [];
	let page: { next_cursor?: string | null; has_more?: boolean; total?: number } = {};
	let summary: { active_count?: number; inactive_count?: number } = {};
	const sample = catalogSample;
	let loadError: string | null = null;
	if (r.ok) {
		rows = r.data ?? [];
		page = (r.page ?? {}) as typeof page;
		summary = (r.summary ?? {}) as typeof summary;
	} else loadError = fromResult(r).loadError;

	return {
		dataset,
		rows,
		page,
		summary,
		sample,
		loadError,
		query,
		filtered: Object.keys(query).some((k) => k !== 'cursor' && k !== 'sort'),
		canWrite: canWriteDataset((p) => can(permissions, p), dataset),
		canExport: can(permissions, 'export.run'),
		canImport: can(permissions, 'import.manage') && dataset.can_create && dataset.key !== 'farms'
	};
};

export const actions: Actions = {
	delete: async (event) => {
		const fd = await event.request.formData();
		const id = String(fd.get('id') ?? '');
		const r = await api(event, `/v1/master-data/${encodeURIComponent(event.params.dataset)}/${encodeURIComponent(id)}`, { method: 'DELETE' });
		if (!r.ok) return failApi(r.error, {}, []);
		return { deleted: true };
	},
	/** Export Excel/CSV: POST /v1/exports resource=master_data + dataset (07 §6.9). Izin export.run + master.view ditegakkan API. */
	export: async (event) => {
		const format = parseListFormat((await event.request.formData()).get('format'));
		if (!format) return fail(422, { exportError: 'Format tidak didukung untuk data ini.' });
		const { dataset } = await loadDataset(event, event.params.dataset, ['*']);
		const filters = pickQuery(event.url, ['q', 'is_active', ...dataset.filters]);
		return startExport(event, '/v1/exports', { resource: 'master_data', dataset: event.params.dataset, format, ...(Object.keys(filters).length ? { filters } : {}) });
	}
};
