// Validasi formulir Profil & Password (kontrak 01 §5.6–5.7). Semua galat dikumpulkan sekaligus (validasi saat simpan);
// pesan persis dari kontrak. Server tetap penentu akhir (422 dipetakan kembali ke field).

export type FieldErrors = Record<string, string>;

export interface ProfileInput {
	name: string;
	phone: string;
	language: string;
}

export function validateProfile(input: ProfileInput): FieldErrors {
	const errors: FieldErrors = {};
	const name = input.name.trim();
	if (!name) errors.name = 'Nama wajib diisi.';
	else if ([...name].length > 100) errors.name = 'Nama maksimal 100 karakter.';

	const phone = input.phone.trim();
	if (phone) {
		const digits = phone.replace(/[^0-9]/g, '').length;
		if (!/^[0-9 +]+$/.test(phone) || digits < 8 || digits > 15) errors.phone = 'Nomor telepon tidak valid.';
	}
	if (!['id', 'en'].includes(input.language)) errors.language = 'Bahasa tidak didukung.';
	return errors;
}

export interface NewPasswordInput {
	next: string;
	confirm: string;
	code?: string;
	codeRequired?: boolean;
}

export interface PasswordInput extends NewPasswordInput {
	current: string;
}

export function validateNewPassword(input: NewPasswordInput): FieldErrors {
	const errors: FieldErrors = {};
	if (input.codeRequired && !input.code?.trim()) errors.email_code = 'Masukkan kode yang dikirim ke email Anda.';
	if (input.next.length < 8) errors.new_password = 'Password minimal 8 karakter.';
	else if ([...input.next].length > 128) errors.new_password = 'Password maksimal 128 karakter.'; // TODO(design): pesan batas atas belum ada di kontrak
	if (input.confirm !== input.next) errors.confirm = 'Ulangi password tidak sama.';
	return errors;
}

export function validatePassword(input: PasswordInput): FieldErrors {
	const errors = validateNewPassword(input);
	if (!input.current) errors.current_password = 'Password saat ini wajib diisi.';
	else if (!errors.new_password && input.next === input.current) errors.new_password = 'Password baru harus berbeda dari password saat ini.';
	return errors;
}

/** Petakan `fields[]` galat API ke kunci field formulir (nama field API = nama kunci kecuali konfirmasi). */
export function mapApiFields(fields: { field: string; message: string }[]): FieldErrors {
	const out: FieldErrors = {};
	for (const f of fields) if (!out[f.field]) out[f.field] = f.message;
	return out;
}
