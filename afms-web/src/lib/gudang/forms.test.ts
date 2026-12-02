import { describe, expect, it } from 'vitest';
import {
	addDaysIso,
	emptyOutput,
	filledOutputs,
	gramsToKgInput,
	jakartaToday,
	mapApiError,
	MSG,
	parseKgToGrams,
	parseQty,
	parseRupiah,
	validateAdjust,
	validateComplete,
	validateLabel,
	validateManual,
	validateMove,
	validateProcess,
	validateReceive,
	validateWeights,
	warningMessages
} from './forms';

describe('parsing isian', () => {
	it('kg → gram, koma/titik, maks. 3 desimal', () => {
		expect(parseKgToGrams('21,9')).toBe(21900);
		expect(parseKgToGrams('21.9 kg')).toBe(21900);
		expect(parseKgToGrams('0,001')).toBe(1);
		expect(parseKgToGrams('9')).toBe(9000);
		expect(parseKgToGrams('1,2345')).toBeNull();
		expect(parseKgToGrams('abc')).toBeNull();
		expect(parseKgToGrams('')).toBeNull();
		expect(parseKgToGrams('-3')).toBeNull();
	});
	it('gram → teks kg', () => {
		expect(gramsToKgInput(21900)).toBe('21,9');
		expect(gramsToKgInput(9000)).toBe('9');
		expect(gramsToKgInput(null)).toBe('');
	});
	it('jumlah desimal & rupiah', () => {
		expect(parseQty('6')).toBe('6');
		expect(parseQty('1,5')).toBe('1.5');
		expect(parseQty('1,555')).toBeNull();
		expect(parseRupiah('Rp 90.000')).toBe(90000);
		expect(parseRupiah('-1')).toBeNull();
		expect(parseRupiah('9,5')).toBeNull();
	});
	it('tanggal: tambah hari & hari ini Jakarta', () => {
		expect(addDaysIso('2026-11-25', 5)).toBe('2026-11-30');
		expect(addDaysIso('2026-12-30', 3)).toBe('2027-01-02');
		// 17:30 UTC = 00:30 WIB hari berikutnya
		expect(jakartaToday(new Date('2026-11-25T17:30:00Z'))).toBe('2026-11-26');
	});
});

describe('validasi simpan (semua galat sekaligus, pesan kontrak)', () => {
	it('bobot potong', () => {
		expect(validateWeights({ live_kg: '', carcass_kg: '' }).errors).toEqual({ live_weight_g: MSG.weights, carcass_weight_g: MSG.weights });
		expect(validateWeights({ live_kg: '40', carcass_kg: '41' }).errors).toEqual({ carcass_weight_g: MSG.carcassOverLive });
		const ok = validateWeights({ live_kg: '40,5', carcass_kg: '20,9' });
		expect(ok.errors).toEqual({});
		expect([ok.live, ok.carcass]).toEqual([40500, 20900]);
	});
	it('selesaikan batch', () => {
		expect(validateComplete({ fee: '-5', note: 'x'.repeat(501) }).errors).toEqual({ service_fee_per_head_amount: MSG.feeNegative, note: MSG.note500 });
		expect(validateComplete({ note: '' })).toEqual({ errors: {}, fee: null });
		expect(validateComplete({ fee: '50.000', note: '' }).fee).toBe(50000);
	});
	it('terima ke cold storage', () => {
		const base = { product_type_id: 'p', received_on: '2026-11-26', recording_mode: 'per_carcass', note: '', carcass_ids: ['a'] };
		expect(validateReceive(base, '2026-11-25', '2026-11-26')).toEqual({});
		expect(validateReceive({ ...base, product_type_id: '', carcass_ids: [], recording_mode: 'x', received_on: '' }, '2026-11-25', '2026-11-26')).toEqual({
			product_type_id: MSG.product,
			received_on: MSG.receivedOn,
			recording_mode: MSG.mode,
			carcass_ids: MSG.pickCarcass
		});
		expect(validateReceive({ ...base, received_on: '2026-11-24' }, '2026-11-25', '2026-11-26').received_on).toBe(MSG.receivedOnRange);
		expect(validateReceive({ ...base, received_on: '2026-11-27' }, '2026-11-25', '2026-11-26').received_on).toBe(MSG.receivedOnRange);
	});
	it('penerimaan manual', () => {
		const v = { product_type_id: 'p', qty: '6', weight_kg: '9,6', received_on: '2026-11-26', expires_on: '', location_id: '', cost_per_kg: '', note: '' };
		expect(validateManual(v, '2026-11-26')).toEqual({});
		const bad = validateManual({ ...v, product_type_id: '', qty: '', weight_kg: '', received_on: '', cost_per_kg: '-1' }, '2026-11-26');
		expect(Object.keys(bad).sort()).toEqual(['cost_per_kg_price', 'product_type_id', 'qty', 'received_on', 'weight_g']);
		expect(validateManual({ ...v, qty: '0', weight_kg: '0' }, '2026-11-26')).toEqual({ qty: MSG.qtyMin, weight_g: MSG.weightMin });
		expect(validateManual({ ...v, expires_on: '2026-11-01' }, '2026-11-26').expires_on).toBe(MSG.expiresRange);
		expect(validateManual({ ...v, received_on: '2026-12-01' }, '2026-11-26').received_on).toBe(MSG.receivedOnFuture);
	});
	it('pindah lokasi & penyesuaian', () => {
		expect(validateMove({ to_location_id: '', note: '' })).toEqual({ to_location_id: MSG.toLocation });
		const a = validateAdjust({ direction: 'decrease', qty_delta: '', weight_kg: '0,6', date: '2026-11-26', reason: 'susut' }, '2026-11-26');
		expect(a.errors).toEqual({});
		expect([a.qty, a.grams]).toEqual(['0', 600]);
		expect(validateAdjust({ direction: 'x', qty_delta: '', weight_kg: '', date: '', reason: '' }, '2026-11-26').errors).toEqual({
			direction: MSG.direction,
			weight_delta_g: MSG.adjustAmount,
			date: MSG.dateRequired,
			reason: MSG.reasonRequired
		});
	});
	it('proses produk: total hasil ≤ bahan, baris kosong diabaikan', () => {
		const out = (p: string, q: string, w: string) => ({ product_type_id: p, qty: q, weight_kg: w, location_id: '' });
		const v = { processed_on: '2026-11-26', input_kg: '9', note: '', outputs: [out('p', '1', '5'), emptyOutput(), emptyOutput()] };
		expect(validateProcess(v, '2026-11-20', 9000, '2026-11-26').errors).toEqual({});
		expect(filledOutputs(v.outputs).map((x) => x.index)).toEqual([0]);
		expect(validateProcess({ ...v, outputs: [out('p', '1', '10')] }, '2026-11-20', 9000, '2026-11-26').errors.outputs).toBe('Total hasil melebihi berat bahan (9 kg). Kurangi berat hasil.');
		expect(validateProcess({ ...v, input_kg: '10' }, '2026-11-20', 9000, '2026-11-26').errors.input_weight_g).toBe(MSG.inputTooLarge);
		expect(validateProcess({ ...v, input_kg: '', outputs: [emptyOutput()] }, '2026-11-20', 9000, '2026-11-26').errors).toMatchObject({ input_weight_g: MSG.inputMin, outputs: MSG.outputsRequired });
		const partial = validateProcess({ ...v, outputs: [out('', '2', '')] }, '2026-11-20', 9000, '2026-11-26').errors;
		expect(Object.keys(partial).sort()).toEqual(['outputs.0.product_type_id', 'outputs.0.weight_g']);
	});
	it('cetak label', () => {
		expect(validateLabel({ ids: [], copies: '9', reason: 'x' }).errors).toEqual({ ids: MSG.pickItem, copies: MSG.copies, reason: MSG.reprintReasonLen });
		expect(validateLabel({ ids: Array(301).fill('a'), copies: '', reason: '' }).errors).toEqual({ ids: MSG.maxLabels });
		expect(validateLabel({ ids: ['a'], copies: '2', reason: 'label rusak' })).toEqual({ errors: {}, copies: 2 });
	});
});

describe('galat API', () => {
	const err = (over: object) => ({ status: 422, code: 'validation_failed', message: 'Data tidak valid.', fields: [], ...over });
	it('pesan API apa adanya; ids.N dan livestock_ids.N digabung per field', () => {
		const m = mapApiError(
			err({ fields: [{ field: 'livestock_ids.0', code: 'not_allowed', message: 'Ternak A tidak tersedia untuk dipotong.' }, { field: 'livestock_ids.2', code: 'not_allowed', message: 'Ternak B tidak tersedia untuk dipotong.' }] }) as never,
			['livestock_ids']
		);
		expect(m.fields).toEqual([{ field: 'livestock_ids', message: 'Ternak A tidak tersedia untuk dipotong. Ternak B tidak tersedia untuk dipotong.' }]);
		expect(m.message).toBe('Data tidak valid.');
	});
	it('field tak dikenal masuk banner; 501 tidak pura-pura berhasil', () => {
		expect(mapApiError(err({ fields: [{ field: 'zzz', code: 'x', message: 'Aneh.' }] }) as never, ['a']).message).toBe('Data tidak valid. Aneh.');
		expect(mapApiError(err({ status: 501 }) as never).message).toMatch(/belum tersedia/);
		expect(mapApiError(err({ fields: [{ field: 'outputs.1.qty', code: 'required', message: 'Jumlah wajib diisi.' }] }) as never, ['note']).fields[0].field).toBe('outputs.1.qty');
	});
	it('warnings → pesan', () => {
		expect(warningMessages([{ code: 'location_over_capacity', message: 'Isi lokasi melebihi kapasitas rak.' }, {}])).toEqual(['Isi lokasi melebihi kapasitas rak.']);
		expect(warningMessages(undefined)).toEqual([]);
	});
});
