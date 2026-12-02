// Pembantu paging/saringan sisi klien (salinan fungsi murni dari lib/server/list.ts, yang tidak boleh diimpor di browser).

/** Jumlah saringan aktif (tanpa kursor/urutan/pencarian) untuk lencana tombol Filter di HP. */
export function activeFilterCount(query: Record<string, string>, ignore: readonly string[] = ['cursor', 'sort', 'q']): number {
	return Object.keys(query).filter((k) => !ignore.includes(k)).length;
}

/** URL halaman berikutnya: query sekarang + kursor baru. */
export function nextHref(url: URL, cursor: string): string {
	const u = new URLSearchParams(url.searchParams);
	u.set('cursor', cursor);
	return `${url.pathname}?${u}`;
}

/** URL tanpa kursor (kembali ke halaman pertama). */
export function firstHref(url: URL): string {
	const u = new URLSearchParams(url.searchParams);
	u.delete('cursor');
	const s = u.toString();
	return s ? `${url.pathname}?${s}` : url.pathname;
}
