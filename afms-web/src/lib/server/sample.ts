import type { PageInfo } from './list';

/**
 * Paging + pencarian sederhana atas DATA CONTOH (hanya dipakai saat API membalas 501), meniru bentuk
 * respons daftar API: { data, page: {next_cursor, has_more, total} }. Kursor = offset (string).
 */
export function paginateSample<T>(
	all: readonly T[],
	opts: {
		q?: string | null;
		/** Fungsi yang mengembalikan teks yang dicari untuk satu baris. */
		haystack?: (row: T) => string;
		/** Saringan tambahan (mis. status). */
		filter?: (row: T) => boolean;
		cursor?: string | null;
		size?: number;
	} = {}
): { items: T[]; page: PageInfo; filteredTotal: number } {
	const size = opts.size ?? 10;
	let rows = all.filter((r) => (opts.filter ? opts.filter(r) : true));
	const q = opts.q?.trim().toLowerCase();
	if (q && opts.haystack) rows = rows.filter((r) => opts.haystack!(r).toLowerCase().includes(q));
	const start = Math.max(0, Number.parseInt(opts.cursor ?? '0', 10) || 0);
	const items = rows.slice(start, start + size);
	const end = start + items.length;
	return {
		items,
		filteredTotal: rows.length,
		page: { total: rows.length, has_more: end < rows.length, next_cursor: end < rows.length ? String(end) : null }
	};
}
