// Pemuat data bersama untuk halaman modul Kandang & Stok (server saja).
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiResult } from '#lib/server/api';
import { isMissing, isNotImplemented, withoutActions, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import type { ListPayload, Lookup } from './types';

export const FORBIDDEN_MSG = 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 bila tanpa izin lihat (pesan = AFMS-014 seperti Dashboard). */
export function requirePermission(permissions: readonly string[], permission: string): void {
	if (!can(permissions, permission)) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
}

export interface ListResult<T, S> {
	rows: T[];
	page: PageInfo;
	summary: S | null;
	sample: boolean;
	loadError: string | null;
}

/** Daftar: API → data; 501 → data contoh (`sample: true`); galat lain → `loadError` (tidak disamarkan). */
export async function loadList<T, S>(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	path: string,
	query: Record<string, string>,
	sample: () => ListPayload<T, S>
): Promise<ListResult<T, S>> {
	const r = await api<T[]>(event, path, { query });
	const dummy = await showDummy(event, r, query, path);
	if (r.ok && !dummy) return { rows: r.data, page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null };
	// 501, atau daftar asli kosong tanpa saringan → data dummy (bertanda di UI).
	if (r.ok || isNotImplemented(r)) {
		const s = sample();
		return { rows: s.data.map(withoutActions), page: s.page, summary: s.summary ?? null, sample: true, loadError: null };
	}
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

export interface DetailResult<T> {
	item: T;
	sample: boolean;
}

/** Detail: API → data; 501 → contoh; 403/404 → error halaman; galat lain → error halaman dengan pesan API. */
export async function loadDetail<T>(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	path: string,
	sample: () => T | null,
	notFoundMessage: string
): Promise<DetailResult<T>> {
	const r: ApiResult<T> = await api<T>(event, path);
	if (r.ok) return { item: r.data, sample: false };
	if (isNotImplemented(r) || isMissing(r)) {
		const s = sample();
		if (!s) error(404, notFoundMessage, { code: 'not_found' });
		return { item: withoutActions(s), sample: true };
	}
	if (r.error.status === 404) error(404, notFoundMessage, { code: 'not_found' });
	if (r.error.status === 403) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
	error(r.error.status || 503, r.error.message, { code: r.error.code });
}

/** Pilihan saringan dari `/v1/lookups/{name}`. Tidak fatal: gagal/501 → contoh atau daftar kosong (saringan tetap bisa dipakai tanpa pilihan). */
export async function loadLookup(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	name: string,
	query: Record<string, string>,
	sample: () => Lookup[]
): Promise<Lookup[]> {
	const r = await api<Lookup[]>(event, `/v1/lookups/${name}`, { query: { limit: 100, ...query } });
	if (r.ok) return r.data;
	return isNotImplemented(r) ? sample() : [];
}
