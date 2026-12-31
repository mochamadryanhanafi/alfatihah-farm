import { fail } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { Actions } from './$types';

/** Halaman publik (01 §5.22). Jawabannya tidak pernah menyebut apakah email terdaftar. */
export const actions: Actions = {
	default: async (event) => {
		const email = String((await event.request.formData()).get('email') ?? '').trim();
		const r = await api(event, '/v1/auth/forgot-password', { method: 'POST', body: { email }, auth: false, farm: false });
		if (r.ok) return { sent: true };
		return fail(r.error.status || 503, { email, error: r.error.fields[0]?.message, message: r.error.fields.length ? undefined : r.error.message });
	}
};
