import { bucketLabel } from '#lib/format/index';
import { KPI_LABEL } from './labels';
import type { Kpi, Tone } from './types';

/**
 * Nada skor. Kontrak: ambang ada di server (`score_tone`) dan dipakai bila ada; hanya bila field itu tak
 * dikirim dipakai ambang DESIGN.md §7.4 (hijau ≥ 80, kuning ≥ 60, merah di bawahnya).
 */
export function scoreTone(score: number, serverTone?: Tone): Tone {
	if (serverTone) return serverTone;
	return score >= 80 ? 'success' : score >= 60 ? 'warning' : 'danger';
}

/** "2026-11" → "Nov 2026". */
export const monthLabel = (m: string): string => bucketLabel(m);

/** Kalimat dasar KPI disusun dari `key` + `basis_*` (kontrak §5.8). */
export function kpiBasis(k: Kpi): string {
	const a = k.basis_numerator;
	const b = k.basis_denominator;
	switch (k.key) {
		case 'task_completion':
			return `${a} dari ${b} tugas selesai`;
		case 'punctuality':
			return `${a} dari ${b} tugas selesai tepat waktu`;
		case 'shift_attendance':
			return `${a} dari ${b} shift dihadiri`;
		default:
			return `${a} dari ${b}`;
	}
}

export const kpiLabel = (key: string): string => KPI_LABEL[key] ?? key;

/** Parameter `scope` tugas: lingkup diri → server memakai `mine`; selain itu `all`. Kita tidak menebak — hanya meneruskan pilihan. */
export function taskHref(base: string, params: Record<string, string | undefined>): string {
	const u = new URLSearchParams();
	for (const [k, v] of Object.entries(params)) if (v) u.set(k, v);
	const s = u.toString();
	return s ? `${base}?${s}` : base;
}

/** Peta pesan galat validasi per field dari ApiError.fields. */
export function fieldErrors(fields: { field: string; message: string }[]): Record<string, string> {
	const out: Record<string, string> = {};
	for (const f of fields) if (!(f.field in out)) out[f.field] = f.message;
	return out;
}

type UrlLike = { pathname: string; searchParams: { toString(): string } };

/** URL halaman berikutnya (kursor baru). Menerima `page.url` yang bertipe baca-saja. */
export function cursorHref(url: UrlLike, cursor: string): string {
	const u = new URLSearchParams(url.searchParams.toString());
	u.set('cursor', cursor);
	return `${url.pathname}?${u}`;
}

/** URL tanpa kursor (halaman pertama). */
export function firstPageHref(url: UrlLike): string {
	const u = new URLSearchParams(url.searchParams.toString());
	u.delete('cursor');
	const s = u.toString();
	return s ? `${url.pathname}?${s}` : url.pathname;
}
