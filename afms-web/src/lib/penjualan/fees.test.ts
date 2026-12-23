import { describe, expect, it } from 'vitest';
import { EXTRA_COST_LABEL } from '../sales-docs/labels';
import { FEE_KINDS, parseRupiah } from '../sales-docs/revise';
import { EXTRA_COST_KIND, feeName, isLowFee, lowFeeMessage, lowFeeMessages } from './fees';
import { EXTRA_COST_KIND as FROM_LABELS } from './labels';
import { parseMoney } from './so/so-form';

describe('biaya tambahan', () => {
	it('satu sumber nama, sesuai kontrak 05 §3', () => {
		expect(EXTRA_COST_LABEL).toBe(EXTRA_COST_KIND);
		expect(FROM_LABELS).toBe(EXTRA_COST_KIND);
		expect(FEE_KINDS.map((k) => EXTRA_COST_KIND[k])).toEqual(['Ongkir', 'Biaya chiller', 'Biaya driver', 'Biaya driver di luar jam kerja', 'Biaya lainnya']);
	});
	it('keterangan ditulis dalam kurung seperti di PDF', () => {
		expect(feeName('other', ' vhs ')).toBe('Biaya lainnya (vhs)');
		expect(feeName('other', null)).toBe('Biaya lainnya');
		expect(feeName('driver')).toBe('Biaya driver');
	});
	it('peringatan hanya untuk 1–999 rupiah', () => {
		for (const n of [1, 150, 999]) expect(isLowFee(n), String(n)).toBe(true);
		for (const n of [0, -1, 1000, 1248, 150000, null, undefined, Number.NaN]) expect(isLowFee(n), String(n)).toBe(false);
	});
	it('dibaca dari isian kedua form', () => {
		expect(isLowFee(parseMoney('150'))).toBe(true);
		expect(isLowFee(parseMoney('150.000'))).toBe(false);
		expect(isLowFee(parseMoney('abc'))).toBe(false);
		expect(isLowFee(parseRupiah('999'))).toBe(true);
		expect(isLowFee(parseRupiah(''))).toBe(false);
	});
	it('pesan sama dengan API; tanpa amount (tanpa finance.view) tidak ada peringatan', () => {
		expect(lowFeeMessage('shipping')).toBe('Ongkir di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol.');
		expect(lowFeeMessages([{ kind: 'shipping', amount: 150 }, { kind: 'chiller', amount: 1248 }, { kind: 'other' }])).toEqual([lowFeeMessage('shipping')]);
		expect(lowFeeMessages(undefined)).toEqual([]);
	});
	it('hasil hitung Lampiran Chiller memakai saran lampiran; nominal yang sudah diketik ulang tidak', () => {
		const msg = 'Biaya chiller di bawah Rp 1.000. Periksa lagi jarak, jam, dan tarif di Template Dokumen.';
		const ch = { chiller_amount: 150, overtime_amount: 0 };
		expect(lowFeeMessages([{ kind: 'chiller', amount: 150 }, { kind: 'shipping', amount: 150 }], ch)).toEqual([msg, lowFeeMessage('shipping')]);
		expect(lowFeeMessages([{ kind: 'chiller', amount: 151 }], ch)).toEqual([lowFeeMessage('chiller')]);
		expect(lowFeeMessages([{ kind: 'chiller', amount: 150 }], null)).toEqual([lowFeeMessage('chiller')]);
	});
});
