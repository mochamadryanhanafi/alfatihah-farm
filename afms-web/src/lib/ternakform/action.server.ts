// Pembantu server action formulir tulis Ternak (hanya dipakai dari +page.server.ts).
import { error, fail, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { failStatus } from '#lib/kandang/formkit';
import { api, type ApiFail } from '#lib/server/api';
import { isChosenFile, uploadFile } from '#lib/impor/upload.server';
import type { Me } from '#lib/types';
import { mapError, type Errors } from './forms';

export interface FormFail {
	values: Record<string, string>;
	errors: Errors;
	banner: string;
	extra: string[];
	reload: boolean;
	/** Galat jaringan/server: pertahankan Idempotency-Key agar kirim ulang aman. */
	keep: boolean;
}

export const FORBIDDEN = 'Anda tidak memiliki akses. Aksi ini tidak termasuk hak akses akun Anda.';

/** Server action tidak punya `parent()`: baca izin farm aktif dari /v1/me. 403 bila tanpa izin. */
export async function farmAccess(event: RequestEvent, permission: string): Promise<{ permissions: string[]; employee: { id: string; name: string } | null }> {
	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	const farm = me.data.farms.find((f) => f.id === event.locals.farmId) ?? me.data.farms[0];
	if (!farm || !can(farm.permissions, permission)) error(403, FORBIDDEN, { code: 'forbidden' });
	return { permissions: farm.permissions, employee: farm.employee };
}

/** Validasi lokal gagal → 422 dengan semua galat sekaligus. */
export function invalid(values: Record<string, string>, errors: Errors, extra: string[] = []) {
	return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra, reload: false, keep: false } satisfies FormFail);
}

/** Galat API → `fail()`; pesan API apa adanya (banner + field). */
export function apiInvalid(r: ApiFail, values: Record<string, string>, known: readonly string[]) {
	const m = mapError(r.error, known);
	const s = failStatus(r.error);
	return fail(s, { values, errors: m.errors, banner: m.banner, extra: m.extra, reload: m.reload || r.error.code === 'state_conflict', keep: s === 503 || s >= 500 } satisfies FormFail);
}

/**
 * Unggah foto opsional (`photo`) ke POST /v1/uploads. Kontrak 02 Q-10: belum ada `purpose` khusus foto ternak/bukti kematian,
 * sementara `livestock_document`.
 */
export async function uploadOptional(event: RequestEvent, fd: FormData, field = 'photo'): Promise<{ id?: string; error?: string }> {
	const f = fd.get(field);
	if (!isChosenFile(f)) return {};
	// `UploadPurpose` di lib/impor hanya memuat tiga nilai; `livestock_document` dipakai sesuai kontrak 01 §3.12.
	const r = await uploadFile(event, f, 'livestock_document' as never);
	return r.ok ? { id: r.data.id } : { error: r.error.message };
}

export const idemOf = (fd: FormData): string | undefined => {
	const v = fd.get('idem');
	return typeof v === 'string' && v ? v : undefined;
};
