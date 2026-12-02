// Helper murni aksi tulis modul keuangan (mitra, klaim, settlement, adjustment, periode, void).
// Pesan galat persis dari kontrak 07 §5.1, §6.6, §6.14, §6.15. Validasi rinci lain ditegakkan API
// dan ditampilkan dari `error.fields`.
import type { ApiError } from '#lib/types';

export const REASON_REQUIRED = 'Alasan wajib diisi (minimal 5 karakter).';
export const REASON_TOO_LONG = 'Alasan maksimal 500 karakter.';

/** Alasan aksi pembatalan (07 §5.1): di-trim, 5–500 karakter. `null` = lolos. */
export function checkReason(raw: string): string | null {
	const t = raw.trim();
	if (t.length < 5) return REASON_REQUIRED;
	if (t.length > 500) return REASON_TOO_LONG;
	return null;
}

/** Bilangan bulat rupiah dari isian ("275000", "Rp 275.000", "-150.000"); `null` bila bukan bilangan bulat. */
export function parseSignedAmount(text: string): number | null {
	const t = text.replace(/^\s*(-?)\s*Rp\s*/i, '$1').replace(/[\s.]/g, '');
	if (!/^-?\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

/** Peta `field → pesan` dari galat API (pesan pertama per field menang). */
export function fieldMap(err: Pick<ApiError, 'fields'>): Record<string, string> {
	const out: Record<string, string> = {};
	for (const f of err.fields) out[f.field] ??= f.message;
	return out;
}

/** Kunci periode `YYYY-MM` dari bulan (1–12) dan tahun; `null` bila tak valid. */
export function periodKey(year: string, month: string): string | null {
	const y = Number(year);
	const m = Number(month);
	if (!/^\d{4}$/.test(year.trim()) || !Number.isInteger(m) || m < 1 || m > 12) return null;
	return `${y}-${String(m).padStart(2, '0')}`;
}

export const MONTH_NAMES = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];

/** `bank_account` dari tiga isian: semua kosong → `null`. */
export function bankAccountBody(bankName: string, accountNumber: string, accountHolder: string) {
	const b = bankName.trim();
	const n = accountNumber.trim();
	const h = accountHolder.trim();
	return !b && !n && !h ? null : { bank_name: b, account_number: n, account_holder: h };
}

/** Isian kosong → `null` (untuk PATCH berarti mengosongkan; untuk POST sama dengan tidak diisi). */
export const nullIfBlank = (s: string): string | null => (s.trim() === '' ? null : s.trim());

/** Batas rasio bagi hasil untuk label bantu; bilangan bulat ≥ 0 yang berjumlah 100 dicek API. */
export function ratioBody(first: string, second: string): { first: number; second: number } | null {
	const f = first.trim();
	const s = second.trim();
	if (!f && !s) return null;
	return { first: /^\d+$/.test(f) ? Number(f) : NaN, second: /^\d+$/.test(s) ? Number(s) : NaN };
}
