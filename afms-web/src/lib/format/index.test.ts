import { describe, expect, it } from 'vitest';
import { date, dateTime, rupiah, weight } from './index';

describe('rupiah', () => {
	it('memformat ribuan', () => {
		expect(rupiah(3850000)).toBe('Rp 3.850.000');
		expect(rupiah(0)).toBe('Rp 0');
		expect(rupiah(999)).toBe('Rp 999');
	});
	it('negatif', () => expect(rupiah(-1000)).toBe('-Rp 1.000'));
	it('menolak pecahan', () => expect(() => rupiah(10.5)).toThrow());
});

describe('weight', () => {
	it('gram → kg dengan koma', () => {
		expect(weight(38500)).toBe('38,5 kg');
		expect(weight(38000)).toBe('38 kg');
		expect(weight(1250)).toBe('1,3 kg');
	});
	it('pemisah ribuan', () => {
		expect(weight(12118400)).toBe('12.118,4 kg');
		expect(weight(1000000)).toBe('1.000 kg');
		expect(weight(999960)).toBe('1.000 kg');
		expect(weight(-1500000)).toBe('-1.500 kg');
		expect(weight(0)).toBe('0 kg');
	});
});

describe('date', () => {
	it('tanggal kalender', () => expect(date('2026-11-13')).toBe('13 Nov 2026'));
	it('Agustus = Agt', () => expect(date('2026-08-01')).toBe('1 Agt 2026'));
	it('ISO ke zona Jakarta', () => expect(date('2026-11-12T20:00:00Z')).toBe('13 Nov 2026'));
});

describe('dateTime', () => {
	it('tanggal + jam titik', () => expect(dateTime('2026-11-13T03:42:00Z')).toBe('13 Nov 2026 10.42'));
	it('offset +07:00', () => expect(dateTime('2026-11-13T10:42:00+07:00')).toBe('13 Nov 2026 10.42'));
});

import { bucketLabel, percent } from './index';

describe('percent', () => {
	it('koma desimal, maksimal satu desimal', () => {
		expect(percent(48.64)).toBe('48,6%');
		expect(percent(27)).toBe('27%');
		expect(percent(87.7)).toBe('87,7%');
		expect(percent(0)).toBe('0%');
	});
});

describe('bucketLabel', () => {
	it('bulan dan hari', () => {
		expect(bucketLabel('2026-11')).toBe('Nov 2026');
		expect(bucketLabel('2026-11-03')).toBe('3 Nov');
		expect(bucketLabel('2026-08-15')).toBe('15 Agt');
	});
});
