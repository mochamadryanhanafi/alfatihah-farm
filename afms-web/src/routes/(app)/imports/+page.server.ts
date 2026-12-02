import { error } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { importBody, validateImportForm } from '#lib/impor/helpers';
import type { ImportRecord, ImportTemplate } from '#lib/impor/types';
import { isChosenFile, uploadFile } from '#lib/impor/upload.server';
import { failApi, failForm, FORBIDDEN_MESSAGE, fromResult } from '#lib/pengaturan/guard.server';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';
import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

/** Impor Excel/CSV (07 §6.11). Izin `import.manage`; izin tulis domain per template ditegakkan API (katalog hanya memuat yang boleh diimpor). */
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'import.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	const query = pickQuery(event.url, ['resource', 'status', 'cursor']);
	const [tpl, hist] = await Promise.all([api<ImportTemplate[]>(event, '/v1/import-templates'), api<ImportRecord[]>(event, '/v1/imports', { query })]);
	const templates = tpl.ok ? tpl.data : [];
	const history = hist.ok ? hist.data : [];
	const loadError = !tpl.ok ? fromResult(tpl, () => []).loadError : !hist.ok ? fromResult(hist, () => []).loadError : null;
	const preselect = event.url.searchParams.get('template') ?? '';
	return {
		templates,
		history,
		page: (hist.ok ? (hist.page ?? {}) : {}) as { next_cursor?: string | null; has_more?: boolean; total?: number },
		loadError,
		query,
		filtered: Object.keys(query).some((k) => k !== 'cursor'),
		selected: templates.some((t) => t.key === preselect) ? preselect : ''
	};
};

export const actions: Actions = {
	/** Unggah berkas → POST /v1/imports (validasi, tanpa menulis data) → halaman pratinjau. */
	create: async (event) => {
		const fd = await event.request.formData();
		const templateKey = String(fd.get('template') ?? '');
		const file = fd.get('file');
		const chosen = isChosenFile(file) ? file : null;
		const values = { template: templateKey };

		const tpl = await api<ImportTemplate[]>(event, '/v1/import-templates');
		if (!tpl.ok) return failApi(tpl.error, values, ['template', 'file']);
		const errors = validateImportForm({ templateKey, fileName: chosen?.name ?? '', fileSize: chosen?.size ?? 0 }, tpl.data);
		if (Object.keys(errors).length || !chosen) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const template = tpl.data.find((t) => t.key === templateKey)!;

		// Unggah dulu (purpose=import_file). Penolakan API disampaikan apa adanya (mis. purpose belum diizinkan backend).
		const up = await uploadFile(event, chosen, 'import_file');
		if (!up.ok) return failApi(up.error, values, ['template', 'file']);

		const r = await api<ImportRecord>(event, '/v1/imports', { method: 'POST', body: importBody(template, up.data.id) });
		if (!r.ok) return failApi(r.error, values, ['template', 'file', 'dataset', 'upload_id', 'resource']);
		redirect(303, `/imports/${encodeURIComponent(r.data.id)}`);
	}
};
