// Periode untuk daftar Ternak Masuk / Ternak Keluar / Kematian (API-CONVENTIONS §5: period, from, to).
// Rentang hanya untuk tampilan & data contoh; server tetap sumber kebenaran rentang (from > to → 400).

export type PeriodKey = 'today' | 'this_week' | 'this_month' | 'this_year' | 'all' | 'custom';

export const PERIOD_LABEL: Record<PeriodKey, string> = {
	today: 'Hari Ini',
	this_week: 'Minggu Ini',
	this_month: 'Bulan Ini',
	this_year: 'Tahun Ini',
	all: 'Semua',
	custom: 'Custom'
};

/** Chip periode per halaman (DESIGN.md §5.2, §5.6; kontrak 02 §5.25 untuk Kematian). */
export const INTAKE_PERIODS: PeriodKey[] = ['today', 'this_week', 'this_month', 'custom'];
export const EXIT_PERIODS: PeriodKey[] = ['today', 'this_week', 'this_month', 'this_year', 'all', 'custom'];
export const MORTALITY_PERIODS: PeriodKey[] = ['this_week', 'this_month', 'this_year', 'all', 'custom'];

const ISO = /^\d{4}-\d{2}-\d{2}$/;
const pad = (n: number) => String(n).padStart(2, '0');
const fmt = (y: number, m: number, d: number) => `${y}-${pad(m)}-${pad(d)}`;

/** Tanggal kalender Asia/Jakarta (YYYY-MM-DD). */
export function jakartaToday(now: Date = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

function parts(d: string): [number, number, number] {
	const [y, m, day] = d.split('-').map(Number);
	return [y, m, day];
}

function addDays(d: string, n: number): string {
	const [y, m, day] = parts(d);
	const t = new Date(Date.UTC(y, m - 1, day + n));
	return fmt(t.getUTCFullYear(), t.getUTCMonth() + 1, t.getUTCDate());
}

/** Rentang kalender (minggu mulai Senin). `all` → null; `custom` tak valid → null. */
export function periodRange(key: PeriodKey, today: string, from?: string | null, to?: string | null): { from: string; to: string } | null {
	const [y, m] = parts(today);
	switch (key) {
		case 'today':
			return { from: today, to: today };
		case 'this_week': {
			const [ty, tm, td] = parts(today);
			const dow = (new Date(Date.UTC(ty, tm - 1, td)).getUTCDay() + 6) % 7;
			const start = addDays(today, -dow);
			return { from: start, to: addDays(start, 6) };
		}
		case 'this_month':
			return { from: fmt(y, m, 1), to: fmt(y, m, new Date(Date.UTC(y, m, 0)).getUTCDate()) };
		case 'this_year':
			return { from: fmt(y, 1, 1), to: fmt(y, 12, 31) };
		case 'all':
			return null;
		case 'custom':
			if (!from || !to || !ISO.test(from) || !ISO.test(to) || from > to) return null;
			return { from, to };
	}
}

export interface ResolvedPeriod {
	key: PeriodKey;
	/** Rentang tampilan; null untuk `all`. */
	range: { from: string; to: string } | null;
	/** Parameter yang dikirim ke API. */
	query: Record<string, string>;
	/** Custom dengan rentang salah → kembali ke Bulan Ini dan beri tahu. */
	customInvalid: boolean;
}

/** Baca `period/from/to` dari URL. Bawaan `this_month`; kunci di luar daftar halaman → bawaan. */
export function resolvePeriod(url: URL, allowed: readonly PeriodKey[], today: string): ResolvedPeriod {
	const raw = url.searchParams.get('period');
	let key: PeriodKey = (allowed as readonly string[]).includes(raw ?? '') ? (raw as PeriodKey) : 'this_month';
	const fromQ = url.searchParams.get('from');
	const toQ = url.searchParams.get('to');
	let customInvalid = false;
	let range = periodRange(key, today, fromQ, toQ);
	if (key === 'custom' && !range) {
		// Tanpa rentang: isian tanggal terbuka dengan data Bulan Ini; rentang salah: beri tahu.
		customInvalid = Boolean(fromQ || toQ);
		if (customInvalid) {
			key = 'this_month';
			range = periodRange('this_month', today);
		}
	}
	if (key === 'custom' && !range) {
		// Custom tanpa rentang: tampilkan Bulan Ini sebagai isi awal isian tanggal.
		const m = periodRange('this_month', today)!;
		return { key, range: m, query: { period: 'custom', from: m.from, to: m.to }, customInvalid };
	}
	const query: Record<string, string> = { period: key };
	if (key === 'custom' && range) {
		query.from = range.from;
		query.to = range.to;
	}
	return { key, range, query, customInvalid };
}

/** Tautan chip periode; `custom` membawa rentang yang sedang tampil sebagai isian awal. */
export function periodHref(base: string, key: PeriodKey, range: { from: string; to: string } | null, today: string): string {
	if (key === 'custom') {
		const r = range ?? periodRange('this_month', today)!;
		return `${base}?period=custom&from=${r.from}&to=${r.to}`;
	}
	return `${base}?period=${key}`;
}

/** Tanggal (YYYY-MM-DD) berada di dalam rentang; rentang null = semua. */
export function inRange(date: string, range: { from: string; to: string } | null): boolean {
	return !range || (date >= range.from && date <= range.to);
}
