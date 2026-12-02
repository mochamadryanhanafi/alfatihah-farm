import type { PeriodKey } from './types';

export const PERIODS: { key: PeriodKey; label: string }[] = [
	{ key: 'today', label: 'Hari Ini' },
	{ key: 'this_week', label: 'Minggu Ini' },
	{ key: 'this_month', label: 'Bulan Ini' },
	{ key: 'this_year', label: 'Tahun Ini' },
	{ key: 'custom', label: 'Custom' }
];

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export function isPeriodKey(v: string | null | undefined): v is PeriodKey {
	return PERIODS.some((p) => p.key === v);
}

/** Tanggal kalender Asia/Jakarta (YYYY-MM-DD) untuk sebuah instan. */
export function jakartaDate(now: Date): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

function parts(d: string): [number, number, number] {
	const [y, m, day] = d.split('-').map(Number);
	return [y, m, day];
}

const pad = (n: number) => String(n).padStart(2, '0');
const fmt = (y: number, m: number, d: number) => `${y}-${pad(m)}-${pad(d)}`;

function addDays(d: string, n: number): string {
	const [y, m, day] = parts(d);
	const t = new Date(Date.UTC(y, m - 1, day + n));
	return fmt(t.getUTCFullYear(), t.getUTCMonth() + 1, t.getUTCDate());
}

function daysInMonth(y: number, m: number): number {
	return new Date(Date.UTC(y, m, 0)).getUTCDate();
}

/**
 * Rentang tanggal untuk kartu periode (minggu mulai Senin). Hanya untuk tampilan/cadangan:
 * server adalah sumber kebenaran rentang (`meta.period`).
 * `custom` mengembalikan null bila from/to tidak valid atau from > to.
 */
export function periodRange(key: PeriodKey, today: string, from?: string | null, to?: string | null): { from: string; to: string } | null {
	const [y, m] = parts(today);
	switch (key) {
		case 'today':
			return { from: today, to: today };
		case 'this_week': {
			const [ty, tm, td] = parts(today);
			const dow = (new Date(Date.UTC(ty, tm - 1, td)).getUTCDay() + 6) % 7; // 0 = Senin
			const start = addDays(today, -dow);
			return { from: start, to: addDays(start, 6) };
		}
		case 'this_month':
			return { from: fmt(y, m, 1), to: fmt(y, m, daysInMonth(y, m)) };
		case 'this_year':
			return { from: fmt(y, 1, 1), to: fmt(y, 12, 31) };
		case 'custom':
			if (!from || !to || !ISO.test(from) || !ISO.test(to) || from > to) return null;
			return { from, to };
	}
}
