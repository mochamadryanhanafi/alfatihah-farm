import { fail } from '@sveltejs/kit';
import type { Actions } from './$types';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { sendCode } from '#lib/umum/emailCode.server';
import { mapApiFields, validatePassword, validateProfile } from '#lib/umum/profile';
import type { Me } from '#lib/types';

// Halaman ini hanya butuh login (tanpa izin khusus); data profil datang dari layout `(app)` (`data.me`).

// TODO(design): teks "belum tersedia" belum ada di DESIGN.md; kontrak menyatakan PATCH /v1/me dan POST /v1/me/password
// terdaftar tetapi belum diimplementasikan (501). Jangan pura-pura berhasil.
const NOT_READY_PROFILE = 'Belum tersedia: endpoint ubah profil belum diimplementasikan di API, jadi perubahan belum tersimpan.';
const NOT_READY_PASSWORD = 'Belum tersedia: endpoint ganti password belum diimplementasikan di API, jadi password belum diganti.';

const text = (fd: FormData, k: string) => String(fd.get(k) ?? '');

export const actions: Actions = {
	profile: async (event) => {
		const fd = await event.request.formData();
		const input = { name: text(fd, 'name'), phone: text(fd, 'phone'), language: text(fd, 'language') };
		const errors = validateProfile(input);
		if (Object.keys(errors).length) return fail(422, { action: 'profile' as const, errors, banner: 'Ada isian yang belum benar.' });

		const version = Number.parseInt(text(fd, 'version'), 10);
		const body: Record<string, unknown> = { version: Number.isFinite(version) ? version : 0 };
		const name = input.name.trim();
		const phone = input.phone.trim();
		if (name !== text(fd, 'orig_name')) body.name = name;
		if (phone !== text(fd, 'orig_phone')) body.phone = phone === '' ? null : phone;
		if (input.language !== text(fd, 'orig_language')) body.language = input.language;
		if (Object.keys(body).length === 1) return { action: 'profile' as const, ok: 'Tidak ada perubahan untuk disimpan.' };

		const r = await api<Me>(event, '/v1/me', { method: 'PATCH', body, farm: false });
		if (r.ok) return { action: 'profile' as const, ok: 'Profil diperbarui.' };
		if (isNotImplemented(r)) return fail(501, { action: 'profile' as const, errors: {}, banner: NOT_READY_PROFILE });
		if (r.error.status === 422) {
			return fail(422, { action: 'profile' as const, errors: mapApiFields(r.error.fields), banner: r.error.message });
		}
		return fail(r.error.status || 500, { action: 'profile' as const, errors: {}, banner: r.error.message });
	},

	code: (event) => sendCode(event, 'change_password'),

	// Email diambil dari akun yang sedang masuk, bukan dari form, supaya tautan tidak bisa diminta untuk akun lain dari sini.
	forgot: async (event) => {
		const me = await api<Me>(event, '/v1/me', { farm: false });
		const r = me.ok ? await api(event, '/v1/auth/forgot-password', { method: 'POST', body: { email: me.data.email }, auth: false, farm: false }) : me;
		if (!r.ok) return fail(r.error.status || 503, { action: 'password' as const, errors: {}, banner: r.error.message });
		// TODO(design)
		return { action: 'password' as const, ok: 'Tautan untuk mengatur ulang password dikirim ke email Anda. Berlaku 30 menit. Belum masuk? Periksa folder spam.' };
	},

	password: async (event) => {
		const fd = await event.request.formData();
		const input = { current: text(fd, 'current_password'), next: text(fd, 'new_password'), confirm: text(fd, 'confirm'), code: text(fd, 'email_code'), codeRequired: fd.has('email_code') };
		const errors = validatePassword(input);
		if (Object.keys(errors).length) return fail(422, { action: 'password' as const, errors, banner: 'Ada isian yang belum benar.' });

		// Konfirmasi hanya divalidasi di aplikasi; tidak dikirim (01 §5.7).
		const r = await api<void>(event, '/v1/me/password', {
			method: 'POST',
			body: { current_password: input.current, new_password: input.next, ...(input.codeRequired ? { email_code: input.code } : {}) },
			farm: false
		});
		if (r.ok) return { action: 'password' as const, ok: 'Password berhasil diganti.' };
		if (isNotImplemented(r)) return fail(501, { action: 'password' as const, errors: {}, banner: NOT_READY_PASSWORD });
		if (r.error.status === 422) {
			return fail(422, { action: 'password' as const, errors: mapApiFields(r.error.fields), banner: r.error.message });
		}
		return fail(r.error.status || 500, { action: 'password' as const, errors: {}, banner: r.error.message });
	}
};
