import { describe, expect, it } from 'vitest';
import { buildLines, gramsToKgInput, kgToGrams } from './weighnote';

describe('weighnote: kg ↔ gram', () => {
	it('mengubah isian kg ke gram bulat', () => {
		expect(kgToGrams('38,5')).toBe(38500);
		expect(kgToGrams('38.5')).toBe(38500);
		expect(kgToGrams(' 40 ')).toBe(40000);
		expect(kgToGrams('0,125')).toBe(125);
	});
	it('kosong/tak valid → 0 (API menolak dengan pesannya)', () => {
		expect(kgToGrams('')).toBe(0);
		expect(kgToGrams('abc')).toBe(0);
		expect(kgToGrams('1,2345')).toBe(0);
		expect(kgToGrams('-5')).toBe(0);
	});
	it('gram → isian kg', () => {
		expect(gramsToKgInput(38500)).toBe('38,5');
		expect(gramsToKgInput(40000)).toBe('40');
		expect(gramsToKgInput(0)).toBe('');
	});
	it('menyusun baris dengan seq berurutan', () => {
		expect(buildLines([' DMB-1 ', 'DMB-2'], ['38,5', ''])).toEqual([
			{ seq: 1, eartag: 'DMB-1', weight_g: 38500 },
			{ seq: 2, eartag: 'DMB-2', weight_g: 0 }
		]);
	});
});
