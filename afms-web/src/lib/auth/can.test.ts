import { describe, expect, it } from 'vitest';
import { can, canOrOpen } from './can';

describe('can', () => {
	it('* mencakup semuanya', () => expect(can(['*'], 'finance.view')).toBe(true));
	it('domain.* mencakup aksi domain itu saja', () => {
		expect(can(['livestock.*'], 'livestock.view')).toBe(true);
		expect(can(['livestock.*'], 'livestockx.view')).toBe(false);
		expect(can(['livestock.*'], 'weighing.view')).toBe(false);
	});
	it('izin persis', () => {
		expect(can(['finance.view'], 'finance.view')).toBe(true);
		expect(can(['finance.view'], 'finance.manage')).toBe(false);
	});
	it('daftar kosong menolak', () => expect(can([], 'dashboard.view')).toBe(false));
	it('izin tak ditentukan = terbuka bagi yang login', () => expect(canOrOpen([], undefined)).toBe(true));
});
