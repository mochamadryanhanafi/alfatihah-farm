import { describe, expect, it } from 'vitest';
import {
	byItemText,
	canSeeMoney,
	groupBlocksIntoLines,
	periodHref,
	placeLabel,
	qty,
	readDateRange,
	readPeriod,
	signedInt,
	signedQty,
	utilTone
} from './helpers';
import { FILL_STATE_LABEL, label, quarantineEffectText, STOCK_STATUS_LABEL, stockTone, TRANSFER_TYPE_LABEL } from './labels';
import {
	sampleBlock,
	sampleBlocks,
	sampleFeeding,
	sampleFeedings,
	sampleHandover,
	sampleHandovers,
	samplePen,
	samplePens,
	sampleStockDaily,
	sampleStockItem,
	sampleStockItems,
	sampleStockMovements,
	sampleTransfer,
	sampleTransfers
} from './sample';

const ADMIN = ['*'];
const MANAGER = ['farm.*', 'transfer.*', 'handover.*', 'feed.*', 'master.*']; // master.view = izin uang modul ini
const ABK = ['farm.view', 'transfer.view', 'transfer.manage', 'handover.*', 'feed.*'];
const MONEY = /(_amount|^avg_price|^last_price)$/;
function moneyKeys(o: unknown, found: string[] = []): string[] {
	if (Array.isArray(o)) o.forEach((x) => moneyKeys(x, found));
	else if (o && typeof o === 'object')
		for (const [k, v] of Object.entries(o)) {
			if (MONEY.test(k)) found.push(k);
			moneyKeys(v, found);
		}
	return found;
}

describe('label', () => {
	it('memetakan enum kontrak dan menampilkan enum tak dikenal apa adanya', () => {
		expect(label(TRANSFER_TYPE_LABEL, 'pen')).toBe('Mutasi Kandang');
		expect(label(FILL_STATE_LABEL, 'almost_full')).toBe('Hampir penuh');
		expect(label(STOCK_STATUS_LABEL, 'low')).toBe('Menipis');
		expect(label(STOCK_STATUS_LABEL, 'baru')).toBe('baru');
		expect(label(STOCK_STATUS_LABEL, null)).toBe('—');
	});
	it('nada status stok', () => {
		expect(stockTone('safe')).toBe('success');
		expect(stockTone('low')).toBe('warning');
		expect(stockTone('out')).toBe('danger');
	});
	it('efek karantina', () => {
		expect(quarantineEffectText('started', 3)).toBe('3 ekor mulai dikarantina');
		expect(quarantineEffectText('ended', 2)).toBe('2 ekor selesai karantina');
		expect(quarantineEffectText('none', 0)).toBe('Mutasi ini tidak mengubah status karantina.');
	});
});

describe('helper tampilan', () => {
	it('utilTone: hijau, amber ≥ 75, merah ≥ 90', () => {
		expect(utilTone(51.3)).toBe('success');
		expect(utilTone(74.9)).toBe('success');
		expect(utilTone(75)).toBe('warning');
		expect(utilTone(89.9)).toBe('warning');
		expect(utilTone(90)).toBe('danger');
		expect(utilTone(100)).toBe('danger');
	});
	it('qty dan signedQty memakai koma desimal id-ID', () => {
		expect(qty('5.5')).toBe('5,5');
		expect(qty('420')).toBe('420');
		expect(qty('1500')).toBe('1.500');
		expect(qty(null)).toBe('—');
		expect(signedQty('-12')).toBe('−12');
		expect(signedQty('500')).toBe('+500');
		expect(signedQty('0')).toBe('0');
		expect(signedInt(-1)).toBe('−1');
		expect(signedInt(1)).toBe('+1');
		expect(signedInt(0)).toBe('0');
	});
	it('placeLabel dan byItemText', () => {
		expect(placeLabel({ id: '1', name: 'Kandang 2', code: 'K2' }, { id: '2', name: 'A1', code: 'K2-A1' })).toBe('Kandang 2 / A1');
		expect(placeLabel({ id: '1', name: 'Kandang 2', code: 'K2' }, null)).toBe('Kandang 2');
		expect(byItemText([{ name: 'Rumput', qty: '54' }, { name: 'Konsentrat', qty: '33' }])).toBe('Rumput 54 · Konsentrat 33');
	});
	it('canSeeMoney = finance.view atau master.view', () => {
		expect(canSeeMoney(['finance.view'])).toBe(true);
		expect(canSeeMoney(['master.*'])).toBe(true);
		expect(canSeeMoney(ADMIN)).toBe(true);
		expect(canSeeMoney(ABK)).toBe(false);
	});
});

describe('periode', () => {
	it('bawaan dan kunci dikenal', () => {
		expect(readPeriod(new URL('http://x/feed'), 'today').query).toEqual({ period: 'today' });
		expect(readPeriod(new URL('http://x/feed?period=this_year'), 'today').query).toEqual({ period: 'this_year' });
		expect(readPeriod(new URL('http://x/feed?period=ngawur'), 'this_week').key).toBe('this_week');
	});
	it('custom sah dikirim, tidak sah kembali ke bawaan dan ditandai', () => {
		const ok = readPeriod(new URL('http://x/feed?period=custom&from=2026-11-01&to=2026-11-13'), 'today');
		expect(ok.query).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-13' });
		const bad = readPeriod(new URL('http://x/feed?period=custom&from=2026-11-13&to=2026-11-01'), 'today');
		expect(bad.query).toEqual({ period: 'today' });
		expect(bad.invalid).toBe(true);
		expect(readPeriod(new URL('http://x/feed?period=custom'), 'today').invalid).toBe(false);
	});
	it('rentang tanggal bebas', () => {
		expect(readDateRange(new URL('http://x/t')).query).toEqual({});
		expect(readDateRange(new URL('http://x/t?from=2026-11-01&to=2026-11-05')).query).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-05' });
		expect(readDateRange(new URL('http://x/t?from=2026-11-05')).invalid).toBe(true);
	});
	it('periodHref membuang kursor dan mempertahankan saringan', () => {
		const h = periodHref(new URL('http://x/feed?q=a&cursor=10&period=today'), 'this_month');
		expect(h).toBe('/feed?q=a&period=this_month');
	});
});

describe('denah blok', () => {
	const b = (name: string, q = false) => ({ name, is_quarantine: q });
	it('mengelompokkan per huruf, urut angka; karantina terpisah', () => {
		const lines = groupBlocksIntoLines([b('B1'), b('A2'), b('A1'), b('B2'), b('K1', true)]);
		expect(lines.map((l) => l.title)).toEqual(['Line A', 'Line B', 'Karantina']);
		expect(lines[0].blocks.map((x) => x.name)).toEqual(['A1', 'A2']);
	});
	it('kosong → tanpa kolom', () => expect(groupBlocksIntoLines([])).toEqual([]));
});

describe('data contoh', () => {
	it('kandang & blok tersedia dan konsisten', () => {
		const pens = samplePens(ADMIN, {});
		expect(pens.data.length).toBe(pens.summary!.pen_count);
		expect(samplePens(ADMIN, { q: 'zzz' }).data).toEqual([]);
		expect(samplePen(ADMIN, pens.data[0].id)?.blocks.length).toBeGreaterThan(0);
		const blocks = sampleBlocks(ADMIN, {});
		expect(blocks.data.length).toBe(12);
		for (const bl of blocks.data) expect(sampleBlock(ADMIN, bl.id), bl.code).not.toBeNull();
		expect(sampleBlock(ADMIN, 'tidak-ada')).toBeNull();
		expect(sampleBlocks(ADMIN, { is_empty: 'true' }).data).toEqual([]);
	});
	it('mutasi: saringan jenis, dan detail jatuh ke butir daftar bila tak ada berkas detail', () => {
		const all = sampleTransfers(ADMIN, {});
		expect(all.data.length).toBeGreaterThan(0);
		expect(sampleTransfers(ADMIN, { type: 'pen' }).data.every((t) => t.type === 'pen')).toBe(true);
		expect(sampleTransfers(ADMIN, { type: 'pen,animal' }).data.every((t) => t.type !== 'block')).toBe(true);
		for (const t of all.data) expect(sampleTransfer(ADMIN, t.id), t.number).not.toBeNull();
		expect(all.summary!.transfer_count).toBe(10);
	});
	it('serah terima: saringan selisih', () => {
		const diff = sampleHandovers(ADMIN, { has_difference: 'true' });
		expect(diff.data.length).toBeGreaterThan(0);
		expect(diff.data.every((h) => h.difference !== 0)).toBe(true);
		for (const h of sampleHandovers(ADMIN, {}).data) expect(sampleHandover(ADMIN, h.id), h.number).not.toBeNull();
	});
	it('stok: daftar, di bawah minimum, kartu stok', () => {
		const list = sampleStockItems(ADMIN, {});
		expect(list.data.length).toBe(10);
		const low = sampleStockItems(ADMIN, { below_minimum: 'true' });
		expect(low.data.every((i) => i.stock_status !== 'safe')).toBe(true);
		const kons = list.data.find((i) => i.name === 'Konsentrat')!;
		expect(sampleStockItem(ADMIN, kons.id)).not.toBeNull();
		expect(sampleStockDaily(ADMIN, kons.id).data.length).toBeGreaterThan(0);
		expect(sampleStockMovements(ADMIN, kons.id, { type: 'purchase' }).data.every((m) => m.type === 'purchase')).toBe(true);
		const other = list.data.find((i) => !i.id.endsWith('0101') && !i.id.endsWith('0107'))!;
		expect(sampleStockDaily(ADMIN, other.id).data).toEqual([]);
	});
	it('pemberian pakan: periode, saringan, ringkasan dihitung ulang tanpa rupiah', () => {
		const today = sampleFeedings(ADMIN, { period: 'today' });
		const month = sampleFeedings(ADMIN, { period: 'this_month' });
		expect(today.data.length).toBeLessThan(month.data.length + 1);
		const penId = today.data[0].pen.id;
		const filtered = sampleFeedings(ADMIN, { period: 'today', pen_id: penId });
		expect(filtered.data.every((f) => f.pen.id === penId)).toBe(true);
		expect(filtered.summary!.total_value_amount).toBeUndefined();
		for (const f of today.data) expect(sampleFeeding(ADMIN, f.id), f.number).not.toBeNull();
	});
});

describe('uang (💰) dihilangkan untuk peran tanpa izin', () => {
	it('super admin dan manager (master.view) menerima rupiah; ABK tidak satu pun', () => {
		expect(moneyKeys(sampleStockItems(ADMIN, {})).length).toBeGreaterThan(0);
		expect(moneyKeys(sampleStockItems(MANAGER, {})).length).toBeGreaterThan(0);
		const probes: unknown[] = [
			sampleStockItems(ABK, {}),
			sampleStockItems(ABK, { period: 'this_month' }),
			sampleFeedings(ABK, { period: 'today' }),
			sampleFeedings(ABK, { period: 'this_month' })
		];
		const kons = sampleStockItems(ADMIN, {}).data.find((i) => i.name === 'Konsentrat')!;
		probes.push(sampleStockItem(ABK, kons.id), sampleStockDaily(ABK, kons.id), sampleStockMovements(ABK, kons.id, {}));
		for (const f of sampleFeedings(ADMIN, { period: 'today' }).data) probes.push(sampleFeeding(ABK, f.id));
		for (const p of probes) expect(moneyKeys(p)).toEqual([]);
	});
	it('ABK: baris pembelian di Kartu Stok tanpa supplier/nota/nilai', () => {
		const kons = sampleStockItems(ADMIN, {}).data.find((i) => i.name === 'Konsentrat')!;
		const rowsAdmin = sampleStockMovements(ADMIN, kons.id, { type: 'purchase' }).data;
		expect(rowsAdmin.length).toBeGreaterThan(0);
		expect(rowsAdmin[0].supplier_name).toBeTruthy();
		const rowsAbk = sampleStockMovements(ABK, kons.id, { type: 'purchase' }).data;
		expect(rowsAbk.length).toBe(rowsAdmin.length);
		for (const r of rowsAbk) {
			expect(r).not.toHaveProperty('supplier_name');
			expect(r).not.toHaveProperty('invoice_no');
			expect(r).not.toHaveProperty('value_amount');
		}
	});
	it('data kandang/mutasi/serah terima tidak berisi uang sama sekali', () => {
		for (const p of [samplePens(ADMIN, {}), sampleBlocks(ADMIN, {}), sampleTransfers(ADMIN, {}), sampleHandovers(ADMIN, {})]) expect(moneyKeys(p)).toEqual([]);
	});
});
