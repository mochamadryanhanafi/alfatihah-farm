// Pembantu sisi server untuk halaman Pengaturan (izin, pemuatan data dengan jalur data contoh, pemetaan galat API).
import { error, fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiOptions, type ApiResult } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import type { ApiError } from '#lib/types';
import { FALLBACK_NOT_IMPLEMENTED } from './labels';
import type { Errors, Values } from './validate';

type Ev = Parameters<typeof api>[0];

export const FORBIDDEN_MESSAGE = 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 bila tanpa izin lihat; kembalikan izin farm aktif. */
export async function requirePermission(parent: () => Promise<{ permissions: string[] }>, permission: string): Promise<string[]> {
	const { permissions } = await parent();
	if (!can(permissions, permission)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return permissions;
}

export interface Loaded<T> {
	data: T | null;
	sample: boolean;
	loadError: string | null;
	page?: { next_cursor?: string | null; has_more?: boolean; total?: number };
	summary?: Record<string, number>;
}

/** GET ke API. 501 → data contoh (`sample: true`). 403/404 → error halaman. Galat lain → `loadError` (tidak disamarkan). */
export async function loadApi<T>(event: Ev, path: string, sampleFn: () => T, query?: ApiOptions['query']): Promise<Loaded<T>> {
	const r = await api<T>(event, path, { query });
	return fromResult(r, sampleFn);
}

export function fromResult<T>(r: ApiResult<T>, sampleFn: () => T): Loaded<T> {
	if (r.ok) return { data: r.data, sample: false, loadError: null, page: r.page as Loaded<T>['page'], summary: r.summary as Loaded<T>['summary'] };
	if (isNotImplemented(r)) return { data: sampleFn(), sample: true, loadError: null };
	if (r.error.status === 403) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	if (r.error.status === 404) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	return { data: null, sample: false, loadError: r.error.message };
}

/** Alias nama field API → nama input form (mis. gram → kg). */
const FIELD_ALIAS: Record<string, string> = { 'operations.max_weight_g': 'operations.max_weight_kg' };

export interface FormFailure {
	formError?: string;
	errors: Errors;
}

/** Galat API → banner + galat per field (pesan persis dari server). */
export function mapApiError(err: ApiError, knownFields?: readonly string[]): FormFailure {
	if (err.status === 501) return { formError: FALLBACK_NOT_IMPLEMENTED, errors: {} };
	const errors: Errors = {};
	for (const f of err.fields) {
		const key = FIELD_ALIAS[f.field] ?? f.field;
		if (!(key in errors)) errors[key] = f.message;
	}
	// Field yang tak punya input di form → tetap terbaca di banner.
	const orphan = knownFields ? Object.entries(errors).filter(([k]) => !knownFields.includes(k)).map(([, m]) => m) : [];
	const formError = [err.message, ...orphan].filter((m, i, a) => m && a.indexOf(m) === i).join(' ');
	return { formError, errors };
}

/** Galat API pada aksi tulis → `fail()` (status jaringan 0 → 503). */
export function failApi(err: ApiError, values: Values, knownFields?: readonly string[]) {
	const status = err.status >= 400 && err.status <= 599 ? err.status : 503;
	return failForm(status, mapApiError(err, knownFields), values);
}

/** Hasil `fail()` seragam untuk server action: nilai isian dikembalikan agar form tak kosong kembali. */
export function failForm(status: number, f: FormFailure, values: Values) {
	// Kata sandi tidak pernah dikembalikan ke browser.
	const safe = { ...values };
	for (const k of Object.keys(safe)) if (k.startsWith('password')) delete safe[k];
	return fail(status, { formError: f.formError ?? null, errors: f.errors, values: safe });
}
