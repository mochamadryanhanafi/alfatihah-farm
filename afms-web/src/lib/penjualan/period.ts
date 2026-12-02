// Chip periode modul Penjualan: all (bawaan) · this_month · last_month · this_year · custom (kontrak §5).
export type PeriodKey = 'all' | 'this_month' | 'last_month' | 'this_year' | 'custom';

export const PERIOD_OPTIONS: { key: PeriodKey; label: string }[] = [
	{ key: 'all', label: 'Semua' },
	{ key: 'this_month', label: 'Bulan Ini' },
	{ key: 'last_month', label: 'Bulan Lalu' },
	{ key: 'this_year', label: 'Tahun Ini' },
	{ key: 'custom', label: 'Rentang Tanggal' }
];

const KEYS = new Set<string>(PERIOD_OPTIONS.map((p) => p.key));
export const isPeriodKey = (v: string | null | undefined): v is PeriodKey => Boolean(v) && KEYS.has(v as string);

const pad = (n: number) => String(n).padStart(2, '0');

/** Tanggal kalender Asia/Jakarta (YYYY-MM-DD). */
export function jakartaToday(now: Date = new Date()): string {
	const p = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
	return p;
}

function lastDay(y: number, m: number): number {
	return new Date(Date.UTC(y, m, 0)).getUTCDate();
}

/**
 * Rentang tanggal untuk menyaring DATA CONTOH (server sungguhan menyaring sendiri).
 * `null` = tanpa batas (Semua). `custom` tanpa batas apa pun = tanpa batas.
 */
export function dateRange(period: PeriodKey, today: string, from?: string, to?: string): { from: string; to: string } | null {
	const [y, m] = today.split('-').map(Number);
	switch (period) {
		case 'this_month':
			return { from: `${y}-${pad(m)}-01`, to: `${y}-${pad(m)}-${pad(lastDay(y, m))}` };
		case 'last_month': {
			const py = m === 1 ? y - 1 : y;
			const pm = m === 1 ? 12 : m - 1;
			return { from: `${py}-${pad(pm)}-01`, to: `${py}-${pad(pm)}-${pad(lastDay(py, pm))}` };
		}
		case 'this_year':
			return { from: `${y}-01-01`, to: `${y}-12-31` };
		case 'custom':
			if (!from && !to) return null;
			return { from: from || '0000-01-01', to: to || '9999-12-31' };
		default:
			return null;
	}
}
