import { fail, redirect } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { clearSession, hasSession } from '#lib/server/session';
import type { Me } from '#lib/types';
import { sendCode } from '#lib/umum/emailCode.server';
import { mapApiFields, validateNewPassword } from '#lib/umum/profile';
import type { Actions, PageServerLoad } from './$types';

/** Login pertama dengan password buatan admin (01 §5.24). Server menolak semua halaman lain sampai ini selesai. */
export const load: PageServerLoad = async (event) => {
	if (!hasSession(event.cookies)) redirect(303, '/login');
	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) {
		if (me.error.status === 401) {
			clearSession(event.cookies);
			redirect(303, '/login');
		}
		return { name: null, email: null, loadError: me.error.message };
	}
	if (!me.data.must_change_password) redirect(303, '/beranda');
	return { name: me.data.name, email: me.data.email, loadError: null };
};

export const actions: Actions = {
	code: (event) => sendCode(event, 'first_login'),
	finish: async (event) => {
		const fd = await event.request.formData();
		const text = (k: string) => String(fd.get(k) ?? '');
		const errors = validateNewPassword({ next: text('new_password'), confirm: text('confirm'), code: text('email_code'), codeRequired: true });
		if (Object.keys(errors).length) return fail(422, { action: 'finish' as const, errors, banner: undefined });
		const r = await api(event, '/v1/me/first-login', { method: 'POST', body: { email_code: text('email_code'), new_password: text('new_password') }, farm: false });
		if (r.ok) redirect(303, '/beranda');
		if (r.error.status === 401) {
			clearSession(event.cookies);
			redirect(303, '/login');
		}
		const mapped = mapApiFields(r.error.fields);
		return fail(r.error.status || 503, { action: 'finish' as const, errors: mapped, banner: r.error.fields.length ? undefined : r.error.message });
	}
};
