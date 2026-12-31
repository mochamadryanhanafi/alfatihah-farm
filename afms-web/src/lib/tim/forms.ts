// Helper murni formulir tulis Tim Kandang: validasi saat simpan (semua galat sekaligus) + badan permintaan.
// Pesan galat persis dari kontrak 06 §5.5–§5.9 dan 07 §6.3.2, §6.17 (bertanda ⚠ di sana = usulan kontrak).
import type { ApiError } from '#lib/types';

export type Errors = Record<string, string>;

export interface FormResult {
	values?: Record<string, string>;
	errors?: Errors;
	banner?: string;
	code?: string;
	extra?: string[];
	/** Nama aksi (halaman dengan beberapa form/dialog). */
	action?: string;
	ok?: boolean;
	message?: string;
	/** Tautan atur kata sandi bila undangan tidak terkirim lewat email (hanya tampil sekali). */
	setupUrl?: string | null;
	setupFailed?: boolean;
}

const ISO = /^\d{4}-\d{2}-\d{2}$/;
const MONTH = /^\d{4}-(0[1-9]|1[0-2])$/;

export function isIsoDate(s: string): boolean {
	if (!ISO.test(s)) return false;
	const d = new Date(`${s}T00:00:00Z`);
	return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

/** Nominal rupiah bulat ≥ 0 dari isian ("2400000", "Rp 2.400.000"); `null` bila bukan bilangan bulat tak negatif. */
export function parseNominal(text: string): number | null {
	const t = text.replace(/^\s*Rp\s*/i, '').replace(/[\s.]/g, '');
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

export const MAX_NOMINAL = 100_000_000_000;
const nul = (s: string | undefined) => (s === undefined || s.trim() === '' ? null : s.trim());

/** Ambil nilai string dari FormData untuk daftar field. */
export function pick(fd: FormData, fields: readonly string[]): Record<string, string> {
	const out: Record<string, string> = {};
	for (const f of fields) out[f] = String(fd.get(f) ?? '');
	return out;
}

/** Petakan galat API → banner + galat per field. Field di luar formulir masuk `extra` (tetap terlihat). */
export function mapError(err: ApiError, known: readonly string[]): { banner: string; errors: Errors; extra: string[]; code: string } {
	const errors: Errors = {};
	const extra: string[] = [];
	for (const f of err.fields) {
		if (known.includes(f.field)) errors[f.field] ??= f.message;
		else extra.push(f.message);
	}
	return { banner: err.message, errors, extra, code: err.code };
}

// ---------- Data ABK ----------

export const EMPLOYEE_FIELDS = ['name', 'phone', 'position_id', 'join_date', 'status', 'notes', 'pen_id', 'block_id', 'shift'] as const;
/** Field yang dikenali untuk pemetaan galat API (`placement` = galat gabungan kandang/blok/shift). */
export const EMPLOYEE_ERROR_FIELDS = [...EMPLOYEE_FIELDS, 'placement', 'photo_upload_id'] as const;

export const EMPLOYEE_MSG = {
	name: 'Nama wajib diisi.',
	nameLong: 'Nama maksimal 100 karakter.',
	phone: 'Nomor telepon tidak valid.',
	joinDate: 'Tanggal masuk tidak valid.',
	notes: 'Catatan maksimal 500 karakter.',
	placement: 'Lengkapi kandang, blok, dan shift.'
} as const;

export function validateEmployee(v: Record<string, string>, withPlacement: boolean): Errors {
	const e: Errors = {};
	const name = (v.name ?? '').trim();
	if (!name) e.name = EMPLOYEE_MSG.name;
	else if ([...name].length > 100) e.name = EMPLOYEE_MSG.nameLong;
	const phone = (v.phone ?? '').trim();
	if (phone) {
		const digits = phone.replace(/[\s-]/g, '');
		if (!/^\+?\d{8,15}$/.test(digits)) e.phone = EMPLOYEE_MSG.phone;
	}
	const jd = (v.join_date ?? '').trim();
	if (jd && !isIsoDate(jd)) e.join_date = EMPLOYEE_MSG.joinDate;
	if ((v.notes ?? '').trim().length > 500) e.notes = EMPLOYEE_MSG.notes;
	if (withPlacement) {
		const filled = [v.pen_id, v.block_id, v.shift].filter((x) => (x ?? '').trim() !== '').length;
		if (filled > 0 && filled < 3) e.placement = EMPLOYEE_MSG.placement;
	}
	return e;
}

/** `POST /v1/employees` (placement bila lengkap) atau `PATCH` (tanpa placement; `version` wajib). */
export function employeeBody(v: Record<string, string>, opts: { create: boolean; version?: number }): Record<string, unknown> {
	const body: Record<string, unknown> = {
		name: v.name.trim(),
		phone: nul(v.phone),
		position_id: nul(v.position_id),
		join_date: nul(v.join_date),
		notes: nul(v.notes)
	};
	if (v.status) body.status = v.status;
	if (opts.create) {
		body.placement = v.pen_id && v.block_id && v.shift ? { pen_id: v.pen_id, block_id: v.block_id, shift: v.shift } : null;
	} else if (opts.version !== undefined) body.version = opts.version;
	return body;
}

// ---------- Gaji pokok ABK ----------

export const SALARY_FIELDS = ['base_salary_amount', 'incentive_amount', 'deduction_amount'] as const;

export const SALARY_MSG = { base: 'Gaji pokok wajib diisi.', negative: 'Nominal tidak boleh negatif.', big: 'Nominal terlalu besar.' } as const;
// TODO(design): "Nominal terlalu besar." belum ada di kontrak (batas 100.000.000.000).

/** Galat nominal atau `null`. Kosong: `emptyMsg` (bila null = diizinkan kosong). */
function nominalError(raw: string | undefined, emptyMsg: string | null): string | null {
	const t = (raw ?? '').trim();
	if (t === '') return emptyMsg;
	if (/^-/.test(t.replace(/^\s*Rp\s*/i, ''))) return SALARY_MSG.negative;
	const n = parseNominal(t);
	if (n === null) return SALARY_MSG.negative;
	if (n > MAX_NOMINAL) return SALARY_MSG.big;
	return null;
}

export function validateSalary(v: Record<string, string>): Errors {
	const e: Errors = {};
	const b = nominalError(v.base_salary_amount, SALARY_MSG.base);
	if (b) e.base_salary_amount = b;
	const i = nominalError(v.incentive_amount, null);
	if (i) e.incentive_amount = i;
	const d = nominalError(v.deduction_amount, null);
	if (d) e.deduction_amount = d;
	return e;
}

export function salaryBody(v: Record<string, string>, version: number): Record<string, unknown> {
	return {
		version,
		base_salary_amount: parseNominal(v.base_salary_amount) ?? 0,
		incentive_amount: parseNominal(v.incentive_amount ?? '') ?? 0,
		deduction_amount: parseNominal(v.deduction_amount ?? '') ?? 0
	};
}

// ---------- Undangan akun login ----------

export const INVITE_FIELDS = ['email', 'role_id'] as const;
export const INVITE_MSG = { email: 'Email wajib diisi.', format: 'Format email tidak valid.' } as const;

export function validateInvite(v: Record<string, string>): Errors {
	const e: Errors = {};
	const em = (v.email ?? '').trim();
	if (!em) e.email = INVITE_MSG.email;
	else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(em)) e.email = INVITE_MSG.format;
	return e;
}

export function inviteBody(v: Record<string, string>): Record<string, unknown> {
	return { email: v.email.trim(), role_id: nul(v.role_id) };
}

// ---------- Tugas ----------

export const TASK_FIELDS = ['source', 'template_id', 'title', 'category_id', 'date', 'pic_employee_id', 'pen_id', 'block_id', 'notes'] as const;
export const TASK_ERROR_FIELDS = [...TASK_FIELDS, 'assistant_employee_ids'] as const;

export const TASK_MSG = {
	source: 'Sumber pekerjaan tidak valid.',
	template: 'Jobdesk wajib dipilih.',
	title: 'Nama tugas wajib diisi.',
	titleLong: 'Nama tugas maksimal 80 karakter.',
	date: 'Tanggal wajib diisi.',
	pic: 'PIC wajib dipilih.',
	assistants: 'Petugas tambahan tidak valid.',
	block: 'Pilih kandang dahulu.',
	notes: 'Catatan maksimal 500 karakter.'
} as const;

export function validateTask(v: Record<string, string>, assistants: string[]): Errors {
	const e: Errors = {};
	if (v.source !== 'template' && v.source !== 'custom') e.source = TASK_MSG.source;
	if (v.source === 'template' && !(v.template_id ?? '').trim()) e.template_id = TASK_MSG.template;
	if (v.source === 'custom') {
		const t = (v.title ?? '').trim();
		if (!t) e.title = TASK_MSG.title;
		else if ([...t].length > 80) e.title = TASK_MSG.titleLong;
	}
	if (!isIsoDate((v.date ?? '').trim())) e.date = TASK_MSG.date;
	if (!(v.pic_employee_id ?? '').trim()) e.pic_employee_id = TASK_MSG.pic;
	if (assistants.length > 10 || new Set(assistants).size !== assistants.length || assistants.includes(v.pic_employee_id ?? '\0')) e.assistant_employee_ids = TASK_MSG.assistants;
	if ((v.block_id ?? '').trim() && !(v.pen_id ?? '').trim()) e.block_id = TASK_MSG.block;
	if ((v.notes ?? '').trim().length > 500) e.notes = TASK_MSG.notes;
	return e;
}

/** Body POST/PATCH tugas. Mengganti sumber mengosongkan pasangan lamanya (template_id ↔ title). */
export function taskFormBody(v: Record<string, string>, assistants: string[], version?: number): Record<string, unknown> {
	const body: Record<string, unknown> = {
		source: v.source,
		template_id: v.source === 'template' ? v.template_id.trim() : null,
		title: v.source === 'custom' ? v.title.trim() : null,
		category_id: nul(v.category_id),
		date: v.date.trim(),
		pic_employee_id: v.pic_employee_id.trim(),
		assistant_employee_ids: assistants,
		pen_id: nul(v.pen_id),
		block_id: nul(v.pen_id) ? nul(v.block_id) : null,
		notes: nul(v.notes)
	};
	if (version !== undefined) body.version = version;
	return body;
}

// ---------- Slip gaji ----------

export const PAYROLL_CREATE_FIELDS = ['mode', 'month', 'employee_id', 'period_from', 'period_to', 'note'] as const;

export const PAYROLL_MSG = {
	mode: 'Pilih mode pembuatan slip.',
	month: 'Bulan wajib diisi.',
	future: 'Bulan tidak boleh di masa depan.',
	employee: 'ABK wajib dipilih.',
	period: 'Tanggal mulai dan selesai wajib diisi.',
	order: 'Tanggal mulai tidak boleh setelah tanggal selesai.',
	range: 'Rentang periode maksimal 366 hari.',
	note: 'Catatan terlalu panjang.'
} as const;
// TODO(design): "Rentang periode maksimal 366 hari." belum ada di kontrak (hanya aturan ≤ 366 hari).

const DAY = 86_400_000;

/** `thisMonth` = "YYYY-MM" bulan berjalan (zona Asia/Jakarta). */
export function validatePayrollCreate(v: Record<string, string>, thisMonth: string): Errors {
	const e: Errors = {};
	if (v.mode !== 'all_active' && v.mode !== 'single') e.mode = PAYROLL_MSG.mode;
	if (v.mode === 'all_active') {
		const m = (v.month ?? '').trim();
		if (!MONTH.test(m)) e.month = PAYROLL_MSG.month;
		else if (m > thisMonth) e.month = PAYROLL_MSG.future;
	}
	if (v.mode === 'single') {
		if (!(v.employee_id ?? '').trim()) e.employee_id = PAYROLL_MSG.employee;
		const f = (v.period_from ?? '').trim();
		const t = (v.period_to ?? '').trim();
		if (!isIsoDate(f) || !isIsoDate(t)) e.period_from = PAYROLL_MSG.period;
		else if (f > t) e.period_from = PAYROLL_MSG.order;
		else if ((Date.parse(`${t}T00:00:00Z`) - Date.parse(`${f}T00:00:00Z`)) / DAY > 365) e.period_from = PAYROLL_MSG.range;
	}
	if ((v.note ?? '').trim().length > 300) e.note = PAYROLL_MSG.note;
	return e;
}

export function payrollCreateBody(v: Record<string, string>): Record<string, unknown> {
	if (v.mode === 'all_active') return { mode: 'all_active', month: v.month.trim(), note: nul(v.note) };
	return { mode: 'single', employee_id: v.employee_id.trim(), period_from: v.period_from.trim(), period_to: v.period_to.trim(), note: nul(v.note) };
}

export const PAYROLL_UPDATE_FIELDS = ['base_salary_amount', 'incentive_amount', 'overtime_amount', 'performance_bonus_amount', 'deduction_amount', 'note'] as const;

export const PAYROLL_PART_LABEL: Record<string, string> = {
	base_salary_amount: 'Gaji pokok',
	incentive_amount: 'Insentif',
	overtime_amount: 'Lembur',
	performance_bonus_amount: 'Bonus performa',
	deduction_amount: 'Potongan'
};

export function validatePayrollUpdate(v: Record<string, string>): Errors {
	const e: Errors = {};
	for (const f of PAYROLL_UPDATE_FIELDS) {
		if (f === 'note') continue;
		// TODO(design): "<komponen> wajib diisi." untuk isian kosong pada Ubah slip belum ada di kontrak.
		const m = nominalError(v[f], `${PAYROLL_PART_LABEL[f]} wajib diisi.`);
		if (m) e[f] = m;
	}
	if ((v.note ?? '').trim().length > 300) e.note = PAYROLL_MSG.note;
	return e;
}

export function payrollUpdateBody(v: Record<string, string>, version: number): Record<string, unknown> {
	const body: Record<string, unknown> = { version };
	for (const f of PAYROLL_UPDATE_FIELDS) {
		if (f === 'note') body.note = nul(v.note);
		else body[f] = parseNominal(v[f]) ?? 0;
	}
	return body;
}

export const REASON_MSG = { required: 'Alasan wajib diisi (minimal 5 karakter).', long: 'Alasan maksimal 500 karakter.' } as const;

/** Alasan batal/void: 5–500 karakter setelah dipangkas (07 §5.1). */
export function validateReason(reason: string): string | null {
	const n = [...reason.trim()].length;
	if (n < 5) return REASON_MSG.required;
	if (n > 500) return REASON_MSG.long;
	return null;
}

export const PAY_FIELDS = ['payment_method', 'paid_date'] as const;
export const PAY_MSG = { method: 'Metode wajib dipilih.', date: 'Tanggal bayar wajib diisi.', future: 'Tanggal bayar tidak boleh di masa depan.' } as const;
// TODO(design): "Tanggal bayar wajib diisi." (isian kosong) belum ada di kontrak.

export function validatePay(v: Record<string, string>, today: string): Errors {
	const e: Errors = {};
	if (v.payment_method !== 'transfer' && v.payment_method !== 'cash') e.payment_method = PAY_MSG.method;
	const d = (v.paid_date ?? '').trim();
	if (!isIsoDate(d)) e.paid_date = PAY_MSG.date;
	else if (d > today) e.paid_date = PAY_MSG.future;
	return e;
}

// ---------- Catatan performa ----------

export const NOTE_MSG = { required: 'Isi catatan atau nilai tambahan.', range: 'Nilai harus antara 0 dan 100.', long: 'Catatan maksimal 1000 karakter.' } as const;

export function validateNote(v: Record<string, string>): Errors {
	const e: Errors = {};
	const note = (v.note ?? '').trim();
	const bonus = (v.bonus_score ?? '').trim();
	if (!note && !bonus) e.note = NOTE_MSG.required;
	if (note.length > 1000) e.note = NOTE_MSG.long;
	if (bonus && (!/^\d+$/.test(bonus) || Number(bonus) > 100)) e.bonus_score = NOTE_MSG.range;
	return e;
}

export function noteBody(v: Record<string, string>): Record<string, unknown> {
	const bonus = (v.bonus_score ?? '').trim();
	return { month: v.month.trim(), note: nul(v.note), bonus_score: bonus ? Number(bonus) : null };
}

/** "YYYY-MM-DD" hari ini zona Asia/Jakarta. */
export function jakartaToday(now: Date = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}
