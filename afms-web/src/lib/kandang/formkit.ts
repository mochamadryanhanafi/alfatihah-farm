// Helper murni formulir aksi tulis modul Kandang & Stok (tanpa jaringan, tanpa Svelte).
// Pesan galat mengikuti kontrak afms-api/docs/endpoints/03-kandang-stok.md; galat server ditampilkan apa adanya.
import type { ApiError } from '#lib/types';

export type FormErrors = Record<string, string>;

/** Bentuk hasil form action yang dibaca komponen (`form` di +page.svelte). */
export interface ActionResult {
	/** Nama aksi (`adjust`, `usage`, …) agar dialog yang tepat yang menampilkan galat. */
	action: string;
	values?: Record<string, string>;
	errors?: FormErrors;
	banner?: string;
	extra?: string[];
	/** Pesan sukses (banner). */
	ok?: string;
	/** Tawarkan "Muat ulang" (409 stale_version / state_conflict). */
	reload?: boolean;
}

export const ISO_DATE = /^\d{4}-\d{2}-\d{2}$/;

/** Tanggal hari ini zona Asia/Jakarta (YYYY-MM-DD). Hanya untuk nilai bawaan form dan batas "tidak di masa depan". */
export function jakartaToday(now: Date = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

/** Desimal dari isian ("2,5", "2.5", "10") → string kanonik ("2.5") atau `null` bila tidak sah / melebihi `maxDecimals`. */
export function parseDecimal(text: string, maxDecimals = 3): string | null {
	const t = text.trim().replace(',', '.');
	if (!/^\d+(\.\d+)?$/.test(t)) return null;
	const frac = t.split('.')[1] ?? '';
	if (frac.length > maxDecimals) return null;
	return t.replace(/^0+(?=\d)/, '');
}

export const isPositiveDecimal = (s: string | null): s is string => s !== null && Number(s) > 0;

/** Rupiah bulat dari isian ("6000", "Rp 6.000"); `null` bila bukan bilangan bulat aman. */
export function parseRupiah(text: string): number | null {
	const t = text.replace(/^\s*Rp\s*/i, '').replace(/[\s.]/g, '');
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

export interface Mapped {
	banner: string;
	errors: FormErrors;
	/** Galat field yang tidak punya kontrol di form ini: tetap tampil di banner. */
	extra: string[];
}

/**
 * Petakan galat API ke banner + galat per field (KONV §6). `known` memutuskan apakah nama field (setelah `rename`)
 * punya kontrol di form; yang tidak → `extra` (tetap terbaca). Pesan API dipakai apa adanya.
 */
export function mapApiFail(err: ApiError, known: (field: string) => boolean, rename: (field: string) => string = (f) => f): Mapped {
	const errors: FormErrors = {};
	const extra: string[] = [];
	for (const f of err.fields) {
		const name = rename(f.field);
		if (known(name)) errors[name] ??= f.message;
		else extra.push(f.message);
	}
	return { banner: err.message, errors, extra };
}

/** Status HTTP untuk `fail()`: galat jaringan (0) → 503. */
export const failStatus = (err: ApiError): number => (err.status === 0 ? 503 : err.status >= 400 && err.status < 600 ? err.status : 500);

/** Baca isian string dari FormData untuk nama yang diminta (kosong → ""). */
export function pick(fd: FormData, names: readonly string[]): Record<string, string> {
	return Object.fromEntries(names.map((n) => [n, String(fd.get(n) ?? '')]));
}

/** Alasan wajib 1–200 karakter setelah trim (hapus/penyesuaian/hapus pembelian). `null` = sah. */
export function validateReason(reason: string, max = 200): string | null {
	const t = reason.trim();
	if (t.length === 0) return 'Alasan wajib diisi.';
	if (t.length > max) return `Alasan maksimal ${max} karakter.`; // TODO(design): teks batas panjang belum ada di kontrak
	return null;
}
