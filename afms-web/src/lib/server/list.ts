import type { ApiResult } from './api';

/** Informasi paging kursor dari API (KONV §5): hanya maju (`next_cursor`). */
export interface PageInfo {
	next_cursor?: string | null;
	has_more?: boolean;
	total?: number;
}

/** 501 = endpoint belum diimplementasikan di API → modul boleh memakai data contoh (WAJIB ditandai di UI). */
export function isNotImplemented(r: ApiResult<unknown>): boolean {
	return !r.ok && r.error.status === 501;
}

/**
 * Daftar ASLI kosong pada halaman pertama tanpa saringan (hanya `sort` yang boleh ada) → modul boleh menampilkan
 * data dummy sebagai gantinya (WAJIB bertanda "Data dummy" di UI, aksi dinonaktifkan; tidak pernah ditulis ke API).
 * Ada saringan/kursor apa pun → tidak: "kosong karena saringan" tetap tampil sebagai empty state biasa.
 */
export function isEmptyUnfiltered(r: ApiResult<unknown>, query: Record<string, string>): boolean {
	return r.ok && Array.isArray(r.data) && r.data.length === 0 && !Object.keys(query).some((k) => k !== 'sort');
}

/** Detail 404: id mungkin milik data dummy (dibuka dari daftar dummy) → modul boleh mencarinya di data dummy. */
export function isMissing(r: ApiResult<unknown>): boolean {
	return !r.ok && r.error.status === 404;
}

/** Data dummy tidak boleh menawarkan aksi (id-nya tidak ada di API): kosongkan `allowed_actions` bila ada. */
export function withoutActions<T>(item: T): T {
	if (item && typeof item === 'object' && 'allowed_actions' in item) return { ...item, allowed_actions: [] };
	return item;
}

/** Ambil hanya parameter query yang diizinkan dari URL (jangan meneruskan query sembarang ke API). */
export function pickQuery(url: URL, allowed: readonly string[]): Record<string, string> {
	const out: Record<string, string> = {};
	for (const k of allowed) {
		const v = url.searchParams.get(k);
		if (v !== null && v !== '') out[k] = v;
	}
	return out;
}

// Helper paging dipindah ke lib/list/paging.ts agar komponen boleh mengimpornya (folder server tidak boleh).
export { activeFilterCount, firstHref, nextHref } from '#lib/list/paging';
export type { UrlLike } from '#lib/list/paging';
