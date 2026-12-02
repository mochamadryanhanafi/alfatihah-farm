// Tautan paging kursor yang aman dipakai di klien (lib/server/list.ts hanya untuk server).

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
