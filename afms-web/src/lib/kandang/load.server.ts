// Pemuat data bersama untuk halaman modul Kandang & Stok (server saja).
// Hanya data asli dari API: daftar kosong → keadaan kosong, galat (termasuk 501) → galat. Data contoh tidak pernah
// ditampilkan; parameter `_sample*` tersisa hanya agar pemanggil lama tetap terkompilasi.
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api, type ApiResult } from '#lib/server/api';
import type { PageInfo } from '#lib/server/list';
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
	/** Selalu false: data contoh tidak lagi ditampilkan (sisa kompatibilitas UI). */
	sample: boolean;
	loadError: string | null;
}

/** Daftar: API → data asli (kosong = keadaan kosong); galat apa pun → `loadError` (tidak disamarkan). */
export async function loadList<T, S>(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	path: string,
	query: Record<string, string>,
	_sample?: () => ListPayload<T, S>
): Promise<ListResult<T, S>> {
	const r = await api<T[]>(event, path, { query });
	if (r.ok) return { rows: r.data ?? [], page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null };
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

export interface DetailResult<T> {
	item: T;
	sample: boolean;
}

/** Detail: API → data; 403/404 → error halaman; galat lain → error halaman dengan pesan API. */
export async function loadDetail<T>(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	path: string,
	_sample: (() => T | null) | undefined,
	notFoundMessage: string
): Promise<DetailResult<T>> {
	const r: ApiResult<T> = await api<T>(event, path);
	if (r.ok) return { item: r.data, sample: false };
	if (r.error.status === 404) error(404, notFoundMessage, { code: 'not_found' });
	if (r.error.status === 403) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
	error(r.error.status || 503, r.error.message, { code: r.error.code });
}

/** Pilihan saringan dari `/v1/lookups/{name}`. Tidak fatal: gagal → daftar kosong (saringan tetap bisa dipakai tanpa pilihan). */
export async function loadLookup(
	event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>,
	name: string,
	query: Record<string, string>,
	_sample?: () => Lookup[]
): Promise<Lookup[]> {
	const r = await api<Lookup[]>(event, `/v1/lookups/${name}`, { query: { limit: 100, ...query } });
	return r.ok ? r.data : [];
}
