// Helper murni formulir Biaya (Input/Ubah). Pesan galat persis dari kontrak 06 §5.1 (POST /v1/expenses).
import type { ApiError } from '#lib/types';

export const COST_FIELDS = ['date', 'category_id', 'amount', 'description', 'eartag', 'partner_id'] as const;
export type CostField = (typeof COST_FIELDS)[number];
export type CostValues = Record<CostField, string>;
export type CostErrors = Partial<Record<CostField, string>>;

export const MAX_AMOUNT = 999_999_999_999;
export const MAX_DESCRIPTION = 200;

export const MSG = {
	date: 'Tanggal wajib diisi.',
	category: 'Kategori biaya wajib dipilih.',
	amount: 'Nominal wajib diisi dan lebih dari 0.',
	amountTooBig: 'Nominal terlalu besar.',
	description: 'Keterangan maksimal 200 karakter.'
} as const;

export function emptyCost(today: string): CostValues {
	return { date: today, category_id: '', amount: '', description: '', eartag: '', partner_id: '' };
}

/** Baca nominal rupiah bulat dari isian ("275000", "Rp 275.000"); `null` bila bukan bilangan bulat. */
export function parseAmount(text: string): number | null {
	const t = text.replace(/^\s*Rp\s*/i, '').replace(/[\s.]/g, '');
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

const ISO = /^\d{4}-\d{2}-\d{2}$/;

/** Semua galat sekaligus (validasi saat simpan). Objek kosong = lolos. */
export function validateCost(v: CostValues): CostErrors {
	const e: CostErrors = {};
	if (!ISO.test(v.date.trim())) e.date = MSG.date;
	if (!v.category_id.trim()) e.category_id = MSG.category;
	const amount = parseAmount(v.amount);
	if (amount === null || amount <= 0) e.amount = MSG.amount;
	else if (amount > MAX_AMOUNT) e.amount = MSG.amountTooBig;
	if (v.description.trim().length > MAX_DESCRIPTION) e.description = MSG.description;
	return e;
}

/** Badan POST/PATCH. Field opsional kosong → `null` (PATCH: mengosongkan; POST: sama dengan tidak diisi). */
export function costBody(v: CostValues): Record<string, unknown> {
	const nul = (s: string) => (s.trim() === '' ? null : s.trim());
	return {
		date: v.date.trim(),
		category_id: v.category_id.trim(),
		amount: parseAmount(v.amount),
		description: nul(v.description),
		eartag: nul(v.eartag),
		partner_id: nul(v.partner_id)
	};
}

export interface MappedError {
	banner: string;
	fields: CostErrors;
	/** Galat pada field yang tidak ada di formulir ini (mis. `pen_id`): tetap ditampilkan di banner. */
	extra: string[];
}

/** Petakan galat API ke banner + galat per field (KONV §6: kode HTTP + `error.code`). */
export function mapCostError(err: ApiError): MappedError {
	const fields: CostErrors = {};
	const extra: string[] = [];
	for (const f of err.fields) {
		if ((COST_FIELDS as readonly string[]).includes(f.field)) fields[f.field as CostField] ??= f.message;
		else extra.push(f.message);
	}
	let banner = err.message;
	if (err.status === 501) banner = 'Menyimpan biaya belum tersedia di server. Data belum disimpan.';
	return { banner, fields, extra };
}
