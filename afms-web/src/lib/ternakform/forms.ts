// Helper murni formulir tulis modul Ternak (tanpa jaringan, tanpa Svelte).
// Kontrak: afms-api/docs/endpoints/02-ternak.md §5.4, §5.10, §5.13, §5.16, §5.23, §5.27. Pesan galat persis dari kontrak;
// pesan bertanda `TODO(design)` = teks baru yang tidak ada di kontrak/DESIGN.md.
import { ISO_DATE, parseDecimal, parseRupiah } from '#lib/kandang/formkit';
import type { ApiError } from '#lib/types';

export type Errors = Record<string, string>;

/** Butir pemilih (`GET /v1/lookups/{name}`) seperti yang diteruskan proxy ke browser. */
export interface LookupOpt {
	id: string;
	label: string;
	sublabel: string | null;
	disabled: boolean;
	meta?: Record<string, unknown>;
	last_weight_g?: number | null;
	pen_name?: string | null;
}

export const SEXES = ['male', 'female'] as const;
export const ORIGINS = ['purchase', 'born_on_farm', 'partner_consignment'] as const;
export const CONDITIONS = ['healthy', 'sick', 'weak', 'nursing', 'weaned', 'adapting'] as const;
/** Jenis keluar yang boleh dipilih di AFMS-115 (kontrak §3 `exit_category`). */
export const MANUAL_EXIT = ['grant', 'farm_transfer', 'other'] as const;
export const MANUAL_EXIT_LABEL: Record<string, string> = { grant: 'Hibah', farm_transfer: 'Pindah farm', other: 'Lainnya' };
export const STATUS_AFTER = ['active', 'quarantine'] as const;
export const STATUS_AFTER_LABEL: Record<string, string> = { active: 'Aktif', quarantine: 'Karantina' };

/** Maks. eartag per catatan kesehatan (kontrak §5.16: 1–50 butir). */
export const MAX_HEALTH_EARTAGS = 50;

export const trim = (v: FormDataEntryValue | null | undefined): string => (typeof v === 'string' ? v.trim() : '');

/** Baca isian string (terpangkas) untuk nama yang diminta; nama tak ada → "". */
export function readValues(fd: FormData, names: readonly string[]): Record<string, string> {
	return Object.fromEntries(names.map((n) => [n, trim(fd.get(n))]));
}

/** Kilogram dari isian ("38,5", "38.5") → gram bulat; `null` bila bukan angka tak negatif dengan ≤ 3 desimal. */
export function kgToGrams(text: string): number | null {
	const d = parseDecimal(text, 3);
	if (d === null) return null;
	const g = Math.round(Number(d) * 1000);
	return Number.isSafeInteger(g) ? g : null;
}

/** Tanggal hari ini sah/tidak: `YYYY-MM-DD` valid dan tidak melewati `today`. */
export const isFuture = (date: string, today: string): boolean => date > today;
const validDate = (d: string): boolean => ISO_DATE.test(d) && !Number.isNaN(Date.parse(d));

/** Pratinjau lokal estimasi kerugian: round(bobot_g × harga/kg / 1000) — rumus kontrak §5.27; nilai resmi dari server. */
export function lossPreview(weightG: number, pricePerKg: number): number {
	return Math.round((weightG * pricePerKg) / 1000);
}

/** Nama field API → nama kontrol form (`eartags.3` → `eartags`). */
export const normField = (f: string): string => f.replace(/\.\d+$/, '');

export interface Mapped {
	banner: string;
	errors: Errors;
	/** Galat field tanpa kontrol di form: tetap tampil di banner. */
	extra: string[];
	/** Tawarkan "Muat ulang" (409 stale_version / state_conflict). */
	reload: boolean;
}

/** Galat API → banner + galat per field. Pesan API dipakai apa adanya (KONV §6). */
export function mapError(err: ApiError, known: readonly string[]): Mapped {
	const errors: Errors = {};
	const extra: string[] = [];
	for (const f of err.fields) {
		const name = normField(f.field);
		if (known.includes(name)) errors[name] ??= f.message;
		else extra.push(f.message);
	}
	return { banner: err.message, errors, extra, reload: err.code === 'stale_version' };
}

// ───────────────────────── Ternak Masuk (§5.10) ─────────────────────────

export const INTAKE_FIELDS = [
	'eartag',
	'sex',
	'breed_id',
	'breed_id__label',
	'birth_date',
	'eartag_color',
	'origin',
	'supplier_id',
	'supplier_id__label',
	'dam_id',
	'dam_id__label',
	'partner_id',
	'partner_id__label',
	'entry_date',
	'initial_weight_kg',
	'purchase_price',
	'pen_id',
	'pen_id__label',
	'block_id',
	'block_id__label',
	'condition',
	'notes'
] as const;
/** Nama kontrol yang punya tempat galat di form Ternak Masuk (kunci galat = nama field API). */
export const INTAKE_ERROR_KEYS = ['eartag', 'sex', 'breed_id', 'birth_date', 'eartag_color', 'photo_upload_id', 'origin', 'supplier_id', 'dam_id', 'partner_id', 'entry_date', 'initial_weight_g', 'purchase_price_amount', 'pen_id', 'block_id', 'condition', 'notes'] as const;

export function emptyIntake(today: string): Record<string, string> {
	return { ...Object.fromEntries(INTAKE_FIELDS.map((f) => [f, ''])), entry_date: today, condition: 'healthy', origin: 'purchase' };
}

export interface IntakeCtx {
	today: string;
	/** Pengguna boleh melihat/mengirim 💰 harga beli. */
	canPrice: boolean;
}

export function validateIntake(v: Record<string, string>, ctx: IntakeCtx): Errors {
	const e: Errors = {};
	if (!v.eartag) e.eartag = 'Eartag wajib diisi.';
	else if (v.eartag.length > 30) e.eartag = 'Eartag terlalu panjang.'; // TODO(design)
	if (!(SEXES as readonly string[]).includes(v.sex)) e.sex = 'Kelamin wajib dipilih.';
	if (!(ORIGINS as readonly string[]).includes(v.origin)) e.origin = 'Asal ternak wajib dipilih.';
	if (!v.entry_date) e.entry_date = 'Tanggal masuk wajib diisi.';
	else if (!validDate(v.entry_date)) e.entry_date = 'Tanggal masuk tidak valid.'; // TODO(design)
	else if (isFuture(v.entry_date, ctx.today)) e.entry_date = 'Tanggal tidak boleh melewati hari ini.';
	if (v.birth_date) {
		if (!validDate(v.birth_date)) e.birth_date = 'Tanggal lahir tidak valid.'; // TODO(design)
		else if (v.entry_date && validDate(v.entry_date) && v.birth_date > v.entry_date) e.birth_date = 'Tanggal lahir tidak boleh setelah tanggal masuk.';
	}
	if (v.eartag_color.length > 30) e.eartag_color = 'Warna eartag terlalu panjang.';
	const g = kgToGrams(v.initial_weight_kg);
	if (g === null || g <= 0) e.initial_weight_g = 'Bobot awal wajib diisi.';
	if (ctx.canPrice && v.origin === 'purchase' && v.purchase_price && parseRupiah(v.purchase_price) === null) e.purchase_price_amount = 'Harga beli tidak valid.'; // TODO(design)
	if (!v.pen_id) e.pen_id = 'Kandang wajib dipilih.';
	if (v.condition && !(CONDITIONS as readonly string[]).includes(v.condition)) e.condition = 'Kondisi wajib dipilih.';
	if (v.notes.length > 1000) e.notes = 'Catatan terlalu panjang.';
	return e;
}

/** Badan POST /v1/livestock-intakes. Field sumber hanya yang sesuai `origin`; 💰 hanya bila berizin. */
export function intakeBody(v: Record<string, string>, ctx: IntakeCtx, photoUploadId?: string): Record<string, unknown> {
	const b: Record<string, unknown> = {
		eartag: v.eartag,
		sex: v.sex,
		origin: v.origin,
		entry_date: v.entry_date,
		initial_weight_g: kgToGrams(v.initial_weight_kg),
		pen_id: v.pen_id,
		condition: v.condition || 'healthy'
	};
	if (v.breed_id) b.breed_id = v.breed_id;
	if (v.birth_date) b.birth_date = v.birth_date;
	if (v.eartag_color) b.eartag_color = v.eartag_color;
	if (v.block_id) b.block_id = v.block_id;
	if (v.notes) b.notes = v.notes;
	if (photoUploadId) b.photo_upload_id = photoUploadId;
	if (v.origin === 'purchase') {
		if (v.supplier_id) b.supplier_id = v.supplier_id;
		if (ctx.canPrice && v.purchase_price) b.purchase_price_amount = parseRupiah(v.purchase_price);
	}
	if (v.origin === 'born_on_farm' && v.dam_id) b.dam_id = v.dam_id;
	if (v.origin === 'partner_consignment' && v.partner_id) b.partner_id = v.partner_id;
	return b;
}

// ───────────────────────── Penimbangan per kandang/blok (§5.13 berulang) ─────────────────────────

/** Isian bobot satu baris: nama kontrol `w_{id}`. */
export const weightField = (id: string): string => `w_${id}`;

export interface BatchRow {
	id: string;
	eartag: string;
	kg: string;
}

/** Baris yang diisi (bobot tak kosong). Validasi per baris: pesan persis kontrak §5.13 untuk bobot kosong/≤ 0. */
export function validateBatch(rows: BatchRow[], date: string, today: string): { errors: Errors; filled: BatchRow[] } {
	const errors: Errors = {};
	const filled = rows.filter((r) => r.kg !== '');
	if (date) {
		if (!validDate(date)) errors.date = 'Tanggal timbang tidak valid.'; // TODO(design)
		else if (isFuture(date, today)) errors.date = 'Tanggal tidak boleh melewati hari ini.';
	}
	for (const r of filled) {
		const g = kgToGrams(r.kg);
		if (g === null || g <= 0) errors[weightField(r.id)] = 'Bobot wajib diisi dan harus lebih dari 0.';
	}
	if (filled.length === 0) errors._ = 'Isi bobot minimal satu ekor.'; // TODO(design)
	return { errors, filled };
}

/** Kunci idempotensi per baris: tetap sama untuk percobaan yang sama (kirim ulang aman), unik per ternak. */
export const rowKey = (attempt: string, id: string): string => `${attempt.slice(0, 27)}:${id.slice(-36)}`;

// ───────────────────────── Catat Kesehatan (§5.16) ─────────────────────────

export const HEALTH_FIELDS = [
	'date',
	'treatment_type_id',
	'treatment_type_id__label',
	'complaint',
	'action',
	'medicine_item_id',
	'medicine_item_id__label',
	'dose',
	'officer_id',
	'officer_id__label',
	'status_after',
	'quarantine_pen_id',
	'quarantine_pen_id__label',
	'quarantine_block_id',
	'quarantine_block_id__label',
	'result_notes'
] as const;
export const HEALTH_ERROR_KEYS = ['date', 'eartags', 'treatment_type_id', 'complaint', 'action', 'medicine_item_id', 'dose', 'officer_id', 'status_after', 'quarantine_pen_id', 'quarantine_block_id', 'result_notes'] as const;

export function emptyHealth(today: string): Record<string, string> {
	return { ...Object.fromEntries(HEALTH_FIELDS.map((f) => [f, ''])), date: today, status_after: 'active' };
}

/** `eartags` unik (duplikat dibuang diam-diam, urutan dipertahankan; kontrak §5.16). */
export function uniqueEartags(list: string[]): string[] {
	const seen = new Set<string>();
	const out: string[] = [];
	for (const raw of list) {
		const t = raw.trim().toUpperCase();
		if (t && !seen.has(t)) {
			seen.add(t);
			out.push(t);
		}
	}
	return out;
}

export function validateHealth(v: Record<string, string>, eartags: string[], today: string): Errors {
	const e: Errors = {};
	if (!v.date) e.date = 'Tanggal wajib diisi.';
	else if (!validDate(v.date)) e.date = 'Tanggal tidak valid.'; // TODO(design)
	else if (isFuture(v.date, today)) e.date = 'Tanggal tidak boleh melewati hari ini.';
	if (eartags.length === 0) e.eartags = 'Tambahkan minimal satu ternak.';
	else if (eartags.length > MAX_HEALTH_EARTAGS) e.eartags = `Maksimal ${MAX_HEALTH_EARTAGS} ternak per catatan.`; // TODO(design)
	if (!v.treatment_type_id) e.treatment_type_id = 'Jenis penanganan wajib dipilih.';
	if (v.complaint.length > 120) e.complaint = 'Penyakit / keluhan terlalu panjang.';
	if (v.action.length > 255) e.action = 'Tindakan terlalu panjang.';
	if (v.dose.length > 60) e.dose = 'Dosis terlalu panjang.';
	if (!(STATUS_AFTER as readonly string[]).includes(v.status_after)) e.status_after = 'Status sesudah penanganan wajib dipilih.';
	if (v.status_after === 'quarantine') {
		if (!v.quarantine_pen_id) e.quarantine_pen_id = 'Kandang karantina wajib dipilih.';
		if (!v.quarantine_block_id) e.quarantine_block_id = 'Blok karantina wajib dipilih.';
	}
	if (v.result_notes.length > 1000) e.result_notes = 'Catatan terlalu panjang.';
	return e;
}

export function healthBody(v: Record<string, string>, eartags: string[]): Record<string, unknown> {
	const b: Record<string, unknown> = { date: v.date, eartags, treatment_type_id: v.treatment_type_id, status_after: v.status_after };
	if (v.complaint) b.complaint = v.complaint;
	if (v.action) b.action = v.action;
	if (v.medicine_item_id) b.medicine_item_id = v.medicine_item_id;
	if (v.dose) b.dose = v.dose;
	if (v.officer_id) b.officer_id = v.officer_id;
	if (v.status_after === 'quarantine') {
		b.quarantine_pen_id = v.quarantine_pen_id;
		b.quarantine_block_id = v.quarantine_block_id;
	}
	if (v.result_notes) b.result_notes = v.result_notes;
	return b;
}

// ───────────────────────── Catat Kematian (§5.27) ─────────────────────────

export const MORTALITY_FIELDS = ['date', 'eartag', 'death_weight_kg', 'price_per_kg', 'cause', 'officer_id', 'officer_id__label', 'notes'] as const;
export const MORTALITY_ERROR_KEYS = ['date', 'eartag', 'death_weight_g', 'price_per_kg_amount', 'cause', 'officer_id', 'photo_upload_id', 'notes'] as const;

export function emptyMortality(today: string): Record<string, string> {
	return { ...Object.fromEntries(MORTALITY_FIELDS.map((f) => [f, ''])), date: today };
}

export function validateMortality(v: Record<string, string>, ctx: { today: string; showPrice: boolean }): Errors {
	const e: Errors = {};
	if (!v.date) e.date = 'Tanggal wajib diisi.';
	else if (!validDate(v.date)) e.date = 'Tanggal tidak valid.'; // TODO(design)
	else if (isFuture(v.date, ctx.today)) e.date = 'Tanggal tidak boleh melewati hari ini.';
	if (!v.eartag) e.eartag = 'Eartag wajib diisi dengan ternak yang masih ada di farm.';
	const g = kgToGrams(v.death_weight_kg);
	if (g === null || g <= 0) e.death_weight_g = 'Bobot saat mati wajib diisi.';
	if (ctx.showPrice && v.price_per_kg && parseRupiah(v.price_per_kg) === null) e.price_per_kg_amount = 'Harga per kg tidak valid.'; // TODO(design)
	if (!v.cause) e.cause = 'Penyebab wajib diisi.';
	else if (v.cause.length > 120) e.cause = 'Penyebab terlalu panjang.'; // TODO(design)
	if (!v.officer_id) e.officer_id = 'Petugas wajib dipilih.';
	if (v.notes.length > 1000) e.notes = 'Catatan terlalu panjang.';
	return e;
}

/** `price_per_kg_amount` hanya dikirim bila form menampilkannya (izin 💰) dan diisi; kosong = nilai pengaturan server. */
export function mortalityBody(v: Record<string, string>, ctx: { showPrice: boolean }, photoUploadId?: string): Record<string, unknown> {
	const b: Record<string, unknown> = { date: v.date, eartag: v.eartag, death_weight_g: kgToGrams(v.death_weight_kg), cause: v.cause, officer_id: v.officer_id };
	if (ctx.showPrice && v.price_per_kg) b.price_per_kg_amount = parseRupiah(v.price_per_kg);
	if (v.notes) b.notes = v.notes;
	if (photoUploadId) b.photo_upload_id = photoUploadId;
	return b;
}

// ───────────────────────── Catat Ternak Keluar (§5.23) ─────────────────────────

export const EXIT_FIELDS = ['livestock_id', 'livestock_id__label', 'category', 'exit_date', 'exit_weight_kg', 'destination', 'notes'] as const;
export const EXIT_ERROR_KEYS = ['livestock_id', 'category', 'exit_date', 'exit_weight_g', 'destination', 'notes'] as const;

export function emptyExit(today: string): Record<string, string> {
	return { ...Object.fromEntries(EXIT_FIELDS.map((f) => [f, ''])), category: 'grant', exit_date: today };
}

export function validateExit(v: Record<string, string>, today: string): Errors {
	const e: Errors = {};
	if (!v.livestock_id) e.livestock_id = 'Pilih ternak yang akan dicatat keluar.';
	if (!(MANUAL_EXIT as readonly string[]).includes(v.category)) e.category = 'Jenis keluar wajib dipilih.';
	if (v.exit_date) {
		if (!validDate(v.exit_date)) e.exit_date = 'Tanggal keluar tidak valid.'; // TODO(design)
		else if (isFuture(v.exit_date, today)) e.exit_date = 'Tanggal tidak boleh melewati hari ini.';
	}
	if (v.exit_weight_kg) {
		const g = kgToGrams(v.exit_weight_kg);
		if (g === null || g <= 0) e.exit_weight_g = 'Bobot saat keluar harus lebih dari 0.';
	}
	if (v.destination.length > 120) e.destination = 'Tujuan terlalu panjang.';
	if (v.notes.length > 1000) e.notes = 'Catatan terlalu panjang.';
	return e;
}

export function exitBody(v: Record<string, string>): Record<string, unknown> {
	const b: Record<string, unknown> = { livestock_id: v.livestock_id, category: v.category };
	if (v.exit_date) b.exit_date = v.exit_date;
	if (v.exit_weight_kg) b.exit_weight_g = kgToGrams(v.exit_weight_kg);
	if (v.destination) b.destination = v.destination;
	if (v.notes) b.notes = v.notes;
	return b;
}

// ───────────────────────── Ubah Ternak (§5.4) ─────────────────────────

export const EDIT_FIELDS = [
	'eartag',
	'sex',
	'breed_id',
	'breed_id__label',
	'birth_date',
	'eartag_color',
	'origin',
	'supplier_id',
	'supplier_id__label',
	'partner_id',
	'partner_id__label',
	'dam_id',
	'dam_id__label',
	'entry_date',
	'purchase_price',
	'notes'
] as const;
export const EDIT_ERROR_KEYS = ['eartag', 'sex', 'breed_id', 'birth_date', 'eartag_color', 'photo_upload_id', 'origin', 'supplier_id', 'partner_id', 'dam_id', 'entry_date', 'purchase_price_amount', 'notes'] as const;

export interface EditSource {
	eartag: string;
	sex: string;
	breed?: { id: string; name: string } | null;
	birth_date?: string | null;
	eartag_color?: string | null;
	origin?: string;
	supplier?: { id: string; name: string } | null;
	partner?: { id: string; name: string } | null;
	dam?: { id: string; eartag: string } | null;
	entry_date?: string;
	purchase_price_amount?: number | null;
	notes?: string | null;
}

/** Nilai awal form Ubah dari detail ternak. 💰 hanya bila field dikirim server. */
export function editValues(a: EditSource): Record<string, string> {
	return {
		eartag: a.eartag,
		sex: a.sex,
		breed_id: a.breed?.id ?? '',
		breed_id__label: a.breed?.name ?? '',
		birth_date: a.birth_date ?? '',
		eartag_color: a.eartag_color ?? '',
		origin: a.origin ?? '',
		supplier_id: a.supplier?.id ?? '',
		supplier_id__label: a.supplier?.name ?? '',
		partner_id: a.partner?.id ?? '',
		partner_id__label: a.partner?.name ?? '',
		dam_id: a.dam?.id ?? '',
		dam_id__label: a.dam?.eartag ?? '',
		entry_date: a.entry_date ?? '',
		purchase_price: typeof a.purchase_price_amount === 'number' ? String(a.purchase_price_amount) : '',
		notes: a.notes ?? ''
	};
}

export interface EditCtx {
	today: string;
	canPrice: boolean;
}

export function validateEdit(v: Record<string, string>, ctx: EditCtx): Errors {
	const e: Errors = {};
	if (!v.eartag) e.eartag = 'Eartag wajib diisi.';
	else if (v.eartag.length > 30) e.eartag = 'Eartag terlalu panjang.'; // TODO(design)
	if (!(SEXES as readonly string[]).includes(v.sex)) e.sex = 'Kelamin wajib dipilih.';
	if (!(ORIGINS as readonly string[]).includes(v.origin)) e.origin = 'Asal ternak wajib dipilih.';
	if (v.birth_date) {
		if (!validDate(v.birth_date)) e.birth_date = 'Tanggal lahir tidak valid.'; // TODO(design)
		else if (isFuture(v.birth_date, ctx.today)) e.birth_date = 'Tanggal lahir tidak boleh melewati hari ini.';
	}
	if (!v.entry_date) e.entry_date = 'Tanggal masuk wajib diisi.'; // TODO(design): kontrak PATCH tidak menulis pesan kosong; memakai pesan Ternak Masuk
	else if (!validDate(v.entry_date)) e.entry_date = 'Tanggal masuk tidak valid.'; // TODO(design)
	else if (isFuture(v.entry_date, ctx.today)) e.entry_date = 'Tanggal masuk tidak boleh melewati hari ini.';
	if (v.eartag_color.length > 30) e.eartag_color = 'Warna eartag terlalu panjang.';
	if (ctx.canPrice && v.origin === 'purchase' && v.purchase_price && parseRupiah(v.purchase_price) === null) e.purchase_price_amount = 'Harga beli tidak valid.'; // TODO(design)
	if (v.notes.length > 1000) e.notes = 'Catatan terlalu panjang.';
	return e;
}

/**
 * Badan PATCH /v1/livestock/{id}: HANYA field yang berubah dibanding `orig` (kontrak §5.4: "hanya field yang dikirim yang berubah";
 * mengirim ulang nilai yang sama bisa menyentuh periode tertutup). `version` wajib. Mengosongkan field opsional → `null`.
 */
export function editPatch(v: Record<string, string>, orig: Record<string, string>, version: number, ctx: { canPrice: boolean }, photo?: { uploadId?: string; remove?: boolean }): Record<string, unknown> {
	const b: Record<string, unknown> = { version };
	const changed = (k: string) => (v[k] ?? '') !== (orig[k] ?? '');
	if (changed('eartag')) b.eartag = v.eartag;
	if (changed('sex')) b.sex = v.sex;
	if (changed('breed_id')) b.breed_id = v.breed_id || null;
	if (changed('birth_date')) b.birth_date = v.birth_date || null;
	if (changed('eartag_color')) b.eartag_color = v.eartag_color || null;
	if (changed('origin')) b.origin = v.origin;
	if (changed('supplier_id') || (changed('origin') && v.origin !== 'purchase' && orig.supplier_id)) b.supplier_id = v.origin === 'purchase' ? v.supplier_id || null : null;
	if (changed('partner_id') || (changed('origin') && v.origin !== 'partner_consignment' && orig.partner_id)) b.partner_id = v.origin === 'partner_consignment' ? v.partner_id || null : null;
	if (changed('dam_id') || (changed('origin') && v.origin !== 'born_on_farm' && orig.dam_id)) b.dam_id = v.origin === 'born_on_farm' ? v.dam_id || null : null;
	if (changed('entry_date')) b.entry_date = v.entry_date;
	if (ctx.canPrice && changed('purchase_price')) b.purchase_price_amount = v.origin === 'purchase' && v.purchase_price ? parseRupiah(v.purchase_price) : null;
	if (changed('notes')) b.notes = v.notes || null;
	if (photo?.uploadId) b.photo_upload_id = photo.uploadId;
	else if (photo?.remove) b.photo_upload_id = null;
	return b;
}

/** Tak ada perubahan (hanya `version`)? */
export const isEmptyPatch = (b: Record<string, unknown>): boolean => Object.keys(b).every((k) => k === 'version');

/** Aksi pada detail: dari `allowed_actions` bila server mengirimnya; selain itu dari izin + status. */
export function canAction(action: string, allowed: string[] | undefined, fallback: boolean): boolean {
	return Array.isArray(allowed) ? allowed.includes(action) : fallback;
}
