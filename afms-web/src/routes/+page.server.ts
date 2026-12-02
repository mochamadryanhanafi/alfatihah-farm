import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { hasSession } from '#lib/server/session';

// "/" → Dashboard bila sudah masuk, selain itu Login.
export const load: PageServerLoad = ({ cookies }) => {
	redirect(303, hasSession(cookies) ? '/dashboard' : '/login');
};
