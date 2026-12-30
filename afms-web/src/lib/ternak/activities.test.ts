import { describe, expect, it } from 'vitest';
import { statusItems } from './activities';
import type { LivestockDetail } from './types';

const animal = (over: Partial<LivestockDetail> = {}) =>
	({
		id: 'l1', eartag: 'DMB-0142', sex: 'male', breed_name: null, status: 'active', condition: 'healthy', is_quarantined: false,
		last_weight_g: null, exit_date: null, allowed_actions: [],
		location: { pen_id: 'p1', pen_name: 'Kandang 3', block_id: 'b1', block_code: '5', is_quarantine_block: false },
		...over
	}) as LivestockDetail;
const all = { farm: true, health: true };
const doc = (kind: string, status: string) => ({ kind, id: `${kind}-id`, number: 'NO-1', status, date: '2026-12-30' });

describe('status sekarang', () => {
	it('tiap dokumen menuju halamannya sendiri dengan label status Indonesia', () => {
		const items = statusItems(
			animal({ current_activities: [doc('sales_order', 'draft'), doc('shipment', 'not_departed'), doc('slaughter_batch', 'scheduled'), doc('transfer', 'sent')] }),
			all
		);
		expect(items.map((i) => [i.title, i.badge?.label, i.href])).toEqual([
			['Sales Order', 'Draft', '/sales-orders/sales_order-id'],
			['Pengiriman', 'Belum Berangkat', '/shipments/shipment-id'],
			['Pemotongan', 'Terjadwal', '/slaughter/slaughter_batch-id'],
			['Mutasi', 'Dikirim', '/transfers/transfer-id'],
			['Kandang', undefined, '/barns/blocks/b1']
		]);
	});
	it('karantina dan kondisi sakit', () => {
		const a = animal({ is_quarantined: true, active_quarantine_id: 'q1', condition: 'sick' });
		expect(statusItems(a, all).map((i) => [i.value, i.href])).toEqual([
			['Sedang dikarantina', '/quarantines/q1'],
			['Sakit', '?tab=kesehatan'],
			['Kandang 3 · 5', '/barns/blocks/b1']
		]);
	});
	it('tanpa izin: teks tetap ada, tautan tidak', () => {
		const items = statusItems(animal({ is_quarantined: true, active_quarantine_id: 'q1' }), { farm: false, health: false });
		expect(items.map((i) => i.href)).toEqual([undefined, undefined]);
	});
	it('tanpa blok menuju kandang; API lama tanpa current_activities tetap jalan', () => {
		const loc = { pen_id: 'p1', pen_name: 'Kandang 3', block_id: null, block_code: null, is_quarantine_block: false };
		expect(statusItems(animal({ location: loc }), all).map((i) => i.href)).toEqual(['/barns/p1']);
	});
	it('ternak keluar hanya menampilkan dokumennya; jenis tak dikenal dilewati', () => {
		const a = animal({ status: 'sold_alive', condition: 'sick', current_activities: [doc('sales_order', 'completed'), doc('baru', 'x')] });
		expect(statusItems(a, all).map((i) => i.title)).toEqual(['Sales Order']);
	});
});
