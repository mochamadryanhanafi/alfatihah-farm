import { json } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { parseNumbering, toValues } from '#lib/pengaturan/validate';
import type { RequestHandler } from './$types';

/**
 * Pratinjau "Contoh nomor berikutnya" (POST /v1/settings/numbering/preview): nilai yang sedang diketik,
 * tanpa efek tulis. Browser memanggil rute ini (BFF), bukan API langsung; izin ditegakkan oleh API (settings.view).
 */
export const POST: RequestHandler = async (event) => {
	const values = toValues(await event.request.formData());
	const { errors, body } = parseNumbering(values);
	if (Object.keys(errors).length) return json({ errors }, { status: 422 });
	const r = await api<{ examples: Record<string, string> }>(event, '/v1/settings/numbering/preview', { method: 'POST', body });
	if (r.ok) return json({ examples: r.data.examples });
	if (r.error.status === 501) return json({ unavailable: true }, { status: 501 });
	return json(
		{ error: r.error.message, errors: Object.fromEntries(r.error.fields.map((f) => [f.field, f.message])) },
		{ status: r.error.status >= 400 ? r.error.status : 503 }
	);
};
