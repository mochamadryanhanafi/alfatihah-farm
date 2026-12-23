import { describe, expect, it } from 'vitest';
import { customerBody, customerFromDetail, emptyCustomer } from './customer-form';
import { buildBody, emptyExtraCosts, emptyHeader, isIntent, lineFromDetail, mapFieldErrors, newLine, normalizeQty, parseMoney, sanitizeBody } from './so-form';

describe('parseMoney / normalizeQty', () => {
	it('membaca rupiah bulat', () => {
		expect(parseMoney('150.000')).toBe(150000);
		expect(parseMoney('Rp 1.500')).toBe(1500);
		expect(parseMoney('')).toBeUndefined();
		expect(parseMoney('12,5')).toBeNaN();
	});
	it('jumlah desimal', () => {
		expect(normalizeQty('2,5')).toBe('2.5');
		expect(normalizeQty('abc')).toBe('abc');
	});
});

describe('buildBody', () => {
	const header = { ...emptyHeader('2026-11-26'), customer_id: 'c1' };
	it('membentuk item per jenis; karkas tanpa berat', () => {
		const lines = [
			newLine('livestock', { refId: 'l1', weightKg: '38,5', unitPrice: '50000' }),
			newLine('carcass', { refId: 'k1', lockedWeightG: 21000 }),
			newLine('custom', { description: ' Paket ', qty: '1', unit: '' })
		];
		const b = buildBody({ header, lines, extra: { ...emptyExtraCosts(), shipping_amount: '150.000' }, canMoney: true }) as { items: Record<string, unknown>[]; extra_costs: Record<string, unknown> };
		expect(b.items[0]).toEqual({ type: 'livestock', livestock_id: 'l1', transaction_weight_g: 38500, unit_price: 50000 });
		expect(b.items[1]).toEqual({ type: 'carcass', carcass_id: 'k1' });
		expect(b.items[2]).toEqual({ type: 'custom', description: 'Paket', qty: '1' });
		expect(b.extra_costs).toEqual({ shipping_amount: 150000 });
	});
	it('tanpa finance.view tidak mengirim field 💰', () => {
		const lines = [newLine('livestock', { refId: 'l1', unitPrice: '50000' })];
		const b = buildBody({ header: { ...header, base_price: '100' }, lines, extra: { ...emptyExtraCosts(), shipping_amount: '1' }, canMoney: false });
		expect(JSON.stringify(b)).not.toMatch(/unit_price|base_price|extra_costs/);
	});
	it('harga tidak valid dikirim 0 agar server menolak per baris', () => {
		const b = buildBody({ header, lines: [newLine('service', { refId: 's', unitPrice: 'abc' })], extra: emptyExtraCosts(), canMoney: true }) as { items: { unit_price: number }[] };
		expect(b.items[0].unit_price).toBe(0);
	});
});

describe('sanitizeBody', () => {
	it('membuang field asing dan 💰 tanpa izin', () => {
		const raw = { customer_id: 'c', evil: 1, base_price: 5, items: [{ type: 'livestock', livestock_id: 'l', unit_price: 9, x: 1 }], extra_costs: { shipping_amount: 1 } };
		expect(sanitizeBody(raw, false)).toEqual({ customer_id: 'c', items: [{ type: 'livestock', livestock_id: 'l' }] });
		expect(sanitizeBody(raw, true)).toEqual({ customer_id: 'c', base_price: 5, items: [{ type: 'livestock', livestock_id: 'l', unit_price: 9 }], extra_costs: { shipping_amount: 1 } });
		expect(sanitizeBody([], true)).toBeNull();
	});
	it('intent', () => {
		expect(isIntent('submit')).toBe(true);
		expect(isIntent('hack')).toBe(false);
	});
});

describe('mapFieldErrors', () => {
	it('memetakan items.N.field ke baris', () => {
		const m = mapFieldErrors([
			{ field: 'items.2.unit_price', message: 'Harga harus lebih dari 0.' },
			{ field: 'items.0.livestock_id', message: 'Ternak sudah ada di sales order lain.' },
			{ field: 'customer_id', message: 'Customer wajib dipilih.' },
			{ field: 'items', message: 'Tambahkan minimal satu item.' }
		]);
		expect(m.lines[2].unit_price).toBe('Harga harus lebih dari 0.');
		expect(m.lines[0].livestock_id).toBeDefined();
		expect(m.top.customer_id).toBe('Customer wajib dipilih.');
		expect(m.top.items).toBe('Tambahkan minimal satu item.');
	});
});

describe('lineFromDetail', () => {
	it('harga diisi hanya bila diketik (price_source=item)', () => {
		const it = { type: 'livestock', title: 'DMB-1', subtitle: null, livestock: { id: 'l' }, qty: '1', unit: 'ekor', weight_g: 38500, last_weight_g: 40000, price_unit: 'kg', unit_price: 50000, price_source: 'default' };
		expect(lineFromDetail(it, true)?.unitPrice).toBe('');
		expect(lineFromDetail({ ...it, price_source: 'item' }, true)?.unitPrice).toBe('50000');
		expect(lineFromDetail({ ...it, price_source: 'item' }, false)?.unitPrice).toBe('');
		expect(lineFromDetail(it, true)?.weightKg).toBe('38,5');
	});
	it('jasa: harga bawaan tersimpan dicatat untuk pemberitahuan, tanpa rupiah bila tidak berizin', () => {
		const it = { type: 'service', title: 'Pupuk', subtitle: null, service_id: 's', qty: '100', unit: 'karung', weight_g: null, last_weight_g: null, price_unit: 'karung', unit_price: 15000, price_source: 'default' };
		expect(lineFromDetail(it, true)).toMatchObject({ refId: 's', unit: 'karung', unitPrice: '', savedPrice: 15000 });
		expect(lineFromDetail(it, false)?.savedPrice).toBeNull();
		expect(lineFromDetail({ ...it, price_source: 'item' }, true)).toMatchObject({ unitPrice: '15000', savedPrice: null });
	});
});

describe('customerBody', () => {
	it('trim, kosong → null, version hanya PATCH', () => {
		const v = { ...emptyCustomer(), name: '  Ani ', phone: ' ' };
		expect(customerBody(v)).toMatchObject({ name: 'Ani', phone: null, type: 'retail', is_active: true });
		expect(customerBody(v)).not.toHaveProperty('version');
		expect(customerBody(v, 3)).toHaveProperty('version', 3);
		expect(customerFromDetail({ name: 'A', type: 'retail', is_active: false, phone: null }).phone).toBe('');
	});
});
