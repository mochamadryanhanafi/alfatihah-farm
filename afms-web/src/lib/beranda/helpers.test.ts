import { describe, expect, it } from 'vitest';
import { attentionHref, isFieldManager, pickPen } from './helpers';

describe('isFieldManager', () => {
	it('farm.view tanpa finance.view → beranda denah', () => expect(isFieldManager(['farm.*', 'dashboard.view'])).toBe(true));
	it('punya finance.view → tetap Dashboard', () => expect(isFieldManager(['farm.view', 'finance.view'])).toBe(false));
	it('super admin (*) → Dashboard', () => expect(isFieldManager(['*'])).toBe(false));
	it('tanpa farm.view → Dashboard', () => expect(isFieldManager(['dashboard.view', 'invoice.view'])).toBe(false));
});

describe('attentionHref', () => {
	it('tugas terlambat → saringan Terlambat', () =>
		expect(attentionHref({ screen: 'AFMS-704', params: { status: 'overdue' } })).toBe('/tasks?status_group=overdue'));
	it('selisih serah terima → detail', () => expect(attentionHref({ screen: 'AFMS-209', id: 'a/b' })).toBe('/handovers/a%2Fb'));
	it('kandang hampir penuh → detail kandang', () => expect(attentionHref({ screen: 'AFMS-202', id: 'p1' })).toBe('/barns/p1'));
	it('belum ditimbang → penimbangan', () => expect(attentionHref({ screen: 'AFMS-106', params: { tab: 'unweighed' } })).toBe('/weighings'));
	it('tanpa target / layar tak dikenal → null', () => {
		expect(attentionHref(undefined)).toBeNull();
		expect(attentionHref({ screen: 'AFMS-999' })).toBeNull();
	});
});

describe('pickPen', () => {
	const pens = [{ id: 'a' }, { id: 'b' }];
	it('memilih sesuai query', () => expect(pickPen(pens, 'b')?.id).toBe('b'));
	it('tak dikenal → pertama', () => expect(pickPen(pens, 'zzz')?.id).toBe('a'));
	it('kosong → null', () => expect(pickPen([], null)).toBeNull());
});
