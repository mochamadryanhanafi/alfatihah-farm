// Pemuat data bersama halaman Pemotongan & Gudang (hanya server). Pola: hanya data asli dari API; galat apa pun tidak
// disamarkan. Data contoh tidak pernah ditampilkan; parameter `_fallback` tersisa hanya agar pemanggil lama terkompilasi.
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import type { PageInfo } from '#lib/server/list';
import type { SampleList } from './sample';

const FORBIDDEN =
	'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 (pesan mengikuti AFMS-014) bila izin lihat tidak ada. */
export function requirePermission(permissions: readonly string[], permission: string): void {
	if (!can(permissions, permission)) error(403, FORBIDDEN, { code: 'forbidden' });
}

export interface ListLoad<T, S> {
	rows: T[];
	page: PageInfo;
	summary: S | null;
	/** Selalu false: data contoh tidak lagi ditampilkan (sisa kompatibilitas UI). */
	sample: boolean;
	loadError: string | null;
}

/** Daftar: GET ke API (kosong = keadaan kosong); galat apa pun → `loadError` (UI: EmptyState + Coba lagi). */
export async function loadList<T, S>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	_fallback?: () => SampleList<T, S>
): Promise<ListLoad<T, S>> {
	const r = await api<T[]>(event, path, { query });
	if (r.ok) return { rows: r.data ?? [], page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null };
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

/** Detail dari API: 404/403 → halaman galat; galat lain → halaman galat. */
export async function loadDetail<T>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	_fallback?: () => T | null
): Promise<{ item: T; sample: boolean }> {
	const r = await api<T>(event, path, { query });
	if (r.ok) return { item: r.data, sample: false };
	if (r.error.status === 404) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	const status = r.error.status >= 400 && r.error.status < 600 ? r.error.status : 503;
	error(status, status === 403 ? FORBIDDEN : r.error.message, { code: r.error.code });
}
