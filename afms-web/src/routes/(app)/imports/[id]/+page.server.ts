import { error } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { isImportBusy } from '#lib/impor/helpers';
import type { ImportRecord, ImportRow } from '#lib/impor/types';
import { failApi, FORBIDDEN_MESSAGE, fromResult } from '#lib/pengaturan/guard.server';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'import.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	const id = encodeURIComponent(event.params.id);
	const query = pickQuery(event.url, ['status', 'cursor']);

	const r = await api<ImportRecord>(event, `/v1/imports/${id}`);
	if (!r.ok) {
		fromResult(r, () => null); // 403/404 → halaman galat
		return { imp: null as ImportRecord | null, rows: [] as ImportRow[], page: {} as { next_cursor?: string | null; has_more?: boolean; total?: number }, rowsError: null as string | null, loadError: r.error.message, query };
	}
	// Baris pratinjau baru ada setelah validasi selesai; selama `validating` cukup polling status.
	let rows: ImportRow[] = [];
	let page: { next_cursor?: string | null; has_more?: boolean; total?: number } = {};
	let rowsError: string | null = null;
	if (!isImportBusy(r.data.status) || r.data.status === 'committing') {
		const rr = await api<ImportRow[]>(event, `/v1/imports/${id}/rows`, { query: { ...query, limit: 100 } });
		if (rr.ok) {
			rows = rr.data;
			page = (rr.page ?? {}) as typeof page;
		} else rowsError = rr.error.message;
	}
	return { imp: r.data as ImportRecord | null, rows, page, rowsError, loadError: null as string | null, query };
};

export const actions: Actions = {
	/** Proses impor: semua baris valid ditulis dalam satu transaksi (atau tak ada sama sekali). */
	commit: async (event) => {
		const fd = await event.request.formData();
		const skip = fd.get('skip_invalid_rows') === 'on';
		const r = await api<ImportRecord>(event, `/v1/imports/${encodeURIComponent(event.params.id)}/commit`, { method: 'POST', body: { skip_invalid_rows: skip } });
		if (!r.ok) return failApi(r.error, {}, []);
		return { committing: true };
	},
	cancel: async (event) => {
		const r = await api<ImportRecord>(event, `/v1/imports/${encodeURIComponent(event.params.id)}/cancel`, { method: 'POST', body: {} });
		if (!r.ok) return failApi(r.error, {}, []);
		return { cancelled: true };
	}
};
