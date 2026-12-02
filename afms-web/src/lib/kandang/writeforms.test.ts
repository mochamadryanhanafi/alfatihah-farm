import { describe, expect, it } from 'vitest';
import { failStatus, jakartaToday, mapApiFail, parseDecimal, parseRupiah, validateReason } from './formkit';
import {
	adjustBody,
	emptyPurchase,
	isPurchaseField,
	purchaseBody,
	purchaseFieldRename,
	sentRowIndexes,
	usageBody,
	validateAdjust,
	validateMarkPaid,
	validatePurchase,
	validateUsage,
	type PurchaseValues
} from './stockforms';
import { parseEartags, receiveBody, transferStepIndex, validateComplete, validateReceive } from './transferforms';

const TODAY = '2026-11-26';

describe('formkit', () => {
	it('parseDecimal menerima koma/titik dan menolak > 3 desimal', () => {
		expect(parseDecimal('2,5')).toBe('2.5');
		expect(parseDecimal(' 10 ')).toBe('10');
		expect(parseDecimal('007.50')).toBe('7.50');
		expect(parseDecimal('1.2345')).toBeNull();
		expect(parseDecimal('-1')).toBeNull();
		expect(parseDecimal('')).toBeNull();
		expect(parseDecimal('abc')).toBeNull();
	});
	it('parseRupiah', () => {
		expect(parseRupiah('Rp 6.000')).toBe(6000);
		expect(parseRupiah('6000')).toBe(6000);
		expect(parseRupiah('6.5')).toBe(65); // titik = pemisah ribuan id-ID
		expect(parseRupiah('abc')).toBeNull();
	});
	it('jakartaToday memakai zona Asia/Jakarta', () => {
		expect(jakartaToday(new Date('2026-11-25T18:00:00Z'))).toBe('2026-11-26');
		expect(jakartaToday(new Date('2026-11-25T16:00:00Z'))).toBe('2026-11-25');
	});
	it('validateReason: wajib, maksimal 200', () => {
		expect(validateReason('  ')).toBe('Alasan wajib diisi.');
		expect(validateReason('ok')).toBeNull();
		expect(validateReason('x'.repeat(201))).toMatch(/maksimal 200/);
	});
	it('mapApiFail memetakan field dan menyisakan sisanya di extra; pesan apa adanya', () => {
		const m = mapApiFail(
			{ status: 422, code: 'validation_failed', message: 'Ada jumlah yang melebihi stok.', fields: [{ field: 'qty', code: 'x', message: 'Stok tidak cukup.' }, { field: 'zzz', code: 'x', message: 'Lain.' }] },
			(f) => f === 'qty'
		);
		expect(m).toEqual({ banner: 'Ada jumlah yang melebihi stok.', errors: { qty: 'Stok tidak cukup.' }, extra: ['Lain.'] });
	});
	it('failStatus: jaringan (0) → 503', () => {
		expect(failStatus({ status: 0, code: 'network', message: '', fields: [] })).toBe(503);
		expect(failStatus({ status: 409, code: 'stale_version', message: '', fields: [] })).toBe(409);
	});
});

describe('penyesuaian & pemakaian stok', () => {
	it('validateAdjust: semua galat sekaligus dengan pesan kontrak', () => {
		expect(validateAdjust({ date: '', physical_qty: '', reason: '' }, TODAY)).toEqual({
			date: 'Tanggal wajib diisi.',
			physical_qty: 'Stok fisik wajib diisi.',
			reason: 'Alasan penyesuaian wajib diisi.'
		});
		expect(validateAdjust({ date: '2026-11-27', physical_qty: '1', reason: 'a' }, TODAY).date).toBe('Tanggal tidak boleh melewati hari ini.');
		expect(validateAdjust({ date: TODAY, physical_qty: '0', reason: 'a' }, TODAY)).toEqual({}); // fisik 0 sah
	});
	it('adjustBody membawa system_qty dari server', () => {
		expect(adjustBody({ date: TODAY, physical_qty: '32,5', reason: ' cek ' }, '35')).toEqual({ date: TODAY, system_qty: '35', physical_qty: '32.5', reason: 'cek' });
	});
	it('validateUsage + usageBody', () => {
		expect(validateUsage({ qty: '0', date: TODAY, pen_id: '', notes: '' }, TODAY)).toEqual({ qty: 'Jumlah dipakai wajib diisi.', pen_id: 'Pilih kandang untuk alokasi pemakaian.' });
		expect(usageBody({ qty: '2', date: TODAY, pen_id: 'p', notes: '' }, 'u1')).toEqual({ qty: '2', date: TODAY, pen_id: 'p', officer_id: 'u1', notes: null });
	});
	it('validateMarkPaid: kosong = hari ini (server); masa depan ditolak', () => {
		expect(validateMarkPaid('', TODAY)).toEqual({});
		expect(validateMarkPaid('2026-12-01', TODAY).paid_date).toBe('Tanggal bayar tidak boleh melewati hari ini.');
	});
});

describe('pembelian persediaan', () => {
	const ok = (over: Partial<PurchaseValues> = {}): PurchaseValues => ({
		...emptyPurchase(TODAY),
		rows: [{ item_id: 'i1', qty: '10', input_unit: 'package', unit_price: '6.000' }],
		...over
	});
	it('lolos & badan: tanpa total, harga per satuan dasar, paid_date hanya bila paid', () => {
		expect(validatePurchase(ok(), TODAY)).toEqual({});
		const b = purchaseBody(ok(), 'u1') as Record<string, unknown>;
		expect(b.pic_id).toBe('u1');
		expect(b.paid_date).toBeUndefined();
		expect(b.total_amount).toBeUndefined();
		expect(b.items).toEqual([{ item_id: 'i1', qty: '10', input_unit: 'package', unit_price: 6000 }]);
		expect((purchaseBody(ok({ payment_status: 'paid', paid_date: TODAY }), 'u1') as Record<string, unknown>).paid_date).toBe(TODAY);
	});
	it('semua galat sekaligus dengan pesan kontrak', () => {
		const e = validatePurchase({ ...emptyPurchase(''), delivery_date: '', payment_status: '' }, TODAY);
		expect(e).toMatchObject({
			delivery_date: 'Tanggal kirim wajib diisi.',
			payment_status: 'Status bayar wajib dipilih.',
			'items.0.item_id': 'Item wajib dipilih.',
			'items.0.qty': 'Jumlah wajib diisi.',
			'items.0.unit_price': 'Harga satuan wajib diisi.'
		});
		expect(validatePurchase(ok({ payment_status: 'paid' }), TODAY).paid_date).toBe('Tanggal bayar wajib diisi.');
	});
	it('baris kosong diabaikan kecuali satu-satunya; indeks galat dipetakan ke baris asli', () => {
		const rows = [
			{ item_id: '', qty: '', input_unit: 'base', unit_price: '' },
			{ item_id: 'i1', qty: '1', input_unit: 'base', unit_price: '10' }
		];
		expect(sentRowIndexes(rows)).toEqual([1]);
		expect(validatePurchase(ok({ rows }), TODAY)).toEqual({});
		const rn = purchaseFieldRename([1]);
		expect(rn('items.0.qty')).toBe('items.1.qty');
		expect(rn('delivery_date')).toBe('delivery_date');
		expect(isPurchaseField('items.1.qty')).toBe(true);
		expect(isPurchaseField('items.1.zzz')).toBe(false);
	});
	it('item ganda ditolak di klien', () => {
		const rows = [
			{ item_id: 'i1', qty: '1', input_unit: 'base', unit_price: '10' },
			{ item_id: 'i1', qty: '1', input_unit: 'base', unit_price: '10' }
		];
		expect(validatePurchase(ok({ rows }), TODAY)['items.1.item_id']).toBeDefined();
	});
});

describe('penerimaan & penyelesaian mutasi', () => {
	it('parseEartags: huruf besar, tanpa duplikat, pemisah beragam', () => {
		expect(parseEartags('dmb-0091, DMB-0091\ndmb-0092;dmb-0093  ')).toEqual(['DMB-0091', 'DMB-0092', 'DMB-0093']);
		expect(parseEartags('  ')).toEqual([]);
	});
	it('validateReceive: minimal satu ternak; tanggal tidak sebelum mutasi / masa depan; catatan ≤ 255', () => {
		const base = { livestock_ids: [], eartags: '', received_date: '', note: '' };
		expect(validateReceive(base, '2026-11-20', TODAY)).toEqual({ livestock_ids: 'Pilih atau scan minimal satu ternak.' });
		expect(validateReceive({ ...base, livestock_ids: ['a'], received_date: '2026-11-01' }, '2026-11-20', TODAY).received_date).toBe('Tanggal terima tidak boleh sebelum tanggal mutasi.');
		expect(validateReceive({ ...base, eartags: 'x', received_date: '2026-12-01' }, '2026-11-20', TODAY).received_date).toMatch(/melewati hari ini/);
		expect(validateReceive({ ...base, eartags: 'x', note: 'n'.repeat(256) }, '2026-11-20', TODAY).note).toBe('Catatan terlalu panjang.');
		expect(validateReceive({ ...base, eartags: 'x' }, '2026-11-20', TODAY)).toEqual({});
	});
	it('receiveBody menggabungkan ids + eartags, mengabaikan yang kosong', () => {
		expect(receiveBody({ livestock_ids: ['a'], eartags: 'dmb-1 dmb-2', received_date: '', note: '' })).toEqual({ livestock_ids: ['a'], eartags: ['DMB-1', 'DMB-2'], note: null });
	});
	it('validateComplete ≤ 500', () => {
		expect(validateComplete('x'.repeat(501))).toEqual({ note: 'Catatan terlalu panjang.' });
		expect(validateComplete('')).toEqual({});
	});
	it('stepper mengikuti status', () => {
		expect(transferStepIndex('sent')).toBe(1);
		expect(transferStepIndex('received')).toBe(2);
		expect(transferStepIndex('completed')).toBe(4);
		expect(transferStepIndex('recorded')).toBe(4);
	});
});
