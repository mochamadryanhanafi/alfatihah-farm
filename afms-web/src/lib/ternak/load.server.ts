// Pembantu pemuatan data sisi server untuk halaman modul Ternak (hanya diimpor dari +page.server.ts).
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiResult } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import type { LookupOption, PageInfo } from './types';

export const FORBIDDEN_MESSAGE =
	'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 di server bila izin lihat tidak ada (menyembunyikan menu saja tidak cukup). */
export function requirePermission(permissions: readonly string[], permission: string): void {
	if (!can(permissions, permission)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}

/** 403 dari API (izin dicabut / bukan farm ini) → halaman galat 403, bukan "gagal memuat". */
function rethrowForbidden(r: ApiResult<unknown>): void {
	if (!r.ok && r.error.status === 403) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}

export interface ListResult<T, S> {
	rows: T[];
	page: PageInfo;
	summary: S | null;
	/** true = API belum diimplementasikan (501) dan data berasal dari contoh. */
	sample: boolean;
	loadError: string | null;
}

/** Muat daftar. 501 → data contoh; galat lain tidak disamarkan (`loadError`). */
export async function loadList<T, S>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	sampleFn: () => { items: T[]; page: PageInfo; summary: S }
): Promise<ListResult<T, S>> {
	const r = await api<T[]>(event, path, { query });
	if (r.ok) return { rows: r.data ?? [], page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null };
	if (isNotImplemented(r)) {
		const s = sampleFn();
		return { rows: s.items, page: s.page, summary: s.summary, sample: true, loadError: null };
	}
	rethrowForbidden(r);
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

export interface DetailResult<T> {
	item: T;
	sample: boolean;
}

/** Muat satu catatan. 404 → error 404; 501 → contoh (null = tak ada contoh → 404). */
export async function loadDetail<T>(event: RequestEvent, path: string, sampleFn: () => T | null): Promise<DetailResult<T>> {
	const r = await api<T>(event, path);
	if (r.ok) return { item: r.data, sample: false };
	if (isNotImplemented(r)) {
		const s = sampleFn();
		if (s) return { item: s, sample: true };
		error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	}
	rethrowForbidden(r);
	if (r.error.status === 404) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	error(r.error.status >= 400 && r.error.status < 600 ? r.error.status : 500, r.error.message, { code: r.error.code });
}

/** Pilihan saringan dari lookup (`GET /v1/lookups/{name}`); gagal/izin tak ada → null (kontrol saringan tidak dirender). */
export async function loadLookup(event: RequestEvent, name: string): Promise<LookupOption[] | null> {
	const r = await api<LookupOption[]>(event, `/v1/lookups/${name}`, { query: { limit: 100 } });
	return r.ok && Array.isArray(r.data) ? r.data.map((o) => ({ id: o.id, label: o.label })) : null;
}
