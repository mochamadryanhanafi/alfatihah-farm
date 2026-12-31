// Panggilan tulis ke API dari server action Tim Kandang. Galat server → `fail(...)` berisi banner (pesan API
// apa adanya) + galat per field; `Idempotency-Key` otomatis lewat api() (POST) atau kunci form (`idem`).
import { fail, type RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { FormResult } from './forms';
import { mapError } from './forms';

export type WriteOutcome<T> = { ok: true; data: T; status: number; extra?: Record<string, unknown> } | { ok: false; failure: ReturnType<typeof fail<FormResult>> };

export async function write<T>(
	event: RequestEvent,
	o: {
		path: string;
		method: 'POST' | 'PATCH' | 'PUT';
		body: unknown;
		known: readonly string[];
		values: Record<string, string>;
		action?: string;
		idem?: string;
	}
): Promise<WriteOutcome<T>> {
	const r = await api<T>(event, o.path, { method: o.method, body: o.body, idempotencyKey: o.idem || undefined });
	if (r.ok) return { ok: true, data: r.data, status: r.status, extra: r.extra };
	const m = mapError(r.error, o.known);
	const status = r.error.status === 0 ? 503 : r.error.status || 500;
	return { ok: false, failure: fail(status, { values: o.values, errors: m.errors, banner: m.banner, code: m.code, extra: m.extra, action: o.action }) };
}

/** Kegagalan validasi lokal (saat simpan): semua galat sekaligus. */
export function invalid(values: Record<string, string>, errors: Record<string, string>, action?: string) {
	return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[], action } satisfies FormResult);
}

/** Cek id path dari parameter rute (bukan dari form) agar tidak dapat dibelokkan ke jalur lain. */
export const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
