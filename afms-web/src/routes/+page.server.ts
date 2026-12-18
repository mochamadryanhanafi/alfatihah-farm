import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { hasSession } from '#lib/server/session';

// "/" → Beranda bila sudah masuk (Beranda Denah untuk Farm Manager; peran lain diteruskan ke Dashboard), selain itu Login.
export const load: PageServerLoad = ({ cookies }) => {
	redirect(303, hasSession(cookies) ? '/beranda' : '/login');
};
