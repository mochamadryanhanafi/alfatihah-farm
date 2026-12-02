// Pembantu server action (hanya dipakai dari +page.server.ts): memetakan galat API ke bentuk form.
import { error, fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiFail } from '#lib/server/api';
import type { Me } from '#lib/types';

export interface ActionFail {
	form: string;
	message: string;
	/** field → pesan persis dari API / dokumen. */
	fields: Record<string, string>;
	values: Record<string, string>;
}

/** Galat API → `fail()` (422 untuk validasi/server; pesan 501 dibuat jelas, tidak pura-pura berhasil). */
export function apiFail(form: string, r: ApiFail, values: Record<string, string>) {
	const e = r.error;
	const fields: Record<string, string> = {};
	for (const f of e.fields) if (!fields[f.field]) fields[f.field] = f.message;
	// TODO(design): teks 501 belum ada di DESIGN.md
	const message =
		e.status === 501 ? 'Aksi ini belum tersedia di server (endpoint belum diimplementasikan). Tidak ada perubahan yang disimpan.' : e.message;
	return fail(e.status === 501 ? 501 : e.status === 0 || e.status >= 500 ? 502 : 422, { form, message, fields, values } satisfies ActionFail);
}

/** Validasi lokal: kembalikan `fail` bila ada galat (semua galat sekaligus, saat simpan). */
export function validationFail(form: string, fields: Record<string, string>, values: Record<string, string>) {
	return fail(422, {
		form,
		message: 'Periksa kembali isian yang ditandai.',
		fields,
		values
	} satisfies ActionFail);
}

export function str(fd: FormData, key: string): string {
	const v = fd.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

/** Server action tidak punya `parent()`: baca izin farm aktif dari /v1/me, tolak 403 bila tanpa izin. */
export async function requirePermission(event: Parameters<typeof api>[0] & { locals: App.Locals }, permission: string): Promise<void> {
	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	const farm = me.data.farms.find((f) => f.id === event.locals.farmId) ?? me.data.farms[0];
	if (!farm || !can(farm.permissions, permission)) {
		error(403, 'Anda tidak memiliki akses. Aksi ini tidak termasuk hak akses akun Anda.', { code: 'forbidden' });
	}
}
