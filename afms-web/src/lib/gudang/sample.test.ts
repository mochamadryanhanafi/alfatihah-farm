import { describe, expect, it } from 'vitest';
import {
	sampleBatchDetail,
	sampleBatches,
	sampleCarcassDetail,
	sampleCarcasses,
	sampleStockDetail,
	sampleStocks,
	sampleWarehouseDetail,
	sampleWarehouses
} from './sample';

const ADMIN = ['*'];
const MANAGER = ['slaughter.*', 'carcass.view', 'inventory.view'];
const COLD = ['slaughter.view', 'carcass.view', 'inventory.view', 'inventory.manage'];

describe('data contoh gudang', () => {
	it('daftar batch: saringan status (koma) dan ringkasan tetap', () => {
		const all = sampleBatches({});
		expect(all.items.length).toBe(8);
		const active = sampleBatches({ status: 'scheduled,slaughtering,carcass_recorded' });
		expect(active.items.every((b) => ['scheduled', 'slaughtering', 'carcass_recorded'].includes(b.status))).toBe(true);
		expect(active.summary).toEqual(all.summary);
		expect(sampleBatches({ status: 'completed', from: '2099-01-01', to: '2099-01-02' }).items).toEqual([]);
	});
	it('detail batch: uang hanya untuk finance.view', () => {
		const id = '01930000-0000-7000-8000-000000032003';
		const admin = sampleBatchDetail(ADMIN, id)!;
		expect(admin.service_fee_total_amount).toBeDefined();
		const mgr = sampleBatchDetail(MANAGER, id)!;
		expect('service_fee_per_head_amount' in mgr).toBe(false);
		expect('service_fee_total_amount' in mgr).toBe(false);
		expect('cost' in mgr).toBe(false);
		expect(JSON.stringify(mgr)).not.toMatch(/_amount/);
		expect(sampleBatchDetail(COLD, id)!.allowed_actions).toEqual([]);
		expect(sampleBatchDetail(ADMIN, 'tidak-ada')).toBeNull();
	});
	it('karkas: pencarian eartag, saringan status, detail ringkas dari baris daftar', () => {
		const fresh = sampleCarcasses({ status: 'fresh' });
		expect(fresh.items.length).toBe(fresh.filteredTotal);
		expect(fresh.items.every((c) => c.status === 'fresh')).toBe(true);
		const first = sampleCarcasses({}).items[0];
		expect(sampleCarcasses({ q: first.eartag.toLowerCase() }).items.map((c) => c.id)).toContain(first.id);
		const d = sampleCarcassDetail(first.id)!;
		expect(d.id).toBe(first.id);
		expect(sampleCarcassDetail('x')).toBeNull();
	});
	it('gudang: saringan tipe dan aksi Terima hanya untuk inventory.manage', () => {
		expect(sampleWarehouses(ADMIN, { type: 'freezer' }).items.every((w) => w.type === 'freezer')).toBe(true);
		const mgr = sampleWarehouses(MANAGER, {}).summary.pending_batches;
		expect(mgr.every((p) => p.allowed_actions.length === 0)).toBe(true);
		const cold = sampleWarehouses(COLD, {}).summary.pending_batches;
		expect(cold.some((p) => p.allowed_actions.includes('receive'))).toBe(true);
	});
	it('detail gudang: saringan lokasi terisi/kosong menghitung ulang zona', () => {
		const id = '01930000-0000-7000-8000-000000006001';
		const all = sampleWarehouseDetail(id, 'all')!;
		const occ = sampleWarehouseDetail(id, 'occupied')!;
		const empty = sampleWarehouseDetail(id, 'empty')!;
		const locs = (w: typeof all) => w.zones.flatMap((z) => z.locations);
		expect(locs(occ).every((l) => l.stocks.length > 0)).toBe(true);
		expect(locs(empty).every((l) => l.stocks.length === 0)).toBe(true);
		expect(locs(occ).length + locs(empty).length).toBe(locs(all).length);
		expect(occ.capacity_weight_g).toBe(all.capacity_weight_g);
		expect(sampleWarehouseDetail('x', 'all')).toBeNull();
	});
	it('stok: FEFO menaruh kedaluwarsa paling awal dulu; FIFO/Terbaru berbeda; ringkasan ikut kondisi', () => {
		const fefo = sampleStocks({}).items;
		expect(fefo.every((s) => s.weight_g > 0)).toBe(true);
		const exp = fefo.map((s) => s.expires_on);
		expect([...exp].sort()).toEqual(exp);
		const fifo = sampleStocks({ sort: 'fifo' }).items.map((s) => s.received_on);
		expect([...fifo].sort()).toEqual(fifo);
		const newest = sampleStocks({ sort: 'newest' }).items.map((s) => s.number);
		expect([...newest].sort().reverse()).toEqual(newest);
		const all = sampleStocks({ condition: 'all' });
		expect(all.summary.stock_count).toBe(13);
		expect(all.summary.aging?.reduce((n, b) => n + b.stock_count, 0)).toBe(13);
		expect(sampleStocks({ condition: 'expired' }).summary.aging).toBeUndefined();
		expect(sampleStocks({ condition: 'out_of_stock' }).items.every((s) => s.weight_g === 0)).toBe(true);
	});
	it('stok: pencarian "No. 00021", "00021", "21" dan nama produk', () => {
		for (const q of ['No. 00021', '00021', '21']) expect(sampleStocks({ q }).items.map((s) => s.number)).toContain('00021');
		expect(sampleStocks({ q: 'jeroan' }).items.every((s) => s.product_type.name === 'Jeroan')).toBe(true);
	});
	it('detail stok: HPP & nilai stok hanya finance.view / inventory.manage', () => {
		const id = '01930000-0000-7000-8000-000000030012';
		expect(sampleStockDetail(COLD, id)!.stock_value_amount).toBeDefined();
		expect(sampleStockDetail(['finance.view', 'inventory.view'], id)!.cost_per_kg_price).toBeDefined();
		const mgr = sampleStockDetail(MANAGER, id)!;
		expect('cost_per_kg_price' in mgr).toBe(false);
		expect('stock_value_amount' in mgr).toBe(false);
		// stok tanpa berkas detail → detail ringkas, tetap tanpa uang untuk peran tanpa izin
		const row = sampleStocks({ condition: 'all' }).items.find((s) => s.id !== id && !sampleStockDetail(ADMIN, s.id)!.recent_movements.length);
		if (row) expect('stock_value_amount' in sampleStockDetail(MANAGER, row.id)!).toBe(false);
		expect(sampleStockDetail(ADMIN, 'x')).toBeNull();
	});
});
