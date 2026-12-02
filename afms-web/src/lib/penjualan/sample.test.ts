import { describe, expect, it } from 'vitest';
import {
	pruneSample,
	sampleCustomer,
	sampleCustomers,
	sampleCustomerTab,
	sampleDeliveryNote,
	sampleDeliveryNotes,
	sampleSalesOrder,
	sampleSalesOrders,
	sampleServices,
	sampleShipment,
	sampleShipments,
	sampleWeighNote,
	sampleWeighNotes
} from './sample';

const TODAY = '2026-11-13';
const FINANCE = ['customer.*', 'sales.*', 'invoice.*', 'payment.*', 'shipment.*', 'finance.*'];
const MANAGEMENT = ['customer.view', 'sales.view', 'invoice.view', 'payment.view', 'shipment.view', 'finance.view'];
const FARM_MANAGER = ['customer.view'];
const COLD_STORAGE = ['shipment.view', 'shipment.manage'];

/** Kumpulkan kunci uang (💰) di mana pun dalam objek. */
function moneyKeys(o: unknown, found: string[] = []): string[] {
	if (Array.isArray(o)) o.forEach((x) => moneyKeys(x, found));
	else if (o && typeof o === 'object')
		for (const [k, v] of Object.entries(o)) {
			if (k === 'amount' || k === 'unit_price' || k === 'base_price' || k === 'extra_costs' || k.endsWith('_amount')) found.push(k);
			moneyKeys(v, found);
		}
	return found;
}

describe('data contoh customer', () => {
	it('finance menerima piutang; farm-manager tidak menerima satu pun field uang', () => {
		const fin = sampleCustomers(FINANCE, {});
		expect(fin.rows).toHaveLength(10);
		expect(fin.summary.receivable_amount).toBeGreaterThan(0);
		const fm = sampleCustomers(FARM_MANAGER, {});
		expect(moneyKeys(fm)).toEqual([]);
		expect(fm.rows[0]).not.toHaveProperty('receivable_amount');
	});

	it('urut piutang terbesar dan saringan jenis/pencarian', () => {
		const sorted = sampleCustomers(FINANCE, { sort: '-receivable_amount' }).rows;
		expect(sorted[0].receivable_amount ?? 0).toBeGreaterThanOrEqual(sorted[1].receivable_amount ?? 0);
		expect(sampleCustomers(FINANCE, { type: 'reseller' }).rows.every((r) => r.type === 'reseller')).toBe(true);
		expect(sampleCustomers(FINANCE, { q: 'zzz' }).rows).toHaveLength(0);
	});

	it('paging kursor', () => {
		const p1 = sampleCustomers(FINANCE, {});
		expect(p1.page.has_more).toBe(false);
	});

	it('detail: farm-manager tanpa uang & tanpa aksi; id tak dikenal = null', () => {
		const id = sampleCustomers(FINANCE, {}).rows.find((r) => r.name.includes('Aqiqah'))!.id;
		expect(sampleCustomer(id, FINANCE)!.allowed_actions).toContain('edit');
		const fm = sampleCustomer(id, FARM_MANAGER)!;
		expect(fm.allowed_actions).toEqual([]);
		expect(moneyKeys(fm)).toEqual([]);
		expect(sampleCustomer('tidak-ada', FINANCE)).toBeNull();
	});

	it('tab riwayat: farm-manager tanpa id, tanpa status, can_open=false', () => {
		const id = sampleCustomers(FINANCE, {}).rows.find((r) => r.name.includes('Aqiqah'))!.id;
		const fin = sampleCustomerTab(id, 'invoices', FINANCE);
		expect(fin.rows.length).toBeGreaterThan(0);
		expect(fin.rows[0].can_open).toBe(true);
		const fm = sampleCustomerTab(id, 'invoices', FARM_MANAGER);
		expect(fm.rows.length).toBe(fin.rows.length);
		for (const r of fm.rows) {
			expect(r.can_open).toBe(false);
			expect(r).not.toHaveProperty('id');
			expect(r).not.toHaveProperty('status');
		}
		expect(moneyKeys(fm)).toEqual([]);
	});
});

describe('data contoh sales order', () => {
	it('daftar: dua halaman, pembatalan tidak dijumlahkan, summary ikut saringan', () => {
		const p1 = sampleSalesOrders(FINANCE, {}, TODAY);
		expect(p1.rows).toHaveLength(10);
		expect(p1.page.has_more).toBe(true);
		const p2 = sampleSalesOrders(FINANCE, { cursor: p1.page.next_cursor! }, TODAY);
		expect(p2.rows.length).toBe(10);
		expect(p1.summary!.order_count).toBe(20);
		const draft = sampleSalesOrders(FINANCE, { status: 'draft' }, TODAY);
		expect(draft.rows.every((r) => r.status === 'draft')).toBe(true);
		expect(draft.summary!.order_count).toBe(draft.rows.length);
	});

	it('manager (tanpa finance.view) tidak menerima rupiah di daftar, ringkasan, maupun detail', () => {
		// "management" punya finance.view; peran tanpa itu = mis. farm-manager+sales.view (hipotetis uji).
		const noMoney = ['sales.view'];
		const list = sampleSalesOrders(noMoney, {}, TODAY);
		expect(moneyKeys(list)).toEqual([]);
		const id = list.rows[0].id;
		expect(moneyKeys(sampleSalesOrder(id, noMoney))).toEqual([]);
		expect(moneyKeys(sampleSalesOrders(MANAGEMENT, {}, TODAY))).not.toEqual([]);
	});

	it('detail: management tanpa aksi tulis; rujukan dokumen tanpa izin menjadi teks biasa', () => {
		const list = sampleSalesOrders(FINANCE, {}, TODAY).rows;
		const withFlow = list.find((r) => sampleSalesOrder(r.id, FINANCE)!.document_flow.invoice)!;
		const mgmt = sampleSalesOrder(withFlow.id, MANAGEMENT)!;
		expect(mgmt.allowed_actions).toEqual([]);
		const limited = sampleSalesOrder(withFlow.id, ['sales.view'])!;
		expect(limited.document_flow.invoice!.can_open).toBe(false);
		expect(limited.document_flow.invoice).not.toHaveProperty('id');
		expect(limited.document_flow.invoice).not.toHaveProperty('status');
	});

	it('pencarian nomor/customer; kosong karena saringan', () => {
		expect(sampleSalesOrders(FINANCE, { q: 'zzz-tidak-ada' }, TODAY).rows).toHaveLength(0);
	});
});

describe('data contoh nota timbang, surat jalan, pengiriman, jasa', () => {
	it('nota timbang: tanpa uang; pencarian eartag di dalam nota', () => {
		const all = sampleWeighNotes(FINANCE, {}, TODAY);
		expect(moneyKeys(all)).toEqual([]);
		const note = all.rows.map((r) => sampleWeighNote(r.id, FINANCE)!).find((n) => n.lines.length > 0)!;
		const tag = note.lines[0].eartag;
		expect(sampleWeighNotes(FINANCE, { q: tag }, TODAY).rows.some((r) => r.id === note.id)).toBe(true);
	});

	it('surat jalan: tanpa uang; aksi berangkat butuh shipment.manage', () => {
		const list = sampleDeliveryNotes(FINANCE, {}, TODAY).rows;
		expect(list.length).toBeGreaterThan(0);
		const ready = list.find((r) => sampleDeliveryNote(r.id, FINANCE)!.allowed_actions.includes('depart'));
		expect(ready).toBeDefined();
		expect(sampleDeliveryNote(ready!.id, ['sales.view'])!.allowed_actions).not.toContain('depart');
	});

	it('pengiriman: KPI tidak ikut status; cold-storage melihat rujukan sebagai teks biasa; management tanpa aksi', () => {
		const all = sampleShipments(FINANCE, {}, TODAY);
		const inTransit = sampleShipments(FINANCE, { status: 'in_transit' }, TODAY);
		expect(inTransit.summary).toEqual(all.summary);
		expect(inTransit.rows.every((r) => r.status === 'in_transit')).toBe(true);
		const cs = sampleShipments(COLD_STORAGE, {}, TODAY);
		expect(cs.rows[0].delivery_note.can_open).toBe(false);
		expect(cs.rows[0].delivery_note).not.toHaveProperty('id');
		const mg = sampleShipments(MANAGEMENT, {}, TODAY);
		expect(mg.rows.every((r) => !r.allowed_actions.some((a) => ['depart', 'receive', 'complete'].includes(a)))).toBe(true);
		const detail = sampleShipment(all.rows[0].id, COLD_STORAGE)!;
		expect(detail.delivery_note.can_open).toBe(false);
	});

	it('jasa: dua tab, summary bulan ini, uang hilang tanpa finance.view', () => {
		const aq = sampleServices(FINANCE, 'aqiqah', {});
		const fe = sampleServices(FINANCE, 'fertilizer', {});
		expect(aq.rows.every((r) => r.kind === 'aqiqah')).toBe(true);
		expect(fe.rows.every((r) => r.kind === 'fertilizer')).toBe(true);
		expect(aq.summary.aqiqah_this_month.order_count).toBeGreaterThan(0);
		const noMoney = sampleServices(['sales.view'], 'aqiqah', {});
		expect(moneyKeys(noMoney)).toEqual([]);
		expect(noMoney.summary.filtered.order_count).toBe(aq.summary.filtered.order_count);
	});
});

describe('pruneSample', () => {
	it('membuang uang dan menutup rujukan tanpa izin sasaran', () => {
		const out = pruneSample({ total_amount: 1, invoice: { id: 'x', number: 'INV-1', status: 'paid', can_open: true } }, ['sales.view']);
		expect(out).toEqual({ invoice: { number: 'INV-1', can_open: false } });
	});
});
