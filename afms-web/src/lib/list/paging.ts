// Helper paging/saringan murni (tanpa server): boleh diimpor dari komponen maupun dari lib/server.

/** Jumlah saringan aktif (tanpa kursor/urutan/pencarian) untuk lencana tombol Filter di HP. */
export function activeFilterCount(query: Record<string, string>, ignore: readonly string[] = ['cursor', 'sort', 'q']): number {
	return Object.keys(query).filter((k) => !ignore.includes(k)).length;
}

/** Bentuk minimal URL: menerima `URL` maupun `page.url` ($app/state, searchParams read-only). */
export interface UrlLike {
	pathname: string;
	searchParams: { toString(): string };
}

/** URL halaman berikutnya: query sekarang + kursor baru. */
export function nextHref(url: UrlLike, cursor: string): string {
	const u = new URLSearchParams(url.searchParams.toString());
	u.set('cursor', cursor);
	return `${url.pathname}?${u}`;
}

/** URL tanpa kursor (kembali ke halaman pertama). */
export function firstHref(url: UrlLike): string {
	const u = new URLSearchParams(url.searchParams.toString());
	u.delete('cursor');
	const s = u.toString();
	return s ? `${url.pathname}?${s}` : url.pathname;
}
