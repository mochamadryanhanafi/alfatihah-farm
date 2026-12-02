import { describe, expect, it } from 'vitest';
import {
	EXPENSE_GROUP_LABEL,
	expenseStatusTone,
	label,
	PARTNER_SCHEME_LABEL,
	PERIOD_STATUS_LABEL,
	PRODUCT_GROUP_LABEL,
	REVENUE_STATUS_LABEL
} from './labels';
import { COST_FIELDS, costBody, emptyCost, mapCostError, MSG, parseAmount, validateCost } from './form';
import { inPeriod, periodBounds, rangeText, resolvePeriod } from './period';
import {
	samplePartner,
	samplePartnerClaims,
	samplePartnerLedger,
	samplePartners,
	samplePeriods,
	sampleProfitability,
	sampleRevenues
} from './sample';

const FIN = ['finance.view', 'partner.view'];
const MGR = ['partner.view'];

describe('label', () => {
	it('memetakan enum kontrak dan menampilkan enum tak dikenal apa adanya', () => {
		expect(label(EXPENSE_GROUP_LABEL, 'labor')).toBe('Tenaga Kerja/ABK');
		expect(label(EXPENSE_GROUP_LABEL, 'x_baru')).toBe('x_baru');
		expect(label(REVENUE_STATUS_LABEL, 'void')).toBe('Dibatalkan');
		expect(label(PARTNER_SCHEME_LABEL, 'custody')).toBe('Titip ternak');
		expect(label(PERIOD_STATUS_LABEL, 'closed')).toBe('Ditutup (CLOSED)');
		expect(label(PRODUCT_GROUP_LABEL, 'service')).toBe('Jasa aqiqah & pupuk');
		expect(expenseStatusTone('void')).toBe('danger');
	});
});

describe('parseAmount', () => {
	it('menerima angka bulat dan pemisah ribuan, menolak sisanya', () => {
		expect(parseAmount('275000')).toBe(275000);
		expect(parseAmount('Rp 275.000')).toBe(275000);
		expect(parseAmount('')).toBeNull();
		expect(parseAmount('12,5')).toBeNull();
		expect(parseAmount('abc')).toBeNull();
		expect(parseAmount('-5')).toBeNull();
	});
});

describe('validateCost', () => {
	it('mengembalikan SEMUA galat sekaligus dengan pesan persis kontrak', () => {
		const e = validateCost({ ...emptyCost('2026-11-13'), date: '' });
		expect(e).toEqual({ date: MSG.date, category_id: 'Kategori biaya wajib dipilih.', amount: 'Nominal wajib diisi dan lebih dari 0.' });
	});
	it('nominal 0, terlalu besar, keterangan > 200', () => {
		const ok = { ...emptyCost('2026-11-13'), category_id: 'c1', amount: '1000' };
		expect(validateCost(ok)).toEqual({});
		expect(validateCost({ ...ok, amount: '0' }).amount).toBe('Nominal wajib diisi dan lebih dari 0.');
		expect(validateCost({ ...ok, amount: '1000000000000' }).amount).toBe('Nominal terlalu besar.');
		expect(validateCost({ ...ok, description: 'x'.repeat(201) }).description).toBe('Keterangan maksimal 200 karakter.');
	});
	it('badan permintaan: nominal int, opsional kosong → null', () => {
		const b = costBody({ ...emptyCost('2026-11-13'), category_id: 'c1', amount: 'Rp 275.000', eartag: ' DMB-0142 ' });
		expect(b).toEqual({ date: '2026-11-13', category_id: 'c1', amount: 275000, description: null, eartag: 'DMB-0142', partner_id: null });
		expect(Object.keys(b).sort()).toEqual([...COST_FIELDS].sort());
	});
});

describe('mapCostError', () => {
	const base = { status: 422, requestId: undefined, retryAfter: undefined };
	it('period_closed: banner + galat di field tanggal', () => {
		const m = mapCostError({
			...base,
			code: 'period_closed',
			message: 'Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.',
			fields: [{ field: 'date', code: 'not_allowed', message: 'Harus berada di periode yang masih terbuka.' }]
		});
		expect(m.fields.date).toBe('Harus berada di periode yang masih terbuka.');
		expect(m.banner).toContain('Periode Oktober 2026 sudah ditutup');
	});
	it('reference_not_found: galat di field eartag; field tak dikenal masuk extra', () => {
		const m = mapCostError({
			...base,
			code: 'reference_not_found',
			message: 'Ternak dengan eartag "DMB-9999" tidak ditemukan.',
			fields: [
				{ field: 'eartag', code: 'not_found', message: 'Ternak dengan eartag ini tidak ditemukan.' },
				{ field: 'pen_id', code: 'not_found', message: 'Kandang tidak ditemukan.' }
			]
		});
		expect(m.fields.eartag).toBe('Ternak dengan eartag ini tidak ditemukan.');
		expect(m.extra).toEqual(['Kandang tidak ditemukan.']);
	});
	it('501 tidak berpura-pura berhasil', () => {
		expect(mapCostError({ ...base, status: 501, code: 'not_implemented', message: 'x', fields: [] }).banner).toMatch(/belum tersedia/);
	});
});

describe('resolvePeriod', () => {
	const u = (s: string) => new URL(`http://x/costs${s}`);
	it('bawaan Bulan Ini; nilai asing diabaikan', () => {
		expect(resolvePeriod(u('')).query).toEqual({ period: 'this_month' });
		expect(resolvePeriod(u('?period=zzz')).period).toBe('this_month');
	});
	it('custom sah meneruskan from/to; tak sah kembali ke Bulan Ini + invalid', () => {
		expect(resolvePeriod(u('?period=custom&from=2026-11-01&to=2026-11-13')).query).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-13' });
		const bad = resolvePeriod(u('?period=custom&from=2026-11-20&to=2026-11-13'));
		expect(bad.invalid).toBe(true);
		expect(bad.query).toEqual({ period: 'this_month' });
		expect(resolvePeriod(u('?period=custom')).invalid).toBe(true);
	});
	it('rentang & penyaring tanggal data contoh', () => {
		expect(periodBounds('this_month', '2026-11-26')).toEqual({ from: '2026-11-01', to: '2026-11-30' });
		expect(periodBounds('last_month', '2026-01-10')).toEqual({ from: '2025-12-01', to: '2025-12-31' });
		expect(periodBounds('all', '2026-11-26')).toBeNull();
		expect(inPeriod('2026-10-31', 'this_month', '2026-11-26')).toBe(false);
		expect(rangeText('2026-11-01', '2026-11-01', (d) => d)).toBe('2026-11-01');
	});
});

describe('data contoh', () => {
	it('mitra: manager tidak menerima satu pun nilai rupiah', () => {
		const m = samplePartners(MGR, {});
		expect(JSON.stringify(m)).not.toMatch(/liability_amount/);
		expect(m.items).toHaveLength(3);
		const d = samplePartner('01930000-0000-7000-8000-000000004002', MGR)!;
		expect(d.position?.liability_amount).toBeUndefined();
		expect(d.allowed_actions).not.toContain('view_ledger');
	});
	it('mitra: finance menerima kewajiban dan aksi view_ledger', () => {
		const m = samplePartners(FIN, {});
		expect(m.summary.liability_amount).toBe(59950000);
		expect(samplePartner('01930000-0000-7000-8000-000000004002', FIN)?.allowed_actions).toContain('view_ledger');
		expect(samplePartner('tidak-ada', FIN)).toBeNull();
		expect(samplePartnerLedger('01930000-0000-7000-8000-000000004002')?.summary.entry_count).toBe(4);
	});
	it('mitra: pencarian dan saringan status; klaim tanpa nominal untuk non-finance', () => {
		expect(samplePartners(FIN, { q: 'hasan' }).items.map((p) => p.pic_name)).toEqual(['Hasan']);
		expect(samplePartners(FIN, { status: 'settled' }).items).toHaveLength(1);
		const c = samplePartnerClaims('01930000-0000-7000-8000-000000004002', MGR);
		expect(c.data.every((x) => x.amount === undefined)).toBe(true);
		expect(samplePartnerClaims('lain', FIN).data).toHaveLength(0);
	});
	it('pendapatan: summary mengikuti periode & q tetapi tidak status; void tidak dihitung', () => {
		const all = sampleRevenues({ period: 'all', today: '2026-11-26' });
		const onlyVoid = sampleRevenues({ period: 'all', status: 'void', today: '2026-11-26' });
		expect(onlyVoid.items.every((r) => r.status === 'void')).toBe(true);
		expect(all.summary.posted_count).toBe(all.filteredTotal - onlyVoid.filteredTotal);
		expect(onlyVoid.summary.total_amount).toBe(all.summary.total_amount);
		expect(sampleRevenues({ period: 'this_year', today: '2025-01-01' }).items).toHaveLength(0);
		expect(sampleRevenues({ period: 'all', q: 'tidak-ada-ini', today: '2026-11-26' }).filteredTotal).toBe(0);
	});
	it('profitabilitas: dua tampilan dan keadaan kosong (margin null)', () => {
		expect(sampleProfitability('pen').data.at(-1)?.name.toLowerCase()).toContain('tanpa');
		expect(sampleProfitability('product').data[0].product_group).toBe('live_animal');
		const empty = sampleProfitability('pen', true);
		expect(empty.data).toEqual([]);
		expect(empty.summary.margin_percent).toBeNull();
	});
	it('periode: saringan status dan tahun', () => {
		expect(samplePeriods({}).summary.closed_count).toBe(2);
		expect(samplePeriods({ status: 'open' }).items).toHaveLength(1);
		expect(samplePeriods({ year: '2025' }).items).toHaveLength(0);
	});
});
