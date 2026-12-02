// Tautan paging kursor (versi sisi-klien; `#lib/server/list` tidak boleh diimpor dari komponen).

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
