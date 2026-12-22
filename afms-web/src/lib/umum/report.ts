// Helper murni laporan: format sel menurut tipe kolom, label periode, parsing query. Server tetap sumber kebenaran
// angka/total/warna (06 §5.10) — di sini hanya penyajian.
import { date, dateTime, percent, rupiah, weight } from '#lib/format/index';
import { jakartaDate, periodRange } from '#lib/dashboard/period';
import type { Cell, ColumnType, ReportColumn, ReportPeriod, ReportResult, Tone } from './types';

const BULAN = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agt', 'Sep', 'Okt', 'Nov', 'Des'];
const ISO = /^\d{4}-\d{2}-\d{2}$/;
const PERIODS: ReportPeriod[] = ['today', 'this_week', 'this_month', 'this_year', 'all', 'custom'];

export const isReportPeriod = (v: string | null | undefined): v is ReportPeriod => PERIODS.includes(v as ReportPeriod);

const NUMERIC: ColumnType[] = ['integer', 'number', 'percent', 'money', 'weight'];
export const isNumericType = (t: ColumnType): boolean => NUMERIC.includes(t);

/** Minus tipografis (DESIGN rinci 12: angka negatif memakai `−`). */
const minus = (s: string) => s.replace(/^-/, '−');

/** Format satu nilai menurut tipe kolom; `null` → string kosong (sel kosong). */
export function formatValue(value: Cell | undefined, type: ColumnType, column?: Pick<ReportColumn, 'options'>): string {
	if (value === null || value === undefined || value === '') return '';
	switch (type) {
		case 'date':
			return date(String(value));
		case 'datetime':
			return dateTime(String(value));
		case 'integer':
			return typeof value === 'number' ? minus(value.toLocaleString('id-ID')) : String(value);
		case 'number':
			return typeof value === 'number' ? minus(value.toLocaleString('id-ID', { maximumFractionDigits: 2 })) : String(value);
		case 'percent':
			return typeof value === 'number' ? minus(percent(value)) : String(value);
		case 'money':
			return typeof value === 'number' && Number.isSafeInteger(value) ? minus(rupiah(value)) : String(value);
		case 'weight':
			return typeof value === 'number' && Number.isSafeInteger(value) ? minus(weight(value)) : String(value);
		case 'boolean':
			return value === true ? 'Ya' : value === false ? 'Tidak' : String(value);
		case 'status': {
			const o = column?.options?.find((x) => x.value === value);
			return o ? o.label : String(value);
		}
		default:
			return String(value);
	}
}

/** Nada sel: `rows[].tones[key]` lebih dulu, lalu nada opsi untuk kolom status. Klien tidak menurunkan aturan sendiri. */
export function cellTone(col: ReportColumn, value: Cell | undefined, rowTones?: Record<string, Tone>): Tone | null {
	const t = rowTones?.[col.key];
	if (t) return t;
	if (col.type === 'status') return col.options?.find((o) => o.value === value)?.tone ?? null;
	return null;
}

/** "1–13 Nov 2026", "1 Jan–13 Nov 2026", "1 Nov 2025–13 Nov 2026"; satu hari → "13 Nov 2026". */
export function periodLabel(from: string | null | undefined, to: string | null | undefined): string {
	if (!from || !to || !ISO.test(from) || !ISO.test(to)) return 'Semua periode'; // TODO(design): teks periode "Semua" belum ada
	const [fy, fm, fd] = from.split('-').map(Number);
	const [ty, tm, td] = to.split('-').map(Number);
	if (from === to) return `${td} ${BULAN[tm - 1]} ${ty}`;
	if (fy === ty && fm === tm) return `${fd}–${td} ${BULAN[tm - 1]} ${ty}`;
	if (fy === ty) return `${fd} ${BULAN[fm - 1]}–${td} ${BULAN[tm - 1]} ${ty}`;
	return `${fd} ${BULAN[fm - 1]} ${fy}–${td} ${BULAN[tm - 1]} ${ty}`;
}

export interface ReportQuery {
	period: ReportPeriod;
	from: string | null;
	to: string | null;
	/** Saringan khusus laporan (nama = `filters[].key`); divalidasi API (parameter asing → 400). */
	filters: Record<string, string>;
	/** Rentang custom salah/tidak lengkap. */
	invalidRange: boolean;
}

const FILTER_KEY = /^[a-z][a-z0-9_]{0,40}$/;
const RESERVED = ['period', 'from', 'to', 'cursor', 'q'];

/**
 * Query halaman laporan. Isian tanggal (`from`/`to`) tanpa `period` dianggap `custom`. Rentang custom salah
 * (mulai > akhir, atau hanya satu terisi) → kembali ke Bulan Ini + `invalidRange`.
 */
export function parseReportQuery(url: URL, now: Date = new Date()): ReportQuery {
	const sp = url.searchParams;
	const rawPeriod = sp.get('period');
	const from = sp.get('from') || null;
	const to = sp.get('to') || null;
	let period: ReportPeriod = isReportPeriod(rawPeriod) ? rawPeriod : from || to ? 'custom' : 'this_month';
	let invalidRange = false;
	if (period === 'custom' && !periodRange('custom', jakartaDate(now), from, to)) {
		invalidRange = true;
		period = 'this_month';
	}
	const filters: Record<string, string> = {};
	for (const [k, v] of sp) {
		if (RESERVED.includes(k) || !FILTER_KEY.test(k) || v === '' || v.length > 100) continue;
		filters[k] = v;
	}
	return { period, from: period === 'custom' ? from : null, to: period === 'custom' ? to : null, filters, invalidRange };
}

/** Query string yang membawa periode (dipakai tautan antar halaman laporan). */
export function periodParams(q: { period: ReportPeriod; from?: string | null; to?: string | null }): URLSearchParams {
	const p = new URLSearchParams();
	p.set('period', q.period);
	if (q.period === 'custom' && q.from && q.to) {
		p.set('from', q.from);
		p.set('to', q.to);
	}
	return p;
}

/** Teks banner terpotong (rinci 12 AFMS-802). `shown` = jumlah baris yang dikirim server. */
export function truncatedText(shown: number, total: number): string {
	return `Menampilkan ${shown.toLocaleString('id-ID')} baris pertama dari ${total.toLocaleString('id-ID')} baris. Baris total mencakup seluruh data. Bagikan sebagai Excel atau CSV untuk data lengkap.`;
}

/** Teks kaki tabel. */
export function rowCountText(r: Pick<ReportResult, 'row_count' | 'total_row_count' | 'is_truncated'>): string {
	return r.is_truncated
		? `${r.row_count.toLocaleString('id-ID')} dari ${r.total_row_count.toLocaleString('id-ID')} baris ditampilkan`
		: `${r.row_count.toLocaleString('id-ID')} baris data`;
}

/**
 * Meniru server untuk DATA CONTOH: buang kolom/sel/total/KPI bertipe uang bila pengguna tak punya `finance.view`
 * (06 §5.10 butir 3). Dipakai hanya pada jalur data contoh; respons API asli sudah dipangkas server.
 */
export function pruneMoney(r: ReportResult): ReportResult {
	const keep = r.columns.map((c) => c.type !== 'money');
	const pick = <T>(arr: T[]) => arr.filter((_, i) => keep[i]);
	const keptKeys = new Set(r.columns.filter((c) => c.type !== 'money').map((c) => c.key));
	return {
		...r,
		kpis: r.kpis.filter((k) => k.type !== 'money'),
		columns: pick(r.columns),
		rows: r.rows.map((row) => ({
			cells: pick(row.cells),
			tones: row.tones ? Object.fromEntries(Object.entries(row.tones).filter(([k]) => keptKeys.has(k))) : row.tones
		})),
		totals: r.totals ? pick(r.totals) : r.totals
	};
}

/** Laporan Utama: id terpilih yang ada di katalog (yang tidak diizinkan otomatis hilang), urut sesuai `ids`. */
export function mainReports<T extends { id: string }>(catalog: readonly T[], ids: readonly string[]): T[] {
	const byId = new Map(catalog.map((r) => [r.id, r]));
	return ids.map((id) => byId.get(id)).filter((r): r is T => r !== undefined);
}
