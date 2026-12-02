import { describe, expect, it } from 'vitest';
import { bankAccountBody, checkReason, fieldMap, nullIfBlank, parseSignedAmount, periodKey, REASON_REQUIRED, REASON_TOO_LONG } from './act';
import { ADJUSTMENT_KIND_LABEL, ADJUSTMENT_STATUS_LABEL, adjustmentStatusTone, label } from './labels';
import {
	buildClaim,
	buildContractCreate,
	buildContractUpdate,
	buildManualLines,
	buildPay,
	buildRatio,
	buildSettlement,
	MSG,
	reasonError
} from './partner-actions';
import { emptyPartner, partnerBody, partnerFieldErrors, partnerValues } from './partner-form';

const getter = (m: Record<string, string>) => (k: string) => m[k] ?? '';

describe('alasan aksi (07 §5.1)', () => {
	it('minimal 5, maksimal 500 setelah trim', () => {
		expect(checkReason('')).toBe(REASON_REQUIRED);
		expect(checkReason('  abcd ')).toBe(REASON_REQUIRED);
		expect(checkReason('abcde')).toBeNull();
		expect(checkReason('x'.repeat(500))).toBeNull();
		expect(checkReason('x'.repeat(501))).toBe(REASON_TOO_LONG);
	});
	it('reasonError memetakan ke nama field', () => {
		expect(reasonError(getter({ reason: 'ab' }))).toEqual({ reason: REASON_REQUIRED });
		expect(reasonError(getter({ reason: 'alasan cukup' }))).toEqual({});
	});
});

describe('parseSignedAmount', () => {
	it('membaca rupiah bulat bertanda', () => {
		expect(parseSignedAmount('275000')).toBe(275000);
		expect(parseSignedAmount('Rp 275.000')).toBe(275000);
		expect(parseSignedAmount('-150.000')).toBe(-150000);
		expect(parseSignedAmount('- Rp 1.500')).toBe(-1500);
		expect(parseSignedAmount('12,5')).toBeNull();
		expect(parseSignedAmount('')).toBeNull();
		expect(parseSignedAmount('abc')).toBeNull();
	});
});

describe('helper umum', () => {
	it('fieldMap: pesan pertama per field menang', () => {
		expect(
			fieldMap({
				fields: [
					{ field: 'a', code: 'x', message: 'satu' },
					{ field: 'a', code: 'y', message: 'dua' },
					{ field: 'b', code: 'x', message: 'tiga' }
				]
			})
		).toEqual({ a: 'satu', b: 'tiga' });
	});
	it('periodKey', () => {
		expect(periodKey('2026', '5')).toBe('2026-05');
		expect(periodKey('2026', '12')).toBe('2026-12');
		expect(periodKey('26', '5')).toBeNull();
		expect(periodKey('2026', '13')).toBeNull();
		expect(periodKey('2026', '')).toBeNull();
	});
	it('nullIfBlank dan bankAccountBody', () => {
		expect(nullIfBlank('  ')).toBeNull();
		expect(nullIfBlank(' a ')).toBe('a');
		expect(bankAccountBody('', ' ', '')).toBeNull();
		expect(bankAccountBody('BCA', '123', 'Budi')).toEqual({ bank_name: 'BCA', account_number: '123', account_holder: 'Budi' });
	});
});

describe('form mitra', () => {
	it('badan POST: opsional kosong → null, rekening kosong → null', () => {
		const v = { ...emptyPartner(), name: ' Pak Budi ', scheme: 'custody' };
		expect(partnerBody(v, { includeScheme: true })).toEqual({
			name: 'Pak Budi',
			scheme: 'custody',
			pic_name: null,
			phone: null,
			email: null,
			address: null,
			notes: null,
			bank_account: null
		});
	});
	it('badan PATCH tanpa skema bila tidak diminta', () => {
		const body = partnerBody({ ...emptyPartner(), name: 'A', scheme: 'custody' }, { includeScheme: false });
		expect('scheme' in body).toBe(false);
	});
	it('galat bank_account.* dipetakan ke nama field formulir', () => {
		expect(partnerFieldErrors({ 'bank_account.account_number': 'Nomor rekening tidak valid.', name: 'Nama mitra wajib diisi.', 'tak.dikenal': 'x' })).toEqual({
			account_number: 'Nomor rekening tidak valid.',
			name: 'Nama mitra wajib diisi.'
		});
	});
	it('partnerValues membaca field detail yang ada saja', () => {
		const v = partnerValues({ id: '1', name: 'A', status: 'active', scheme: 'custody', pic_name: null, active_livestock_count: 0, pen_names: [] });
		expect(v).toMatchObject({ name: 'A', scheme: 'custody', pic_name: '', phone: '', bank_name: '' });
	});
});

describe('kontrak', () => {
	const all = (m: Record<string, string[]>) => (k: string) => m[k] ?? [];
	it('rasio harus berjumlah 100', () => {
		const errs: Record<string, string> = {};
		expect(buildRatio(getter({ ratio_first: '60', ratio_second: '40' }), errs)).toEqual({ first: 60, second: 40 });
		expect(errs).toEqual({});
		expect(buildRatio(getter({ ratio_first: '60', ratio_second: '30' }), errs)).toBeNull();
		expect(errs.share_ratio).toBe(MSG.ratioSum);
		const e2: Record<string, string> = {};
		expect(buildRatio(getter({}), e2)).toBeNull();
		expect(e2).toEqual({});
	});
	it('buat kontrak bagi hasil tanpa rasio → galat; titip ternak tidak mengirim rasio', () => {
		expect(buildContractCreate(getter({ start_date: '2026-11-01', end_date: '2026-12-31' }), all({}), true).errors.share_ratio).toBe(MSG.ratioSum);
		const ok = buildContractCreate(getter({ start_date: '2026-11-01', end_date: '2026-12-31', ratio_first: '70', ratio_second: '30' }), all({ livestock_ids: ['a', 'b'] }), true);
		expect(ok.errors).toEqual({});
		expect(ok.body).toMatchObject({ share_ratio: { first: 70, second: 30 }, livestock_ids: ['a', 'b'] });
		const custody = buildContractCreate(getter({ start_date: '2026-11-01', end_date: '2026-12-31', ratio_first: '70', ratio_second: '30' }), all({}), false);
		expect('share_ratio' in custody.body).toBe(false);
	});
	it('ubah kontrak hanya mengirim yang berubah', () => {
		const base = { end_date: '2026-12-31', orig_end_date: '2026-12-31', note: 'x', orig_note: 'x', ratio_first: '60', ratio_second: '40', orig_ratio_first: '60', orig_ratio_second: '40' };
		expect(buildContractUpdate(getter(base), all({}), true).body).toEqual({});
		expect(buildContractUpdate(getter({ ...base, end_date: '2027-01-31' }), all({}), true).body).toEqual({ end_date: '2027-01-31' });
		expect(buildContractUpdate(getter({ ...base, ratio_first: '50', ratio_second: '50' }), all({}), true).body).toEqual({ share_ratio: { first: 50, second: 50 } });
		expect(buildContractUpdate(getter({ ...base, note: '' }), all({}), false).body).toEqual({ note: null });
		expect(buildContractUpdate(getter(base), all({ add_livestock_ids: ['z'] }), false).body).toEqual({ add_livestock_ids: ['z'] });
	});
});

describe('klaim dan pembayaran settlement', () => {
	it('nominal klaim harus > 0 (pesan kontrak)', () => {
		expect(buildClaim(getter({ amount: '' })).errors.amount).toBe(MSG.claimAmount);
		expect(buildClaim(getter({ amount: '0' })).errors.amount).toBe(MSG.claimAmount);
		expect(buildClaim(getter({ amount: '-5' })).errors.amount).toBe(MSG.claimAmount);
		const ok = buildClaim(getter({ kind: 'other', direction: 'increase', amount: 'Rp 250.000', date: '2026-11-20', description: ' uji ' }));
		expect(ok.errors).toEqual({});
		expect(ok.body).toMatchObject({ kind: 'other', direction: 'increase', amount: 250000, description: 'uji', contract_id: null, livestock_id: null });
	});
	it('pembayaran settlement', () => {
		expect(buildPay(getter({ amount: 'x' })).errors.amount).toBe(MSG.payAmount);
		expect(buildPay(getter({ amount: '100000', method: 'cash', payment_date: '2026-11-26' })).body).toMatchObject({ amount: 100000, method: 'cash' });
	});
});

describe('settlement', () => {
	it('baris manual: kosong dilewati, nominal tak terbaca → 0 (API yang menolak)', () => {
		expect(buildManualLines(['', 'Potongan'], ['', '-100.000'])).toEqual([{ description: 'Potongan', amount: -100000 }]);
		expect(buildManualLines(['A'], ['abc'])).toEqual([{ description: 'A', amount: 0 }]);
		expect(buildManualLines([], [])).toEqual([]);
	});
	it('badan pratinjau tanpa catatan, buat dengan catatan', () => {
		const g = getter({ contract_id: 'c1', period_from: '2026-11-01', period_to: '2026-11-20', note: ' n ' });
		const none = (_: string) => [] as string[];
		expect('note' in buildSettlement(g, none, false).body).toBe(false);
		expect(buildSettlement(g, none, true).body).toMatchObject({ contract_id: 'c1', note: 'n' });
	});
});

describe('label adjustment', () => {
	it('label dan nada', () => {
		expect(label(ADJUSTMENT_KIND_LABEL, 'expense_correction')).toBe('Koreksi Biaya');
		expect(label(ADJUSTMENT_STATUS_LABEL, 'pending')).toBe('Menunggu');
		expect(label(ADJUSTMENT_STATUS_LABEL, 'tak_dikenal')).toBe('tak_dikenal');
		expect(adjustmentStatusTone('approved')).toBe('success');
		expect(adjustmentStatusTone('rejected')).toBe('danger');
		expect(adjustmentStatusTone('pending')).toBe('warning');
	});
});
