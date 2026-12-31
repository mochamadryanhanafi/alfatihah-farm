import { describe, expect, it } from 'vitest';
import { emailStatus, emailWarning, senderBody, type EmailSettings } from './email';

const base: EmailSettings = {
	configured: true, active: true, link_ready: true, host: 'smtp.uji.test', port: 465, username: 'u', password_set: true, sender_email: 'a@uji.test', sender_name: 'Farm',
	tested_at: '2026-12-31T10:00:00+07:00', last_sent_at: null, last_error: null, last_error_at: null, require_first_login: false, require_change_code: false, first_login_pending: 0
};

describe('pengaturan email', () => {
	it('status mengikuti hasil percobaan, bukan sekadar tersimpan', () => {
		expect(emailStatus({ ...base, configured: false, active: false }).text).toBe('Belum diatur');
		expect(emailStatus({ ...base, active: false }).text).toBe('Belum dicoba');
		expect(emailStatus(base).text).toBe('Aktif');
	});
	it('peringatan: gagal kirim, alamat web kosong, sakelar yang belum berlaku', () => {
		expect(emailWarning(base)).toBeNull();
		expect(emailWarning({ ...base, last_error: 'X' })).toContain('X');
		expect(emailWarning({ ...base, link_ready: false })).toContain('Alamat web');
		expect(emailWarning({ ...base, active: false, require_first_login: true })).toContain('belum berlaku');
	});
	it('body PUT: port menjadi angka, field kosong tetap dikirim agar server memvalidasi', () => {
		expect(senderBody({ host: 'h', port: '587' })).toEqual({ host: 'h', port: 587, username: '', password: '', sender_email: '', sender_name: '', current_password: '' });
	});
});
