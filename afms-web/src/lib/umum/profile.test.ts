import { describe, expect, it } from 'vitest';
import { mapApiFields, validateNewPassword, validatePassword, validateProfile } from './profile';
import { describeItem } from './search';

describe('validateProfile', () => {
	it('semua galat sekaligus, pesan persis kontrak', () => {
		expect(validateProfile({ name: '  ', phone: 'abc', language: 'fr' })).toEqual({
			name: 'Nama wajib diisi.',
			phone: 'Nomor telepon tidak valid.',
			language: 'Bahasa tidak didukung.'
		});
	});
	it('batas nama dan telepon', () => {
		expect(validateProfile({ name: 'a'.repeat(101), phone: '', language: 'id' }).name).toBe('Nama maksimal 100 karakter.');
		expect(validateProfile({ name: 'a'.repeat(100), phone: '', language: 'id' })).toEqual({});
		expect(validateProfile({ name: 'A', phone: '0812 0000 0011', language: 'id' })).toEqual({});
		expect(validateProfile({ name: 'A', phone: '+62 812 000', language: 'en' }).phone).toBeUndefined();
		expect(validateProfile({ name: 'A', phone: '1234567', language: 'id' }).phone).toBe('Nomor telepon tidak valid.');
		expect(validateProfile({ name: 'A', phone: '1'.repeat(16), language: 'id' }).phone).toBe('Nomor telepon tidak valid.');
	});
});

describe('validatePassword', () => {
	it('kosong → semua galat', () => {
		expect(validatePassword({ current: '', next: '', confirm: 'x' })).toEqual({
			current_password: 'Password saat ini wajib diisi.',
			new_password: 'Password minimal 8 karakter.',
			confirm: 'Ulangi password tidak sama.'
		});
	});
	it('baru sama dengan lama', () => {
		expect(validatePassword({ current: 'rahasia123', next: 'rahasia123', confirm: 'rahasia123' })).toEqual({
			new_password: 'Password baru harus berbeda dari password saat ini.'
		});
	});
	it('valid', () => {
		expect(validatePassword({ current: 'lama-12345', next: 'baru-12345', confirm: 'baru-12345' })).toEqual({});
	});
	it('kode email hanya diminta bila diwajibkan', () => {
		const input = { current: 'lama-12345', next: 'baru-12345', confirm: 'baru-12345' };
		expect(validatePassword({ ...input, code: ' ', codeRequired: true })).toEqual({ email_code: 'Masukkan kode yang dikirim ke email Anda.' });
		expect(validatePassword({ ...input, code: '123456', codeRequired: true })).toEqual({});
		expect(validateNewPassword({ next: 'pendek', confirm: 'beda', code: '', codeRequired: true })).toEqual({
			email_code: 'Masukkan kode yang dikirim ke email Anda.',
			new_password: 'Password minimal 8 karakter.',
			confirm: 'Ulangi password tidak sama.'
		});
	});
});

describe('mapApiFields', () => {
	it('mengambil pesan pertama per field', () => {
		expect(
			mapApiFields([
				{ field: 'name', message: 'a' },
				{ field: 'name', message: 'b' },
				{ field: 'phone', message: 'c' }
			])
		).toEqual({ name: 'a', phone: 'c' });
	});
});

describe('describeItem', () => {
	it('ternak', () => {
		expect(describeItem({ type: 'livestock', id: '1', eartag: 'DMB-0142', code: 'AF-DMB-000142', sex: 'male', breed_name: 'Garut', status: 'active' })).toEqual({
			title: 'DMB-0142',
			description: 'AF-DMB-000142 · Jantan · Garut',
			badge: 'Aktif'
		});
	});
	it('invoice dengan dan tanpa uang', () => {
		expect(describeItem({ type: 'invoice', id: '1', number: 'INV-1', customer_name: 'Bu Tini', total_amount: 2800000 }).description).toBe('Bu Tini · Rp 2.800.000');
		expect(describeItem({ type: 'invoice', id: '1', number: 'INV-1', customer_name: 'Bu Tini' }).description).toBe('Bu Tini');
	});
	it('produk dan karkas', () => {
		expect(describeItem({ type: 'meat_product', id: '1', product_name: 'Karkas Domba', stock_number: '00014', warehouse_name: 'Chiller 1', weight_g: 18400 }).description).toBe('No. 00014 · Chiller 1 · 18,4 kg');
		expect(describeItem({ type: 'carcass', id: '1', number: 'KARKAS-1', weight_g: 21600, grade: 'A' }).description).toBe('21,6 kg · Grade A');
	});
	it('jenis tak dikenal tidak menyembunyikan data', () => {
		expect(describeItem({ type: 'baru', id: 'zz', name: 'X' }).title).toBe('X');
	});
});
