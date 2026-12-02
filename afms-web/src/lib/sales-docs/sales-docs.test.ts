import { describe, expect, it } from 'vitest';
import {
	docHref,
	docStatusTone,
	INVOICE_STATUS_LABEL,
	label,
	PAYMENT_METHOD_LABEL,
	PAYMENT_STATUS_LABEL,
	RECEIPT_STATUS_LABEL
} from './labels';
import { paymentBody, parseAmount, validatePayment, type PaymentInput } from './payment-form';
import {
	MONEY_KEYS,
	sampleInvoice,
	sampleInvoices,
	sampleOpenInvoices,
	samplePayment,
	samplePayments,
	sampleReceipt,
	sampleReceipts,
	stripMoney
} from './sample';

const FINANCE = ['invoice.*', 'payment.*', 'finance.*'];
const MANAGEMENT = ['invoice.view', 'payment.view', 'finance.view'];
const NO_MONEY = ['invoice.view', 'payment.view']; // izin lihat tanpa finance.view

/** Semua kunci uang yang ditemukan di pohon JSON. */
function moneyKeys(o: unknown, found: string[] = []): string[] {
	if (Array.isArray(o)) o.forEach((x) => moneyKeys(x, found));
	else if (o && typeof o === 'object')
		for (const [k, v] of Object.entries(o)) {
			if (MONEY_KEYS.has(k)) found.push(k);
			moneyKeys(v, found);
		}
	return found;
}

describe('label enum', () => {
	it('memetakan enum kontrak ke label Indonesia', () => {
		expect(label(INVOICE_STATUS_LABEL, 'partially_paid')).toBe('Dibayar Sebagian');
		expect(label(INVOICE_STATUS_LABEL, 'overdue')).toBe('Jatuh Tempo');
		expect(label(RECEIPT_STATUS_LABEL, 'down_payment')).toBe('DP');
		expect(label(PAYMENT_STATUS_LABEL, 'void')).toBe('Dibatalkan');
		expect(label(PAYMENT_METHOD_LABEL, 'giro')).toBe('Giro/Cek');
	});
	it('enum tak dikenal ditampilkan apa adanya; null jadi tanda hubung', () => {
		expect(label(INVOICE_STATUS_LABEL, 'baru_lagi')).toBe('baru_lagi');
		expect(label(INVOICE_STATUS_LABEL, null)).toBe('—');
	});
	it('warna status', () => {
		expect(docStatusTone('paid')).toBe('success');
		expect(docStatusTone('overdue')).toBe('danger');
		expect(docStatusTone('down_payment')).toBe('warning');
		expect(docStatusTone('cancelled')).toBe('neutral');
	});
	it('tautan dokumen hanya bila ada id (can_open)', () => {
		expect(docHref('invoice', 'abc')).toBe('/invoices/abc');
		expect(docHref('receipt', undefined)).toBeNull();
	});
});

describe('data contoh meniru server', () => {
	it('daftar invoice terisi + ringkasan; cancelled dihitung di jumlah, tidak di rupiah', () => {
		const r = sampleInvoices(FINANCE, {});
		expect(r.items.length).toBe(10);
		expect(r.summary.invoice_count).toBe(16);
		const all = sampleInvoices(FINANCE, { status: 'cancelled' });
		expect(all.summary).toMatchObject({ invoice_count: 1, total_amount: 0, paid_amount: 0, outstanding_amount: 0 });
	});
	it('paging kursor + saringan + pencarian tanpa hasil', () => {
		const p1 = sampleInvoices(FINANCE, {});
		expect(p1.page.has_more).toBe(true);
		const p2 = sampleInvoices(FINANCE, { cursor: p1.page.next_cursor! });
		expect(p2.items.length).toBe(6);
		expect(p2.page.has_more).toBe(false);
		expect(sampleInvoices(FINANCE, { q: 'zzz-tidak-ada' }).items).toEqual([]);
		expect(sampleInvoices(FINANCE, { status: 'overdue' }).items.every((i) => i.status === 'overdue')).toBe(true);
	});
	it('pembayaran dibatalkan tidak dihitung di ringkasan', () => {
		const all = samplePayments(FINANCE, {});
		const voided = samplePayments(FINANCE, { status: 'void' });
		expect(voided.items).toHaveLength(1);
		expect(voided.summary.transaction_count).toBe(0);
		expect(voided.summary.received_amount).toBe(0);
		expect(all.summary.transaction_count).toBe(12);
	});
	it('detail ditemukan / tidak ditemukan', () => {
		const list = sampleInvoices(FINANCE, {}).items;
		expect(sampleInvoice(FINANCE, list[0].id)?.number).toBe(list[0].number);
		expect(sampleInvoice(FINANCE, 'tidak-ada')).toBeNull();
		expect(sampleReceipt(FINANCE, sampleReceipts(FINANCE, {}).items[0].id)).not.toBeNull();
		expect(samplePayment(FINANCE, samplePayments(FINANCE, {}).items[0].id)).not.toBeNull();
	});
	it('peran dengan finance.view menerima uang; tanpa finance.view tidak ada satu pun field uang', () => {
		const inv = sampleInvoices(MANAGEMENT, {});
		expect(moneyKeys(inv).length).toBeGreaterThan(0);
		for (const perms of [NO_MONEY, ['invoice.view'], []]) {
			const id = sampleInvoices(FINANCE, {}).items[0].id;
			expect(moneyKeys(sampleInvoices(perms, {}))).toEqual([]);
			expect(moneyKeys(sampleInvoice(perms, id))).toEqual([]);
			expect(moneyKeys(sampleReceipts(perms, {}))).toEqual([]);
			expect(moneyKeys(sampleReceipt(perms, sampleReceipts(FINANCE, {}).items[0].id))).toEqual([]);
			expect(moneyKeys(samplePayments(perms, {}))).toEqual([]);
			expect(moneyKeys(samplePayment(perms, samplePayments(FINANCE, {}).items[0].id))).toEqual([]);
			expect(moneyKeys(sampleOpenInvoices(perms))).toEqual([]);
		}
	});
	it('JSON tanpa izin tidak memuat string rupiah/terbilang', () => {
		const id = sampleInvoices(FINANCE, {}).items[0].id;
		const text = JSON.stringify(sampleInvoice(NO_MONEY, id)) + JSON.stringify(sampleInvoices(NO_MONEY, {}));
		expect(text).not.toMatch(/amount|unit_price|terbilang|juta|ribu/);
	});
	it('aksi tulis hanya dengan payment.manage; view_pdf tetap', () => {
		const overdue = sampleInvoices(FINANCE, { status: 'overdue' }).items[0].id;
		expect(sampleInvoice(FINANCE, overdue)?.allowed_actions).toContain('record_payment');
		expect(sampleInvoice(MANAGEMENT, overdue)?.allowed_actions).toEqual(['view_pdf']);
	});
	it('invoice terbuka: sisa > 0, tidak batal, jatuh tempo terdekat di atas', () => {
		const o = sampleOpenInvoices(FINANCE);
		expect(o.length).toBeGreaterThan(0);
		expect(o.every((x) => (x.outstanding_amount ?? 0) > 0 && x.status !== 'cancelled')).toBe(true);
		const dues = o.map((x) => x.due_date);
		expect([...dues].sort()).toEqual(dues);
	});
	it('stripMoney tidak mengubah data asli', () => {
		const src = { total_amount: 1, nested: [{ amount: 2, ok: 'x' }] };
		expect(stripMoney(src)).toEqual({ nested: [{ ok: 'x' }] });
		expect(src.total_amount).toBe(1);
	});
});

describe('validasi form Terima Pembayaran', () => {
	const ok: PaymentInput = {
		invoice_id: 'x',
		amount: '5.600.000',
		payment_date: '2026-11-13',
		method: 'transfer',
		bank_account: '',
		reference_number: '',
		note: ''
	};
	it('valid → tanpa galat; nominal boleh berpemisah titik', () => {
		expect(validatePayment(ok, '2026-11-13')).toEqual({});
		expect(parseAmount('5.600.000')).toBe(5600000);
	});
	it('menampilkan semua galat sekaligus dengan pesan persis kontrak', () => {
		const e = validatePayment({ ...ok, invoice_id: '', amount: '0', payment_date: '2026-11-14', method: 'kripto', bank_account: 'a'.repeat(101), reference_number: 'b'.repeat(61), note: 'c'.repeat(501) }, '2026-11-13');
		expect(e).toEqual({
			invoice_id: 'Invoice wajib dipilih.',
			amount: 'Nominal wajib diisi, lebih dari 0.',
			payment_date: 'Tanggal bayar tidak boleh melewati hari ini.',
			method: 'Metode pembayaran tidak dikenal.',
			bank_account: 'Rekening tujuan terlalu panjang.',
			reference_number: 'No. referensi terlalu panjang.',
			note: 'Catatan terlalu panjang.'
		});
	});
	it('nominal bukan angka bulat positif ditolak', () => {
		for (const bad of ['', 'abc', '-5', '1,5', '12.5x']) expect(parseAmount(bad)).toBeNull();
	});
	it('badan permintaan: opsional kosong → null, tanggal kosong dihilangkan', () => {
		expect(paymentBody({ ...ok, payment_date: '' })).toEqual({
			invoice_id: 'x',
			amount: 5600000,
			method: 'transfer',
			bank_account: null,
			reference_number: null,
			note: null
		});
	});
});

describe('pembantu paging', () => {
	it('nextHref/firstHref mempertahankan saringan dan mengatur kursor', async () => {
		const { activeFilterCount, firstHref, nextHref } = await import('./paging');
		const u = new URL('http://x/invoices?q=aqiqah&status=paid&cursor=10');
		expect(nextHref(u, '20')).toBe('/invoices?q=aqiqah&status=paid&cursor=20');
		expect(firstHref(u)).toBe('/invoices?q=aqiqah&status=paid');
		expect(firstHref(new URL('http://x/invoices?cursor=3'))).toBe('/invoices');
		expect(activeFilterCount({ q: 'a', status: 'paid', from: '2026-11-01', cursor: '1' })).toBe(2);
	});
});
