// Pembantu form action Pemotongan & Gudang (hanya server): kirim POST ke API, petakan galat, ambil lookup.
import { error, fail, type ActionFailure, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiOk } from '#lib/server/api';
import { mapApiError, validateLabel, warningMessages, type FieldErrors, type FormFail } from './forms';
import type { LabelResult, LookupItem } from './types';

/** Gagal validasi lokal (semua galat sekaligus) → 422 dengan pesan umum. */
export function validationFail(errors: FieldErrors, values?: Record<string, string>) {
	const body: FormFail = {
		message: 'Ada isian yang belum benar.',
		fields: Object.entries(errors).map(([field, message]) => ({ field, message })),
		values
	};
	return fail(422, body);
}

export function str(fd: FormData, key: string): string {
	return String(fd.get(key) ?? '').trim();
}

/** Nilai teks mentah (tanpa trim) untuk dikembalikan ke form saat gagal. */
export function rawValues(fd: FormData, keys: readonly string[]): Record<string, string> {
	return Object.fromEntries(keys.map((k) => [k, String(fd.get(k) ?? '')]));
}

export type PostResult<T> = { ok: true; res: ApiOk<T>; warnings: string[] } | { ok: false; failure: ActionFailure<FormFail> };

/** POST ke API (Idempotency-Key dari form bila ada). Galat → `fail()` siap dikembalikan (pesan API apa adanya). */
export async function post<T>(
	event: RequestEvent,
	path: string,
	body: unknown,
	idem: string,
	values?: Record<string, string>,
	known?: readonly string[]
): Promise<PostResult<T>> {
	const r = await api<T>(event, path, { method: 'POST', body, idempotencyKey: idem || undefined });
	if (r.ok) return { ok: true, res: r, warnings: warningMessages(r.warnings) };
	const mapped = mapApiError(r.error, known);
	const status = r.error.status === 0 ? 503 : r.error.status >= 400 && r.error.status < 600 ? r.error.status : 500;
	return { ok: false, failure: fail(status, { ...mapped, values } satisfies FormFail) };
}

/** Lookup (id, label, sublabel, disabled, meta): mengikuti kursor (maks. 100 per halaman, sampai 500 butir); galat/izin → daftar kosong. */
export async function lookup(event: RequestEvent, path: string, query: Record<string, string | number> = {}, max = 500): Promise<LookupItem[]> {
	const out: LookupItem[] = [];
	let cursor: string | undefined;
	for (let i = 0; i < 5 && out.length < max; i++) {
		const r = await api<LookupItem[]>(event, path, { query: { ...query, limit: 100, ...(cursor ? { cursor } : {}) } });
		if (!r.ok || !Array.isArray(r.data)) break;
		out.push(...r.data);
		const page = (r.page ?? {}) as { next_cursor?: string | null; has_more?: boolean };
		if (!page.has_more || !page.next_cursor) break;
		cursor = page.next_cursor;
	}
	return out;
}

const FORBIDDEN = 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';
/** Tolak 403 bila izin tulis tidak ada (action juga memanggil ini; API tetap penegak sebenarnya). */
export function requireManage(permissions: readonly string[], permission: string): void {
	if (!can(permissions, permission)) error(403, FORBIDDEN, { code: 'forbidden' });
}

/** Cetak label (POST /v1/labels). Mengembalikan `{ label }` (URL PDF bertanda tangan; jangan disimpan). */
export async function printLabelAction(event: RequestEvent, kind: 'carcass' | 'product_lot') {
	const fd = await event.request.formData();
	const ids = fd.getAll('ids').map((v) => String(v)).filter(Boolean);
	const values = { copies: String(fd.get('copies') ?? ''), reason: String(fd.get('reason') ?? '') };
	const { errors, copies } = validateLabel({ ids, ...values });
	if (Object.keys(errors).length) return validationFail(errors, values);
	const reason = values.reason.trim();
	const r = await post<LabelResult>(event, '/v1/labels', { kind, ids, copies, ...(reason ? { reason } : {}) }, str(fd, 'idem'), values, ['kind', 'ids', 'copies', 'reason']);
	if (!r.ok) return r.failure;
	return { label: r.res.data };
}
