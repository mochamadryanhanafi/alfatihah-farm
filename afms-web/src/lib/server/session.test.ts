import { describe, expect, it } from 'vitest';
import { safeNext } from './session';

describe('safeNext', () => {
	it('menerima path internal', () => expect(safeNext('/invoices?status=overdue')).toBe('/invoices?status=overdue'));
	it('menolak URL luar & protocol-relative', () => {
		expect(safeNext('https://evil.example')).toBe('/dashboard');
		expect(safeNext('//evil.example')).toBe('/dashboard');
		expect(safeNext('/\\evil.example')).toBe('/dashboard');
	});
	it('menolak kosong dan loop login/logout', () => {
		expect(safeNext(null)).toBe('/dashboard');
		expect(safeNext('/login')).toBe('/dashboard');
		expect(safeNext('/logout')).toBe('/dashboard');
	});
});
