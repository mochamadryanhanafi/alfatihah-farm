import { describe, expect, it } from 'vitest';
import { isPeriodKey, jakartaDate, periodRange } from './period';

describe('periodRange', () => {
	it('hari ini', () => expect(periodRange('today', '2026-11-13')).toEqual({ from: '2026-11-13', to: '2026-11-13' }));
	it('minggu ini mulai Senin (13 Nov 2026 = Jumat)', () =>
		expect(periodRange('this_week', '2026-11-13')).toEqual({ from: '2026-11-09', to: '2026-11-15' }));
	it('minggu ini bila hari ini Senin dan Minggu', () => {
		expect(periodRange('this_week', '2026-11-09')).toEqual({ from: '2026-11-09', to: '2026-11-15' });
		expect(periodRange('this_week', '2026-11-15')).toEqual({ from: '2026-11-09', to: '2026-11-15' });
	});
	it('minggu melewati batas bulan', () =>
		expect(periodRange('this_week', '2026-12-01')).toEqual({ from: '2026-11-30', to: '2026-12-06' }));
	it('bulan ini, termasuk Februari kabisat', () => {
		expect(periodRange('this_month', '2026-11-13')).toEqual({ from: '2026-11-01', to: '2026-11-30' });
		expect(periodRange('this_month', '2028-02-10')).toEqual({ from: '2028-02-01', to: '2028-02-29' });
	});
	it('tahun ini', () => expect(periodRange('this_year', '2026-11-13')).toEqual({ from: '2026-01-01', to: '2026-12-31' }));
	it('custom valid dan tidak valid', () => {
		expect(periodRange('custom', '2026-11-13', '2026-11-01', '2026-11-10')).toEqual({ from: '2026-11-01', to: '2026-11-10' });
		expect(periodRange('custom', '2026-11-13', '2026-11-10', '2026-11-01')).toBeNull();
		expect(periodRange('custom', '2026-11-13', 'abc', '2026-11-01')).toBeNull();
		expect(periodRange('custom', '2026-11-13', null, null)).toBeNull();
	});
});

describe('util', () => {
	it('isPeriodKey', () => {
		expect(isPeriodKey('this_month')).toBe(true);
		expect(isPeriodKey('minggu')).toBe(false);
		expect(isPeriodKey(null)).toBe(false);
	});
	it('jakartaDate memakai zona Asia/Jakarta (UTC+7)', () => {
		expect(jakartaDate(new Date('2026-11-12T20:00:00Z'))).toBe('2026-11-13');
		expect(jakartaDate(new Date('2026-11-12T16:59:00Z'))).toBe('2026-11-12');
	});
});
