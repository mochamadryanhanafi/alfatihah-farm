// Validasi sisi web untuk form Pengaturan: semua galat dikumpulkan sekaligus (pola `dicoba`) dengan pesan
// persis dari kontrak (07-web-admin.md). Server tetap penentu akhir; ini hanya mencegah perjalanan sia-sia.
// Tanda `// TODO(design)`: pesan tidak ada di kontrak/DESIGN.
import { NUMBERING_DOC_ORDER } from './labels';
import type { DatasetField } from './types';
import { parseRupiah } from '#lib/kandang/formkit';

export type Values = Record<string, string>;
export type Errors = Record<string, string>;
export interface Parsed<B = Record<string, unknown>> {
	errors: Errors;
	body: B;
}

/** FormData → Values (hanya string; berkas diabaikan). */
export function toValues(fd: FormData): Values {
	const out: Values = {};
	for (const [k, v] of fd.entries()) if (typeof v === 'string') out[k] = v;
	return out;
}

const trim = (v: string | undefined) => (v ?? '').trim();
/** Teks opsional: kosong → null. */
const opt = (v: string | undefined) => (trim(v) === '' ? null : trim(v));
export const isOn = (v: string | undefined) => v === 'on' || v === 'true';
/** "12,5" atau "12.5" → 12.5; salah → NaN. */
export function parseDecimal(v: string | undefined): number {
	const s = trim(v).replace(/\s/g, '').replace(',', '.');
	if (s === '' || !/^-?\d+(\.\d+)?$/.test(s)) return NaN;
	return Number(s);
}
/** Rupiah: titik = pemisah ribuan, "15.000" → 15000 (parseDecimal membacanya 15); salah → NaN. */
const parseMoney = (v: string | undefined) => parseRupiah(trim(v)) ?? NaN;
const isInt = (n: number) => Number.isInteger(n);

const PHONE = /^[0-9+\- ]{1,30}$/;
const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function tooLong(errors: Errors, key: string, v: string, max: number, msg: string) {
	if (v.length > max) errors[key] = msg;
}

// ---- 12.1 Umum ----
export function parseGeneral(v: Values, withMortalityPrice: boolean): Parsed {
	const errors: Errors = {};
	const name = trim(v['company.name']);
	if (!name) errors['company.name'] = 'Nama perusahaan wajib diisi.';
	else if (name.length > 120) errors['company.name'] = 'Nama perusahaan wajib diisi.'; // TODO(design): pesan "terlalu panjang" tidak ada di kontrak
	tooLong(errors, 'company.tagline', trim(v['company.tagline']), 200, 'Tagline terlalu panjang.');
	tooLong(errors, 'company.address', trim(v['company.address']), 300, 'Alamat terlalu panjang.');
	const phone = trim(v['company.phone']);
	if (phone && !PHONE.test(phone)) errors['company.phone'] = 'Nomor telepon tidak valid.';
	const email = trim(v['company.email']);
	if (email && !EMAIL.test(email)) errors['company.email'] = 'Format email tidak valid.';
	tooLong(errors, 'company.payment_info', trim(v['company.payment_info']), 500, 'Info rekening terlalu panjang.');

	const prefix = trim(v['operations.animal_id_prefix']).toUpperCase();
	if (!/^[A-Z0-9-]{2,12}$/.test(prefix)) errors['operations.animal_id_prefix'] = 'Awalan Animal ID tidak valid.';

	const thr = parseDecimal(v['operations.weight_change_threshold_percent']);
	if (!(thr >= 1 && thr <= 100)) errors['operations.weight_change_threshold_percent'] = 'Batas perubahan bobot harus 1–100 %.';

	const kg = parseDecimal(v['operations.max_weight_kg']);
	const grams = Math.round(kg * 1000);
	if (!(kg >= 1 && kg <= 1000)) errors['operations.max_weight_kg'] = 'Bobot maksimum harus 1–1.000 kg.';

	const util = parseDecimal(v['operations.pen_utilization_warning_percent']);
	if (!(isInt(util) && util >= 1 && util <= 100)) errors['operations.pen_utilization_warning_percent'] = 'Batas utilisasi harus 1–100 %.';

	const cap = parseDecimal(v['operations.default_block_capacity']);
	if (!(isInt(cap) && cap >= 1 && cap <= 1000)) errors['operations.default_block_capacity'] = 'Kapasitas blok harus 1–1.000.';

	const exp = parseDecimal(v['operations.near_expiry_days']);
	if (!(isInt(exp) && exp >= 1 && exp <= 365)) errors['operations.near_expiry_days'] = 'Hari hampir kedaluwarsa harus 1–365.';

	// 💰 opsional: kosong = pakai bawaan modul (null); diisi = harga rupiah bulat ≥ 0.
	let mortalityPrice: number | null | undefined;
	if (withMortalityPrice) {
		const raw = trim(v['operations.mortality_default_price_per_kg_amount']);
		if (raw === '') {
			mortalityPrice = null;
		} else {
			const n = parseMoney(raw);
			if (!(isInt(n) && n >= 0)) errors['operations.mortality_default_price_per_kg_amount'] = 'Harga per kg tidak valid.';
			else mortalityPrice = n;
		}
	}

	return {
		errors,
		body: {
			company: {
				name,
				tagline: opt(v['company.tagline']),
				address: opt(v['company.address']),
				phone: opt(v['company.phone']),
				email: opt(v['company.email']),
				payment_info: opt(v['company.payment_info']),
				// Hapus logo: `null` = hapus (kontrak). Unggah logo belum ada di web ini; field tidak dikirim bila tak dicentang.
				...(isOn(v['company.remove_logo']) ? { logo_upload_id: null } : {})
			},
			operations: {
				animal_id_prefix: prefix,
				weight_change_threshold_percent: thr,
				max_weight_g: grams,
				pen_utilization_warning_percent: util,
				default_block_capacity: cap,
				enforce_block_capacity: isOn(v['operations.enforce_block_capacity']),
				near_expiry_days: exp,
				...(withMortalityPrice ? { mortality_default_price_per_kg_amount: mortalityPrice } : {})
			}
		}
	};
}

// ---- 12.7 Nomor Dokumen ----
export function parseNumbering(v: Values): Parsed {
	const errors: Errors = {};
	const style = v.style === 'formal' ? 'formal' : v.style === 'simple' ? 'simple' : '';
	if (!style) errors.style = 'Gaya penomoran tidak dikenal.';
	const code = trim(v.formal_fixed_code).toUpperCase();
	if (style === 'formal') {
		if (!code) errors.formal_fixed_code = 'Kode tetap wajib diisi untuk gaya formal.';
		else if (code.length > 30 || !/^[A-Z0-9/]+$/.test(code)) errors.formal_fixed_code = 'Kode tetap tidak valid.'; // TODO(design): pesan tidak ada di kontrak
	}
	const prefixes: Record<string, string> = {};
	for (const d of NUMBERING_DOC_ORDER) {
		const p = trim(v[`prefixes.${d}`]).toUpperCase();
		prefixes[d] = p;
		if (!p) errors[`prefixes.${d}`] = 'Awalan wajib diisi.';
		else if (!/^[A-Z0-9]{1,10}$/.test(p)) errors[`prefixes.${d}`] = 'Awalan tidak valid.'; // TODO(design): pesan tidak ada di kontrak
	}
	const seen = new Map<string, string>();
	for (const d of NUMBERING_DOC_ORDER) {
		const p = prefixes[d];
		if (!p || errors[`prefixes.${d}`]) continue;
		if (seen.has(p)) errors[`prefixes.${d}`] = 'Awalan tidak boleh sama dengan dokumen lain.';
		else seen.set(p, d);
	}
	return { errors, body: { style, formal_fixed_code: style === 'formal' ? code : null, prefixes } };
}

// ---- 12.8 Template Dokumen ----
function phoneErr(errors: Errors, key: string, v: string) {
	if (v && !PHONE.test(v)) errors[key] = 'Nomor telepon tidak valid.';
}
const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;

export function parseTemplates(v: Values, withChiller: boolean): Parsed {
	const errors: Errors = {};
	tooLong(errors, 'bank.name', trim(v['bank.name']), 60, 'Nama bank terlalu panjang.');
	const acc = trim(v['bank.account_number']);
	if (acc && (acc.length > 40 || !/^[0-9 -]+$/.test(acc))) errors['bank.account_number'] = 'Nomor rekening tidak valid.';
	tooLong(errors, 'bank.account_holder', trim(v['bank.account_holder']), 100, 'Nama pemilik rekening terlalu panjang.');
	tooLong(errors, 'signatory.name', trim(v['signatory.name']), 100, 'Nama penandatangan terlalu panjang.'); // TODO(design)
	tooLong(errors, 'signatory.title', trim(v['signatory.title']), 100, 'Jabatan terlalu panjang.'); // TODO(design)
	const tax = parseDecimal(v.default_tax_percent);
	if (!(tax >= 0 && tax <= 100) || Math.round(tax * 10) / 10 !== tax) errors.default_tax_percent = 'Pajak harus 0–100 %.';
	tooLong(errors, 'invoice_footer', trim(v.invoice_footer), 500, 'Catatan kaki terlalu panjang.');
	tooLong(errors, 'receipt.instagram', trim(v['receipt.instagram']), 60, 'Instagram terlalu panjang.'); // TODO(design)
	phoneErr(errors, 'receipt.admin_phone', trim(v['receipt.admin_phone']));
	tooLong(errors, 'receipt.note', trim(v['receipt.note']), 300, 'Catatan kwitansi terlalu panjang.'); // TODO(design)
	for (const who of ['receiver', 'approver']) {
		tooLong(errors, `receipt.${who}.name`, trim(v[`receipt.${who}.name`]), 100, 'Nama terlalu panjang.'); // TODO(design)
		tooLong(errors, `receipt.${who}.title`, trim(v[`receipt.${who}.title`]), 100, 'Jabatan terlalu panjang.'); // TODO(design)
	}

	const chiller: Record<string, unknown> = {};
	if (withChiller) {
		for (const k of ['rate_per_km_amount', 'driver_overtime_rate_per_hour_amount']) {
			const n = parseMoney(v[`chiller.${k}`]);
			if (!(isInt(n) && n >= 0)) errors[`chiller.${k}`] = 'Tarif harus 0 atau lebih.';
			chiller[k] = n;
		}
	}
	const start = trim(v['chiller.work_start_time']);
	const end = trim(v['chiller.work_end_time']);
	if (!TIME.test(start)) errors['chiller.work_start_time'] = 'Jam kerja mulai tidak valid.'; // TODO(design)
	if (!TIME.test(end)) errors['chiller.work_end_time'] = 'Jam kerja selesai tidak valid.'; // TODO(design)
	if (TIME.test(start) && TIME.test(end) && start >= end) errors['chiller.work_start_time'] = 'Jam kerja mulai harus sebelum jam selesai.';

	const signer = (who: 'receiver' | 'approver') => ({
		name: opt(v[`receipt.${who}.name`]),
		title: opt(v[`receipt.${who}.title`]),
		...(isOn(v[`receipt.${who}.remove_signature`]) ? { signature_upload_id: null } : {})
	});
	return {
		errors,
		body: {
			bank: { name: opt(v['bank.name']), account_number: opt(v['bank.account_number']), account_holder: opt(v['bank.account_holder']) },
			signatory: { name: opt(v['signatory.name']), title: opt(v['signatory.title']) },
			default_tax_percent: tax,
			invoice_footer: opt(v.invoice_footer),
			receipt: {
				instagram: opt(v['receipt.instagram']),
				admin_phone: opt(v['receipt.admin_phone']),
				note: opt(v['receipt.note']),
				receiver: signer('receiver'),
				approver: signer('approver')
			},
			chiller: { ...chiller, work_start_time: start, work_end_time: end }
		}
	};
}

// ---- 12.6 Bahasa ----
export function parseLanguage(v: Values, supported: readonly string[]): Parsed {
	const errors: Errors = {};
	if (!supported.includes(v.default_language)) errors.default_language = 'Bahasa tidak didukung.';
	return { errors, body: { default_language: v.default_language } };
}

// ---- 12.9 Token API ----
export function parseToken(v: Values): Parsed {
	const errors: Errors = {};
	const name = trim(v.name);
	if (name.length < 3 || name.length > 60) errors.name = 'Nama token wajib diisi (minimal 3 karakter).';
	const exp = trim(v.expires_on);
	if (exp && !/^\d{4}-\d{2}-\d{2}$/.test(exp)) errors.expires_on = 'Tanggal kedaluwarsa tidak valid.'; // TODO(design)
	return { errors, body: { name, ...(exp ? { expires_on: exp } : {}) } };
}

// ---- 12.3 User ----
export function parseUser(v: Values, mode: 'create' | 'edit', farmIds: readonly string[]): Parsed {
	const errors: Errors = {};
	const name = trim(v.name);
	if (!name || name.length > 100) errors.name = 'Nama wajib diisi.';
	const email = trim(v.email).toLowerCase();
	if (!email) errors.email = 'Email wajib diisi.';
	else if (email.length > 254 || !EMAIL.test(email)) errors.email = 'Format email tidak valid.';
	const phone = trim(v.phone);
	if (phone && !/^\d{8,15}$/.test(phone.replace(/[\s-]/g, ''))) errors.phone = 'Nomor telepon tidak valid.';
	const memberships = farmIds.filter((f) => trim(v[`role.${f}`])).map((f) => ({ farm_id: f, role_id: trim(v[`role.${f}`]) }));
	if (memberships.length === 0) errors.memberships = 'Pilih minimal satu farm dan role.';

	const body: Record<string, unknown> = {
		name,
		email,
		phone: opt(phone.replace(/[\s-]/g, '')),
		language: v.language === 'en' ? 'en' : 'id',
		is_active: isOn(v.is_active),
		memberships
	};
	if (mode === 'create') {
		const pw = v.password ?? '';
		const invite = isOn(v.send_invitation);
		if (!pw && !invite) errors.password = 'Isi password atau kirim undangan.';
		else if (pw) {
			if (pw.length < 8 || pw.length > 128) errors.password = 'Password minimal 8 karakter.';
			else if (pw !== (v.password_confirmation ?? '')) errors.password_confirmation = 'Ulangi password tidak sama.'; // TODO(design)
		}
		if (pw) body.password = pw;
		else body.send_invitation = true;
	}
	return { errors, body };
}

export function parsePasswordReset(v: Values): Parsed {
	const errors: Errors = {};
	const mode = v.mode === 'set_password' ? 'set_password' : 'send_invitation';
	const body: Record<string, unknown> = { mode };
	if (mode === 'set_password') {
		const pw = v.password ?? '';
		if (pw.length < 8 || pw.length > 128) errors.password = 'Password minimal 8 karakter.';
		else if (pw !== (v.password_confirmation ?? '')) errors.password_confirmation = 'Ulangi password tidak sama.'; // TODO(design)
		body.password = pw;
	}
	return { errors, body };
}

// ---- 12.4 Role ----
export function parseRole(v: Values, mode: 'create' | 'edit', permissions: string[]): Parsed {
	const errors: Errors = {};
	const name = trim(v.name);
	if (!name || name.length > 60) errors.name = 'Nama role wajib diisi.';
	const code = trim(v.code);
	if (mode === 'create' && code && !/^[a-z][a-z0-9_]{1,29}$/.test(code)) errors.code = 'Kode role tidak valid.';
	tooLong(errors, 'description', trim(v.description), 200, 'Deskripsi terlalu panjang.');
	if (!trim(v.home_variant)) errors.home_variant = 'Pilih tampilan beranda.';
	const body: Record<string, unknown> = {
		name,
		description: opt(v.description),
		permissions,
		home_variant: trim(v.home_variant),
		can_manage_on_web: isOn(v.can_manage_on_web)
	};
	if (mode === 'create' && code) body.code = code;
	return { errors, body };
}

// ---- 12.2 Master Data (generik menurut katalog) ----
export function parseDatasetRecord(v: Values, fields: readonly DatasetField[]): Parsed {
	const errors: Errors = {};
	const body: Record<string, unknown> = {};
	const name = trim(v.name);
	if (!name) errors.name = 'Nama wajib diisi.';
	else if (name.length > 100) errors.name = 'Nama maksimal 100 karakter.';
	body.name = name;
	const code = trim(v.code).toUpperCase();
	if (code && !/^[A-Z0-9-]{1,20}$/.test(code)) errors.code = 'Kode tidak valid.';
	body.code = code === '' ? null : code;
	body.is_active = isOn(v.is_active);

	for (const f of fields) {
		if (f.read_only) continue;
		const raw = v[f.key];
		const text = trim(raw);
		const L = f.label;
		if (f.type === 'boolean') {
			body[f.key] = isOn(raw);
			continue;
		}
		if (text === '') {
			if (f.required) errors[f.key] = `${L} wajib diisi.`;
			body[f.key] = null;
			continue;
		}
		switch (f.type) {
			case 'string':
			case 'text':
				if (f.max_length && text.length > f.max_length) errors[f.key] = `${L} maksimal ${f.max_length} karakter.`;
				body[f.key] = text;
				break;
			case 'integer':
			case 'money':
			case 'percent':
			case 'decimal': {
				const n = f.type === 'money' ? parseMoney(text) : parseDecimal(text);
				const intOnly = f.type === 'integer' || f.type === 'money';
				if (Number.isNaN(n) || (intOnly && !isInt(n))) errors[f.key] = `${L} tidak valid.`;
				else if ((f.min !== null && n < f.min) || (f.max !== null && n > f.max)) errors[f.key] = `${L} di luar batas (${f.min ?? ''}–${f.max ?? ''}).`;
				body[f.key] = n;
				break;
			}
			case 'gram': {
				// Input dalam kg, API dalam gram.
				const kg = parseDecimal(text);
				const g = Math.round(kg * 1000);
				if (Number.isNaN(kg)) errors[f.key] = `${L} tidak valid.`;
				else if ((f.min !== null && g < f.min) || (f.max !== null && g > f.max)) errors[f.key] = `${L} di luar batas (${f.min ?? ''}–${f.max ?? ''}).`;
				body[f.key] = g;
				break;
			}
			case 'enum':
				if (!f.enum?.includes(text)) errors[f.key] = `${L} tidak valid.`;
				body[f.key] = text;
				break;
			case 'time':
				if (!TIME.test(text)) errors[f.key] = `${L} tidak valid.`;
				body[f.key] = text;
				break;
			case 'date':
				if (!/^\d{4}-\d{2}-\d{2}$/.test(text)) errors[f.key] = `${L} tidak valid.`;
				body[f.key] = text;
				break;
			case 'ref':
				body[f.key] = text;
				break;
		}
	}
	return { errors, body };
}
