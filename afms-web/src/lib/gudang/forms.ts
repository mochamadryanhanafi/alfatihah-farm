// Helper murni formulir aksi tulis Pemotongan & Gudang. Pesan galat persis dari kontrak
// afms-api/docs/endpoints/04-pemotongan-gudang.md §5.4–§5.19 dan 07-web-admin.md §6.12.
import type { ApiError } from '#lib/types';

export type FieldErrors = Record<string, string>;

/** Hasil galat form action: semua galat field sekaligus + pesan umum. */
export interface FormFail {
	message: string;
	fields: { field: string; message: string }[];
	values?: Record<string, string>;
}

export const MSG = {
	weights: 'Bobot hidup dan bobot karkas wajib diisi, lebih dari 0.',
	carcassOverLive: 'Bobot karkas tidak boleh melebihi bobot hidup.',
	feeNegative: 'Jasa potong per ekor tidak boleh negatif.',
	note500: 'Catatan maksimal 500 karakter.',
	product: 'Produk wajib dipilih.',
	receivedOn: 'Tanggal terima wajib diisi.',
	receivedOnRange: 'Tanggal terima tidak boleh sebelum tanggal potong atau melewati hari ini.',
	receivedOnFuture: 'Tanggal terima tidak boleh melewati hari ini.',
	pickCarcass: 'Pilih minimal satu karkas untuk diterima.',
	mode: 'Pencatatan stok tidak dikenal.',
	qtyRequired: 'Jumlah wajib diisi.',
	qtyMin: 'Jumlah harus lebih dari 0.',
	weightRequired: 'Berat wajib diisi.',
	weightMin: 'Berat harus lebih dari 0.',
	expiresRange: 'Kedaluwarsa tidak boleh sebelum tanggal terima.',
	hppNegative: 'HPP per kg tidak boleh negatif.',
	toLocation: 'Lokasi tujuan wajib dipilih.',
	direction: 'Arah penyesuaian tidak dikenal.',
	adjustAmount: 'Isi selisih jumlah atau berat yang disesuaikan.',
	dateRequired: 'Tanggal wajib diisi.',
	dateFuture: 'Tanggal tidak boleh melewati hari ini.',
	reasonRequired: 'Catatan / alasan penyesuaian wajib diisi.',
	processedOn: 'Tanggal proses wajib diisi.',
	processedOnRange: 'Tanggal proses tidak boleh sebelum tanggal terima atau melewati hari ini.',
	inputMin: 'Berat yang diproses harus lebih dari 0 kg.',
	inputTooLarge: 'Berat diproses melebihi stok.',
	outputsRequired: 'Isi minimal satu produk hasil beserta beratnya.',
	kind: 'Jenis label wajib dipilih.',
	pickItem: 'Pilih minimal satu item.',
	maxLabels: 'Maksimal 300 label per cetak.',
	copies: 'Salinan harus 1–5.',
	reprintReason: 'Alasan cetak ulang wajib diisi.',
	reprintReasonLen: 'Alasan cetak ulang 5–300 karakter.'
} as const;

const ISO = /^\d{4}-\d{2}-\d{2}$/;
export const isIsoDate = (s: string): boolean => ISO.test(s.trim());

/** Hari ini (YYYY-MM-DD) di Asia/Jakarta. */
export function jakartaToday(now: Date = new Date()): string {
	const p = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
	return p; // en-CA → YYYY-MM-DD
}

/** Tambah hari pada tanggal ISO (kalender, tanpa zona). */
export function addDaysIso(iso: string, days: number): string {
	const [y, m, d] = iso.split('-').map(Number);
	const dt = new Date(Date.UTC(y, m - 1, d + days));
	return dt.toISOString().slice(0, 10);
}

/** "21,9" / "21.9" / "21" kg → gram bulat; `null` bila bukan angka sah (maks. 3 desimal). */
export function parseKgToGrams(text: string): number | null {
	const t = text.trim().replace(/\s*kg$/i, '').replace(',', '.');
	if (!/^\d+(\.\d{1,3})?$/.test(t)) return null;
	const g = Math.round(Number(t) * 1000);
	return Number.isSafeInteger(g) ? g : null;
}

/** Gram → teks isian kg ("21,9"); tanpa sufiks. */
export function gramsToKgInput(g: number | null | undefined): string {
	if (g === null || g === undefined) return '';
	return String(g / 1000).replace('.', ',');
}

/** Jumlah desimal positif maksimal 2 desimal ("6", "1,5") → string API ("1.5"); `null` bila tidak sah. */
export function parseQty(text: string): string | null {
	const t = text.trim().replace(',', '.');
	if (!/^\d+(\.\d{1,2})?$/.test(t)) return null;
	return String(Number(t));
}

/** Rupiah bulat ≥ 0 ("90000", "Rp 90.000"); `null` bila bukan bilangan bulat. */
export function parseRupiah(text: string): number | null {
	const t = text.replace(/^\s*Rp\s*/i, '').replace(/[\s.]/g, '');
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

const blank = (s: string) => s.trim() === '';

// ---- Isi / ubah bobot potong (AFMS-404) ----
export interface WeightInput {
	live_kg: string;
	carcass_kg: string;
}
export function validateWeights(v: WeightInput): { errors: FieldErrors; live?: number; carcass?: number } {
	const errors: FieldErrors = {};
	const live = parseKgToGrams(v.live_kg);
	const carcass = parseKgToGrams(v.carcass_kg);
	if (live === null || live <= 0) errors.live_weight_g = MSG.weights;
	if (carcass === null || carcass <= 0) errors.carcass_weight_g = MSG.weights;
	else if (live !== null && live > 0 && carcass > live) errors.carcass_weight_g = MSG.carcassOverLive;
	return { errors, live: live ?? undefined, carcass: carcass ?? undefined };
}

// ---- Selesaikan / batalkan batch ----
export function validateComplete(v: { fee?: string; note: string }): { errors: FieldErrors; fee: number | null } {
	const errors: FieldErrors = {};
	let fee: number | null = null;
	if (v.fee !== undefined && !blank(v.fee)) {
		const n = parseRupiah(v.fee);
		if (n === null) errors.service_fee_per_head_amount = MSG.feeNegative;
		else fee = n;
	}
	if (v.note.trim().length > 500) errors.note = MSG.note500;
	return { errors, fee };
}

// ---- Terima ke Cold Storage (AFMS-409) ----
export interface ReceiveInput {
	product_type_id: string;
	received_on: string;
	recording_mode: string;
	note: string;
	carcass_ids: string[];
}
export function validateReceive(v: ReceiveInput, slaughterDate: string, today: string): FieldErrors {
	const e: FieldErrors = {};
	if (blank(v.product_type_id)) e.product_type_id = MSG.product;
	if (!isIsoDate(v.received_on)) e.received_on = MSG.receivedOn;
	else if (v.received_on < slaughterDate || v.received_on > today) e.received_on = MSG.receivedOnRange;
	if (v.recording_mode !== 'per_carcass' && v.recording_mode !== 'combined') e.recording_mode = MSG.mode;
	if (v.note.trim().length > 500) e.note = MSG.note500;
	if (v.carcass_ids.length === 0) e.carcass_ids = MSG.pickCarcass;
	return e;
}

// ---- Penerimaan manual (AFMS-410) ----
export interface ManualInput {
	product_type_id: string;
	qty: string;
	weight_kg: string;
	received_on: string;
	expires_on: string;
	location_id: string;
	cost_per_kg: string;
	note: string;
}
export function validateManual(v: ManualInput, today: string): FieldErrors {
	const e: FieldErrors = {};
	if (blank(v.product_type_id)) e.product_type_id = MSG.product;
	if (blank(v.qty)) e.qty = MSG.qtyRequired;
	else {
		const q = parseQty(v.qty);
		if (q === null || Number(q) <= 0) e.qty = MSG.qtyMin;
	}
	if (blank(v.weight_kg)) e.weight_g = MSG.weightRequired;
	else {
		const g = parseKgToGrams(v.weight_kg);
		if (g === null || g <= 0) e.weight_g = MSG.weightMin;
	}
	if (!isIsoDate(v.received_on)) e.received_on = MSG.receivedOn;
	else if (v.received_on > today) e.received_on = MSG.receivedOnFuture;
	if (!blank(v.expires_on)) {
		if (!isIsoDate(v.expires_on) || (isIsoDate(v.received_on) && v.expires_on < v.received_on)) e.expires_on = MSG.expiresRange;
	}
	if (!blank(v.cost_per_kg) && parseRupiah(v.cost_per_kg) === null) e.cost_per_kg_price = MSG.hppNegative;
	if (v.note.trim().length > 500) e.note = MSG.note500;
	return e;
}

// ---- Pindah / Tempatkan ----
export function validateMove(v: { to_location_id: string; note: string }): FieldErrors {
	const e: FieldErrors = {};
	if (blank(v.to_location_id)) e.to_location_id = MSG.toLocation;
	if (v.note.trim().length > 500) e.note = MSG.note500;
	return e;
}

// ---- Penyesuaian stok ----
export interface AdjustInput {
	direction: string;
	qty_delta: string;
	weight_kg: string;
	date: string;
	reason: string;
}
export function validateAdjust(v: AdjustInput, today: string): { errors: FieldErrors; qty: string; grams: number } {
	const e: FieldErrors = {};
	if (v.direction !== 'increase' && v.direction !== 'decrease') e.direction = MSG.direction;
	const q = blank(v.qty_delta) ? '0' : parseQty(v.qty_delta);
	const g = blank(v.weight_kg) ? 0 : parseKgToGrams(v.weight_kg);
	if (q === null) e.qty_delta = MSG.qtyMin;
	if (g === null) e.weight_delta_g = MSG.weightMin;
	if (q !== null && g !== null && Number(q) <= 0 && g <= 0) e.weight_delta_g = MSG.adjustAmount;
	if (!isIsoDate(v.date)) e.date = MSG.dateRequired;
	else if (v.date > today) e.date = MSG.dateFuture;
	const r = v.reason.trim();
	if (r.length === 0) e.reason = MSG.reasonRequired;
	else if (r.length > 500) e.reason = MSG.note500;
	return { errors: e, qty: q ?? '0', grams: g ?? 0 };
}

// ---- Proses produk (AFMS-413) ----
export interface OutputRow {
	product_type_id: string;
	qty: string;
	weight_kg: string;
	location_id: string;
}
export const MAX_OUTPUTS = 20;

export function emptyOutput(): OutputRow {
	return { product_type_id: '', qty: '', weight_kg: '', location_id: '' };
}
const rowEmpty = (r: OutputRow) => blank(r.product_type_id) && blank(r.qty) && blank(r.weight_kg);

/** Baris yang kosong seluruhnya tidak dikirim (kontrak §5.19). */
export function filledOutputs(rows: OutputRow[]): { index: number; row: OutputRow }[] {
	return rows.map((row, index) => ({ index, row })).filter((x) => !rowEmpty(x.row));
}

export interface ProcessInput {
	processed_on: string;
	input_kg: string;
	note: string;
	outputs: OutputRow[];
}
export function validateProcess(v: ProcessInput, receivedOn: string, stockWeightG: number, today: string): { errors: FieldErrors; inputG: number | null } {
	const e: FieldErrors = {};
	if (!isIsoDate(v.processed_on)) e.processed_on = MSG.processedOn;
	else if (v.processed_on < receivedOn || v.processed_on > today) e.processed_on = MSG.processedOnRange;
	const inputG = parseKgToGrams(v.input_kg);
	if (inputG === null || inputG <= 0) e.input_weight_g = MSG.inputMin;
	else if (inputG > stockWeightG) e.input_weight_g = MSG.inputTooLarge;
	if (v.note.trim().length > 500) e.note = MSG.note500;
	const filled = filledOutputs(v.outputs);
	if (filled.length === 0) e.outputs = MSG.outputsRequired;
	let sum = 0;
	for (const { index, row } of filled) {
		if (blank(row.product_type_id)) e[`outputs.${index}.product_type_id`] = MSG.product;
		if (blank(row.qty)) e[`outputs.${index}.qty`] = MSG.qtyRequired;
		else {
			const q = parseQty(row.qty);
			if (q === null || Number(q) <= 0) e[`outputs.${index}.qty`] = MSG.qtyMin;
		}
		const g = parseKgToGrams(row.weight_kg);
		if (g === null || g <= 0) e[`outputs.${index}.weight_g`] = MSG.outputsRequired;
		else sum += g;
	}
	if (!e.outputs && !e.input_weight_g && inputG !== null && sum > inputG) {
		e.outputs = `Total hasil melebihi berat bahan (${gramsToKgInput(inputG)} kg). Kurangi berat hasil.`;
	}
	return { errors: e, inputG };
}

// ---- Cetak label (AFMS web §6.12) ----
export function validateLabel(v: { ids: string[]; copies: string; reason: string }): { errors: FieldErrors; copies: number } {
	const e: FieldErrors = {};
	if (v.ids.length === 0) e.ids = MSG.pickItem;
	else if (v.ids.length > 300) e.ids = MSG.maxLabels;
	const c = blank(v.copies) ? 1 : Number(v.copies);
	if (!Number.isInteger(c) || c < 1 || c > 5) e.copies = MSG.copies;
	const r = v.reason.trim();
	if (r.length > 0 && (r.length < 5 || r.length > 300)) e.reason = MSG.reprintReasonLen;
	return { errors: e, copies: Number.isInteger(c) ? c : 1 };
}

// ---- Galat API ----
/** Petakan galat API → banner + galat per field. `error.fields` ditampilkan apa adanya. */
export function mapApiError(err: ApiError, known?: readonly string[]): FormFail {
	const fields: { field: string; message: string }[] = [];
	const extra: string[] = [];
	for (const f of err.fields) {
		// `ids.3` → field `ids`; selainnya persis.
		const key = f.field.startsWith('ids.') ? 'ids' : f.field.startsWith('livestock_ids.') ? 'livestock_ids' : f.field;
		if (!known || known.includes(key) || key.startsWith('outputs')) {
			const same = fields.find((x) => x.field === key);
			if (same) same.message += ` ${f.message}`;
			else fields.push({ field: key, message: f.message });
		}
		else extra.push(f.message);
	}
	let message = err.message;
	if (err.status === 501) message = 'Aksi ini belum tersedia di server. Data belum disimpan.';
	else if (extra.length) message = `${err.message} ${extra.join(' ')}`;
	return { message, fields };
}

/** Peringatan API (`warnings[]`) → teks pesan (apa adanya). */
export function warningMessages(warnings: unknown[] | undefined): string[] {
	if (!warnings) return [];
	const out: string[] = [];
	for (const w of warnings) {
		const m = (w as { message?: unknown })?.message;
		if (typeof m === 'string' && m) out.push(m);
	}
	return out;
}

