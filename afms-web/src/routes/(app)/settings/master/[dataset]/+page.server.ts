import { fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { parseListFormat, startExport } from '#lib/impor/export.server';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery } from '#lib/server/list';
import { paginateSample } from '#lib/server/sample';
import { loadDataset } from '#lib/pengaturan/dataset.server';
import { failApi, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { canWriteDataset } from '#lib/pengaturan/master';
import { sampleRecords } from '#lib/pengaturan/sample';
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
	let sample = catalogSample;
	let loadError: string | null = null;
	if (r.ok) {
		rows = r.data;
		page = (r.page ?? {}) as typeof page;
		summary = (r.summary ?? {}) as typeof summary;
	} else if (isNotImplemented(r)) {
		sample = true;
		const all = sampleRecords(dataset.key, permissions);
		const sorted = [...all].sort((a, b) => {
			if (query.sort === 'code') return String(a.code ?? '').localeCompare(String(b.code ?? ''));
			if (query.sort === '-updated_at') return String(b.updated_at ?? '').localeCompare(String(a.updated_at ?? ''));
			return a.name.localeCompare(b.name, 'id');
		});
		const p = paginateSample(sorted, {
			q: query.q,
			haystack: (x) => `${x.code ?? ''} ${x.name}`,
			filter: (x) => (query.is_active === undefined || String(x.is_active) === query.is_active) && dataset.filters.every((f) => !query[f] || String(x[f]) === query[f]),
			cursor: query.cursor
		});
		rows = p.items;
		page = p.page;
		summary = { active_count: all.filter((x) => x.is_active).length, inactive_count: all.filter((x) => !x.is_active).length };
	} else loadError = fromResult(r, () => [] as DatasetRecord[]).loadError;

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
