// Pemuat data bersama halaman Pemotongan & Gudang (hanya server). Pola: API dulu; 501 → data contoh; galat lain tidak disamarkan.
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isMissing, withoutActions, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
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
	/** true = data contoh (endpoint 501). */
	sample: boolean;
	loadError: string | null;
}

/** Daftar: GET ke API; 501 → `fallback()` (data contoh); galat lain → `loadError` (UI: EmptyState + Coba lagi). */
export async function loadList<T, S>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	fallback: () => SampleList<T, S>
): Promise<ListLoad<T, S>> {
	const r = await api<T[]>(event, path, { query });
	const dummy = await showDummy(event, r, query, path);
	if (r.ok && !dummy) return { rows: r.data, page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null };
	// 501, atau daftar asli kosong tanpa saringan → data dummy (bertanda di UI).
	if (r.ok || r.error.status === 501) {
		const s = fallback();
		return { rows: s.items.map(withoutActions), page: s.page, summary: s.summary, sample: true, loadError: null };
	}
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

/** Detail: 404/403 → halaman galat; 501 → data contoh (null = tidak ada → 404); galat lain → halaman galat. */
export async function loadDetail<T>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	fallback: () => T | null
): Promise<{ item: T; sample: boolean }> {
	const r = await api<T>(event, path, { query });
	if (r.ok) return { item: r.data, sample: false };
	if (r.error.status === 501 || isMissing(r)) {
		const item = fallback();
		if (!item) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		return { item: withoutActions(item), sample: true };
	}
	const status = r.error.status >= 400 && r.error.status < 600 ? r.error.status : 503;
	error(status, status === 403 ? FORBIDDEN : r.error.message, { code: r.error.code });
}
