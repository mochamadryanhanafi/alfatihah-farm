import { describe, expect, it } from 'vitest';
import { buildReviseBody, currentFees, feeRows, parseRupiah } from './revise';
import type { InvoiceDetail } from './types';

const inv = {
	due_date: '2026-12-09',
	customer_po: null,
	ship_date: null,
	ship_address: 'Jl. Contoh',
	extra_costs: [{ kind: 'shipping', amount: 150000, note: 'antar' }],
	items: [{ seq: 1, id: 'row-1', title: 'Jasa', unit_price: 150000 }]
} as unknown as InvoiceDetail;

const form = (o: Record<string, string>) => (n: string) => o[n] ?? '';
const base = { reason: ' koreksi tanggal ', due_date: '2026-12-09', customer_po: '', ship_date: '', ship_address: 'Jl. Contoh', fee_shipping_amount: '150000', fee_shipping_note: 'antar', item_0_price: '150000' };

describe('revise invoice', () => {
	it('parseRupiah', () => {
		expect(parseRupiah('1.500.000')).toBe(1500000);
		expect(parseRupiah('')).toBeNull();
		expect(parseRupiah('12a')).toBe(-1);
	});
	it('tanpa perubahan: hanya alasan (dan version bila ada)', () => {
		expect(buildReviseBody(inv, form(base), true, true)).toEqual({ reason: 'koreksi tanggal' });
		expect(buildReviseBody({ ...inv, version: 4 }, form(base), true, true)).toEqual({ reason: 'koreksi tanggal', version: 4 });
	});
	it('hanya field yang berubah dikirim', () => {
		const b = buildReviseBody(inv, form({ ...base, due_date: '2026-12-20', customer_po: 'PO-9' }), true, true);
		expect(b).toEqual({ reason: 'koreksi tanggal', due_date: '2026-12-20', customer_po: 'PO-9' });
	});
	it('menghapus nilai → null', () => {
		const b = buildReviseBody(inv, form({ ...base, ship_address: '' }), false, false);
		expect(b.ship_address).toBeNull();
	});
	it('harga berubah → seluruh baris dengan id', () => {
		const b = buildReviseBody(inv, form({ ...base, item_0_price: '160000' }), true, true);
		expect(b.items).toEqual([{ id: 'row-1', unit_price: 160000 }]);
	});
	it('biaya tambahan berubah → daftar pengganti urut kind', () => {
		const b = buildReviseBody(inv, form({ ...base, fee_chiller_amount: '50000', fee_chiller_note: 'rute' }), false, true);
		expect(b.extra_costs).toEqual([
			{ kind: 'shipping', amount: 150000, note: 'antar' },
			{ kind: 'chiller', amount: 50000, note: 'rute' }
		]);
	});
	it('nominal biaya tak valid tetap dikirim agar API menolak', () => {
		const b = buildReviseBody(inv, form({ ...base, fee_shipping_amount: 'abc' }), false, true);
		expect(b.extra_costs).toEqual([{ kind: 'shipping', amount: -1, note: 'antar' }]);
	});
	it('feeRows melewati baris tanpa nominal; currentFees mengisi semua kind', () => {
		expect(feeRows(form({ fee_other_amount: '0' }))).toEqual([{ kind: 'other', amount: 0, note: '' }]);
		expect(Object.keys(currentFees(inv))).toHaveLength(5);
		expect(currentFees(inv).shipping).toEqual({ amount: '150000', note: 'antar' });
	});
});
