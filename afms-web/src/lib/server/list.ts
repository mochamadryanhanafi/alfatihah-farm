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
