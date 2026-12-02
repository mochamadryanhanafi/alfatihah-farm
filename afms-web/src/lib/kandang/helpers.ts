// Helper murni modul Kandang & Stok (tanpa akses jaringan).
import { can } from '#lib/auth/can';
import type { Ref } from './types';

/**
 * Izin uang modul ini = `finance.view` ATAU `master.view` (kontrak 03 §2). Dipakai hanya untuk memutuskan
 * apakah kolom/blok 💰 boleh dirender; server sudah menghilangkan field-nya, jadi ini lapis kedua.
 */
export function canSeeMoney(permissions: readonly string[]): boolean {
	return can(permissions, 'finance.view') || can(permissions, 'master.view');
}

/** Desimal string API ("5.5", "420") → tampilan id-ID ("5,5", "420"). Hanya tampilan; tidak dipakai menghitung. */
export function qty(value: string | null | undefined): string {
	if (value === null || value === undefined || value === '') return '—';
	const n = Number(value);
	if (!Number.isFinite(n)) return value;
	return n.toLocaleString('id-ID', { maximumFractionDigits: 3 });
}

/** Jumlah bertanda untuk Kartu Stok: "+500" / "−12". */
export function signedQty(value: string): string {
	const n = Number(value);
	if (!Number.isFinite(n)) return value;
	if (n === 0) return '0';
	const t = Math.abs(n).toLocaleString('id-ID', { maximumFractionDigits: 3 });
	return n > 0 ? `+${t}` : `−${t}`;
}

/** Nada bar utilisasi: hijau; amber ≥ 75%; merah ≥ 90%. */
export function utilTone(pct: number): 'success' | 'warning' | 'danger' {
	if (pct >= 90) return 'danger';
	if (pct >= 75) return 'warning';
	return 'success';
}

/** Ref kandang + blok → "Kandang 2 / A1" (atau hanya kandang bila blok null). */
export function placeLabel(pen: Ref | null | undefined, block?: Ref | null): string {
	if (!pen) return '—';
	return block ? `${pen.name} / ${block.name}` : pen.name;
}

/** Selisih bertanda: −1, +1, 0 (tanda minus tipografis). */
export function signedInt(n: number): string {
	if (n === 0) return '0';
	return n > 0 ? `+${n}` : `−${Math.abs(n)}`;
}

export const nf = (n: number): string => n.toLocaleString('id-ID');

/** Rincian per jenis untuk kartu stat: "Rumput 54 · Konsentrat 33 · Silase 6" (nama apa adanya dari server). */
export function byItemText(rows: readonly { name: string; qty: string }[], max = 3): string {
	if (rows.length === 0) return '';
	const shown = rows.slice(0, max).map((r) => `${r.name} ${qty(r.qty)}`);
	return shown.join(' · ');
}

// ---------------------------------------------------------------------------------------------
// Tab periode (DESIGN §6.4/§6.5): Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini · Semua · Pilih Tanggal
export type KPeriod = 'today' | 'this_week' | 'this_month' | 'this_year' | 'all' | 'custom';

export const PERIOD_TABS: { key: KPeriod; label: string }[] = [
	{ key: 'today', label: 'Hari Ini' },
	{ key: 'this_week', label: 'Minggu Ini' },
	{ key: 'this_month', label: 'Bulan Ini' },
	{ key: 'this_year', label: 'Tahun Ini' },
	{ key: 'all', label: 'Semua' },
	{ key: 'custom', label: 'Pilih Tanggal' }
];

export const isKPeriod = (v: string | null | undefined): v is KPeriod => PERIOD_TABS.some((p) => p.key === v);
export const periodLabel = (k: KPeriod): string => PERIOD_TABS.find((p) => p.key === k)?.label ?? k;

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export interface PeriodState {
	key: KPeriod;
	from: string;
	to: string;
	/** Query yang diteruskan ke API. */
	query: Record<string, string>;
	/** `custom` dipilih tetapi rentang kosong/salah → pakai bawaan dan beri tahu. */
	invalid: boolean;
}

/** Baca `period/from/to` dari URL. `custom` tanpa rentang yang sah → kembali ke bawaan (server tetap penentu: from > to = 400). */
export function readPeriod(url: URL, fallback: KPeriod): PeriodState {
	const raw = url.searchParams.get('period');
	const from = url.searchParams.get('from') ?? '';
	const to = url.searchParams.get('to') ?? '';
	let key: KPeriod = isKPeriod(raw) ? raw : fallback;
	let invalid = false;
	if (key === 'custom') {
		const ok = ISO.test(from) && ISO.test(to) && from <= to;
		if (!ok) {
			invalid = Boolean(from || to);
			// Tanpa rentang: tab "Pilih Tanggal" tetap terbuka dengan data periode bawaan.
			return { key: 'custom', from, to, query: { period: fallback }, invalid };
		}
		return { key, from, to, query: { period: 'custom', from, to }, invalid };
	}
	return { key, from: '', to: '', query: { period: key }, invalid };
}

/** URL tab periode (mempertahankan saringan lain, membuang kursor). */
export function periodHref(url: URL, key: KPeriod, from = '', to = ''): string {
	const u = new URLSearchParams(url.searchParams);
	u.delete('cursor');
	u.set('period', key);
	if (key === 'custom') {
		if (from) u.set('from', from);
		if (to) u.set('to', to);
	} else {
		u.delete('from');
		u.delete('to');
	}
	return `${url.pathname}?${u}`;
}

// ---------------------------------------------------------------------------------------------
// Denah blok: kolom "Line N" per huruf awal nama blok (A1, A2 → Line A), baris = urutan angka.
// Blok yang namanya tidak berpola huruf+angka (mis. blok karantina "K1") masuk kolom tersendiri.
// TODO(design): penanda Kiri/Kanan pada denah tidak punya sumber data di kontrak; belum dirender.
export interface BlockLine<B> {
	key: string;
	title: string;
	blocks: B[];
}

export function groupBlocksIntoLines<B extends { name: string; is_quarantine?: boolean }>(blocks: readonly B[]): BlockLine<B>[] {
	const lines = new Map<string, B[]>();
	const other: B[] = [];
	for (const b of blocks) {
		const m = /^([A-Za-z]+)(\d+)$/.exec(b.name);
		if (!m || b.is_quarantine) other.push(b);
		else {
			const k = m[1].toUpperCase();
			const arr = lines.get(k) ?? [];
			arr.push(b);
			lines.set(k, arr);
		}
	}
	const num = (n: string) => Number(/\d+$/.exec(n)?.[0] ?? 0);
	const out: BlockLine<B>[] = [...lines.entries()]
		.sort(([a], [b]) => a.localeCompare(b))
		.map(([k, arr]) => ({ key: k, title: `Line ${k}`, blocks: [...arr].sort((x, y) => num(x.name) - num(y.name)) }));
	if (other.length) out.push({ key: '_other', title: other.every((b) => b.is_quarantine) ? 'Karantina' : 'Lainnya', blocks: other });
	return out;
}

/** Rentang tanggal bebas (Tanggal Mulai/Akhir) tanpa tab periode: hanya dikirim bila keduanya sah dan mulai ≤ akhir. */
export function readDateRange(url: URL): { from: string; to: string; query: Record<string, string>; invalid: boolean } {
	const from = url.searchParams.get('from') ?? '';
	const to = url.searchParams.get('to') ?? '';
	if (!from && !to) return { from, to, query: {}, invalid: false };
	const ok = ISO.test(from) && ISO.test(to) && from <= to;
	return { from, to, query: ok ? { period: 'custom', from, to } : {}, invalid: !ok };
}

/** URL halaman berikutnya (kursor baru) / halaman pertama — versi klien (lib/server/list.ts hanya untuk server). */
export function nextCursorHref(url: URL, cursor: string): string {
	const u = new URLSearchParams(url.searchParams);
	u.set('cursor', cursor);
	return `${url.pathname}?${u}`;
}
export function firstPageHref(url: URL): string {
	const u = new URLSearchParams(url.searchParams);
	u.delete('cursor');
	const s = u.toString();
	return s ? `${url.pathname}?${s}` : url.pathname;
}
