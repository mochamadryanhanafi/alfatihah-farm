import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { hasSession, safeNext, setFarm, setTokens } from '#lib/server/session';
import type { LoginResult } from '#lib/types';

export const load: PageServerLoad = ({ cookies, url }) => {
	if (hasSession(cookies)) redirect(303, safeNext(url.searchParams.get('next')));
	return { next: safeNext(url.searchParams.get('next')) };
};

export const actions: Actions = {
	default: async (event) => {
		const form = await event.request.formData();
		const email = String(form.get('email') ?? '').trim();
		const password = String(form.get('password') ?? '');
		const remember = form.get('remember') === 'on';
		const next = safeNext(String(form.get('next') ?? ''));

		const r = await api<LoginResult>(event, '/v1/auth/login', {
			method: 'POST',
			body: { email, password },
			auth: false,
			farm: false
		});

		if (!r.ok) {
			const { error } = r;
			const fields: Record<string, string> = {};
			for (const f of error.fields) fields[f.field] ??= f.message;
			return fail(error.status === 0 ? 503 : error.status, {
				email,
				message: error.fields.length ? undefined : error.message, // pesan persis dari API
				code: error.code,
				retryAfter: error.retryAfter,
				fields
			});
		}

		setTokens(event.cookies, r.data, remember);
		// Farm awal: pilihan sebelumnya bila masih valid, selain itu farm pertama. Divalidasi lagi di layout (app).
		const previous = event.cookies.get('afms_farm');
		const farms = r.data.user.farms;
		setFarm(event.cookies, farms.find((f) => f.id === previous)?.id ?? farms[0]?.id ?? '');
		redirect(303, r.data.user.must_change_password ? '/verifikasi-akun' : next);
	}
};
