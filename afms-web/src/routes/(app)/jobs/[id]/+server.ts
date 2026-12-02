import { json } from '@sveltejs/kit';
import type { Job } from '#lib/impor/types';
import { api } from '#lib/server/api';
import type { RequestHandler } from './$types';

/**
 * Status pekerjaan latar (GET /v1/jobs/{id}) untuk polling dari browser lewat BFF.
 * Pekerjaan milik pembuatnya saja (selain itu API menjawab 404). `result.url` ditandatangani ulang tiap pemanggilan.
 */
export const GET: RequestHandler = async (event) => {
	const r = await api<Job>(event, `/v1/jobs/${encodeURIComponent(event.params.id)}`);
	if (r.ok) return json({ job: r.data });
	return json({ error: r.error.message }, { status: r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503 });
};
