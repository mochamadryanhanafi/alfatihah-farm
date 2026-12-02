// Saringan periode halaman keuangan. Nilai `period` mengikuti API-CONVENTIONS §5 / kontrak 06 §5.1.

export type FinancePeriod = 'all' | 'this_month' | 'last_month' | 'this_year' | 'custom';

/** Label chip dari kontrak 06 §5.1: Semua · Bulan Ini · Bulan Lalu · Tahun Ini · Pilih Tanggal. */
export const PERIOD_OPTIONS: { key: FinancePeriod; label: string }[] = [
	{ key: 'all', label: 'Semua' },
	{ key: 'this_month', label: 'Bulan Ini' },
	{ key: 'last_month', label: 'Bulan Lalu' },
	{ key: 'this_year', label: 'Tahun Ini' },
	{ key: 'custom', label: 'Pilih Tanggal' }
];

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export function isFinancePeriod(v: string | null | undefined): v is FinancePeriod {
	return PERIOD_OPTIONS.some((p) => p.key === v);
}

export interface ResolvedPeriod {
	period: FinancePeriod;
	from: string;
	to: string;
	/** `custom` tanpa rentang sah → kembali ke Bulan Ini (server akan menjawab 400). */
	invalid: boolean;
	/** Parameter yang diteruskan ke API. */
	query: Record<string, string>;
}

/** Baca `period`/`from`/`to` dari URL. Bawaan `this_month` (kontrak). */
export function resolvePeriod(url: URL, fallback: FinancePeriod = 'this_month'): ResolvedPeriod {
	const raw = url.searchParams.get('period');
	const from = url.searchParams.get('from') ?? '';
	const to = url.searchParams.get('to') ?? '';
	let period: FinancePeriod = isFinancePeriod(raw) ? raw : fallback;
	let invalid = false;
	if (period === 'custom') {
		if (!ISO.test(from) || !ISO.test(to) || from > to) {
			invalid = true;
			period = fallback;
		}
	}
	const query: Record<string, string> = { period };
	if (period === 'custom') {
		query.from = from;
		query.to = to;
	}
	return { period, from: period === 'custom' ? from : '', to: period === 'custom' ? to : '', invalid, query };
}

const pad = (n: number) => String(n).padStart(2, '0');

/** Rentang tanggal efektif (YYYY-MM-DD) untuk periode; `null` = tanpa batas. Untuk data contoh saja. */
export function periodBounds(period: FinancePeriod, today: string, from = '', to = ''): { from: string; to: string } | null {
	const [y, m] = today.split('-').map(Number);
	switch (period) {
		case 'all':
			return null;
		case 'this_month':
			return { from: `${y}-${pad(m)}-01`, to: `${y}-${pad(m)}-${pad(new Date(y, m, 0).getDate())}` };
		case 'last_month': {
			const py = m === 1 ? y - 1 : y;
			const pm = m === 1 ? 12 : m - 1;
			return { from: `${py}-${pad(pm)}-01`, to: `${py}-${pad(pm)}-${pad(new Date(py, pm, 0).getDate())}` };
		}
		case 'this_year':
			return { from: `${y}-01-01`, to: `${y}-12-31` };
		case 'custom':
			return { from, to };
	}
}

export function inPeriod(date: string, period: FinancePeriod, today: string, from = '', to = ''): boolean {
	const b = periodBounds(period, today, from, to);
	return !b || (date >= b.from && date <= b.to);
}

/** "1 Nov 2026 – 13 Nov 2026" dari dua tanggal; satu tanggal bila sama. */
export function rangeText(from: string, to: string, fmt: (d: string) => string): string {
	return from === to ? fmt(from) : `${fmt(from)} – ${fmt(to)}`;
}

/** Tanggal kalender Asia/Jakarta (YYYY-MM-DD). */
export function jakartaToday(now = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

export const INVALID_CUSTOM_MESSAGE =
	// TODO(design): teks galat rentang tanggal belum ada di DESIGN.md (sama dengan Dashboard).
	'Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan Bulan Ini.';
