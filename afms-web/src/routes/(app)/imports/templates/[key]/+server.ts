import { error, redirect } from '@sveltejs/kit';
import { isHttpUrl } from '#lib/impor/helpers';
import { api } from '#lib/server/api';
import type { RequestHandler } from './$types';

/** Unduh template impor: GET /v1/import-templates/{key} → URL bertanda tangan (≤ 5 menit) → alihkan. Izin ditegakkan API. */
export const GET: RequestHandler = async (event) => {
	const format = event.url.searchParams.get('format') === 'csv' ? 'csv' : 'xlsx';
	const r = await api<{ url: string }>(event, `/v1/import-templates/${encodeURIComponent(event.params.key)}`, { query: { format } });
	if (!r.ok) error(r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503, r.error.message, { code: r.error.code });
	if (!isHttpUrl(r.data.url)) error(502, 'Berkas template tidak dapat dibuka. Coba lagi.', { code: 'bad_gateway' }); // TODO(design)
	redirect(303, r.data.url, { external: true });
};
