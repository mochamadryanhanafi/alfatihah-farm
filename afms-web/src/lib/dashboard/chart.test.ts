import { describe, expect, it } from 'vitest';
import { arcPath, compactRupiah, donutArcs, niceMax, ticks } from './chart';

describe('niceMax', () => {
	it('membulatkan ke 1/2/2.5/5/10 × 10^n', () => {
		expect(niceMax(136_000_000)).toBe(200_000_000);
		expect(niceMax(175_000_000)).toBe(200_000_000);
		expect(niceMax(210)).toBe(250);
		expect(niceMax(7)).toBe(10);
		expect(niceMax(5)).toBe(5);
		expect(niceMax(16)).toBe(20);
	});
	it('nol/negatif → 1', () => {
		expect(niceMax(0)).toBe(1);
		expect(niceMax(-3)).toBe(1);
	});
});

describe('ticks', () => {
	it('membagi rata', () => expect(ticks(200, 4)).toEqual([0, 50, 100, 150, 200]));
});

describe('donutArcs', () => {
	it('total 2π, berurutan', () => {
		const arcs = donutArcs([1, 1, 2]);
		expect(arcs[0][0]).toBe(0);
		expect(arcs[2][1]).toBeCloseTo(Math.PI * 2);
		expect(arcs[1][0]).toBeCloseTo(arcs[0][1]);
	});
	it('semua nol → kosong; nilai negatif dianggap nol', () => {
		expect(donutArcs([0, 0])).toEqual([]);
		expect(donutArcs([-5, 5])[0]).toEqual([0, 0]);
	});
});

describe('arcPath', () => {
	it('menghasilkan path tertutup untuk irisan dan lingkaran penuh', () => {
		expect(arcPath(50, 50, 40, 25, [0, Math.PI / 2])).toMatch(/^M.*Z$/);
		expect(arcPath(50, 50, 40, 25, [0, Math.PI * 2])).toMatch(/^M.*Z$/);
	});
});

describe('compactRupiah', () => {
	it('ringkas', () => {
		expect(compactRupiah(136_000_000)).toBe('136 jt');
		expect(compactRupiah(1_250_000_000)).toBe('1,25 M');
		expect(compactRupiah(2_500)).toBe('2,5 rb');
		expect(compactRupiah(-17_000_000)).toBe('-17 jt');
		expect(compactRupiah(0)).toBe('0');
	});
});
