import { describe, expect, it } from 'vitest';
import {
	batchStage,
	capacityTone,
	carcassLocationText,
	clampPercent,
	dateQuery,
	daysToExpiryText,
	fillPercent,
	lbl,
	locationText,
	signedGrams,
	signedQty,
	stockNumber,
	stockRowTone,
	BATCH_STATUS_LABEL
} from './labels';

const loc = { id: 'l', code: 'R1-A', warehouse_id: 'w', warehouse_name: 'Chiller 1' };

describe('label & helper gudang', () => {
	it('label enum dan enum tak dikenal apa adanya', () => {
		expect(lbl(BATCH_STATUS_LABEL, 'carcass_recorded')).toBe('Karkas Tercatat');
		expect(lbl(BATCH_STATUS_LABEL, 'baru')).toBe('baru');
	});
	it('tahap stepper diturunkan dari status', () => {
		expect(['scheduled', 'slaughtering', 'carcass_recorded', 'completed', 'cancelled'].map(batchStage)).toEqual([0, 1, 2, 3, -1]);
	});
	it('bar kapasitas: hijau; amber ≥ 75; merah ≥ 90', () => {
		expect([0, 74.9, 75, 89.9, 90, 120].map(capacityTone)).toEqual(['success', 'success', 'warning', 'warning', 'danger', 'danger']);
		expect(clampPercent(150)).toBe(100);
		expect(clampPercent(-3)).toBe(0);
		expect(fillPercent(50, 200)).toBe(25);
		expect(fillPercent(5, 0)).toBe(0);
	});
	it('warna baris LOT: kedaluwarsa merah, ≤ 7 hari amber, habis netral', () => {
		expect(stockRowTone({ weight_g: 100, days_to_expiry: -1 })).toBe('danger');
		expect(stockRowTone({ weight_g: 100, days_to_expiry: 0 })).toBe('warning');
		expect(stockRowTone({ weight_g: 100, days_to_expiry: 7 })).toBe('warning');
		expect(stockRowTone({ weight_g: 100, days_to_expiry: 8 })).toBeNull();
		expect(stockRowTone({ weight_g: 0, days_to_expiry: -9 })).toBeNull();
	});
	it('teks sisa hari', () => {
		expect(daysToExpiryText(-6)).toBe('Lewat 6 hari');
		expect(daysToExpiryText(0)).toBe('Hari ini');
		expect(daysToExpiryText(3)).toBe('3 hari');
	});
	it('lokasi', () => {
		expect(locationText(loc)).toBe('Chiller 1 · R1-A');
		expect(locationText(null)).toBe('Belum ditempatkan');
		expect(carcassLocationText({ status: 'fresh', location: null })).toBe('Belum masuk cold storage');
		expect(carcassLocationText({ status: 'shipped', location: null })).toBe('Tidak di cold storage');
		expect(carcassLocationText({ status: 'stored', location: loc })).toBe('Chiller 1 · R1-A');
	});
	it('nomor stok & selisih bertanda', () => {
		expect(stockNumber('00021')).toBe('No. 00021');
		expect(signedQty('6')).toBe('+6');
		expect(signedQty('-1')).toBe('-1');
		expect(signedGrams(500, (g) => `${g} g`)).toBe('+500 g');
		expect(signedGrams(-500, (g) => `${g} g`)).toBe('-500 g');
	});
	it('query tanggal: wajib berpasangan dan berurutan', () => {
		expect(dateQuery('2026-11-01', '2026-11-13')).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-13' });
		expect(dateQuery('2026-11-01', null)).toEqual({});
		expect(dateQuery('2026-11-14', '2026-11-13')).toEqual({});
		expect(dateQuery('bukan', 'tanggal')).toEqual({});
	});
});
