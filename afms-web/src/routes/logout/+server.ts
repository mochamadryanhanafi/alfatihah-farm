import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { api } from '#lib/server/api';
import { clearSession, hasSession } from '#lib/server/session';

// POST /logout — mencabut sesi di API (best-effort) lalu menghapus cookie. Hanya POST (cegah logout lewat tautan/gambar).
export const POST: RequestHandler = async (event) => {
	if (hasSession(event.cookies)) {
		await api(event, '/v1/auth/logout', { method: 'POST', farm: false });
	}
	clearSession(event.cookies);
	redirect(303, '/login');
};
