import { fail } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { Actions, PageServerLoad } from './$types';

/**
 * Halaman publik "Atur Kata Sandi" (07 §6.3.2): tujuan tautan undangan / atur ulang (`setup_url` = /atur-kata-sandi?token=…).
 * Token hanya dipakai di server (tidak di-log, tidak dikembalikan ke browser selain sebagai isian tersembunyi form).
 * `validate-invitation` dan `accept-invitation` bersifat publik dan tanpa Idempotency-Key (kontrak WA-6).
 */
const MIN = 'Password minimal 8 karakter.';

export const load: PageServerLoad = async (event) => {
	const token = event.url.searchParams.get('token') ?? '';
	if (!token) return { token: '', invalid: 'Undangan tidak valid atau sudah kedaluwarsa. Hubungi admin farm.', who: null as { name: string; email_masked: string; expires_at: string } | null };
	const r = await api<{ name: string; email_masked: string; expires_at: string }>(event, '/v1/auth/validate-invitation', { method: 'POST', body: { token }, auth: false, farm: false });
	if (!r.ok) return { token: '', invalid: r.error.message, who: null };
	return { token, invalid: null as string | null, who: r.data };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const token = String(fd.get('token') ?? '');
		const pw = String(fd.get('new_password') ?? '');
		const again = String(fd.get('new_password_confirmation') ?? '');
		const errors: Record<string, string> = {};
		if (pw.length < 8 || pw.length > 128) errors.new_password = MIN;
		else if (pw !== again) errors.new_password_confirmation = 'Ulangi password tidak sama.'; // TODO(design)
		if (Object.keys(errors).length) return fail(422, { errors, message: null as string | null });

		const r = await api(event, '/v1/auth/accept-invitation', { method: 'POST', body: { token, new_password: pw }, auth: false, farm: false });
		if (!r.ok) {
			const errs: Record<string, string> = {};
			for (const f of r.error.fields) {
				const key = f.field === 'new_password' ? 'new_password' : '';
				if (key && !errs[key]) errs[key] = f.message;
			}
			return fail(r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503, { errors: errs, message: Object.keys(errs).length ? null : r.error.message, expired: r.error.code === 'invitation_invalid' });
		}
		return { done: true };
	}
};
