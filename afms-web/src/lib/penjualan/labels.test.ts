import { describe, expect, it } from 'vitest';
import { buildReceiveBody, jakartaIso, parseKg, parseQty } from './receive';
import { COMPLETION_STATE, CUSTOMER_SHIPMENT_STATUS, docEntry, entry, label, qtyText, SALES_ORDER_STATUS, serviceQty, SHIPMENT_STATUS, signed } from './labels';
import { dateRange, isPeriodKey, jakartaToday } from './period';

describe('label enum', () => {
	it('status SO sesuai kontrak', () => {
		expect(SALES_ORDER_STATUS.proposed.label).toBe('Diajukan');
		expect(SALES_ORDER_STATUS.cancelled.label).toBe('Dibatalkan');
		expect(SHIPMENT_STATUS.received.label).toBe('Diterima Customer');
	});
	it('tab riwayat customer menamai pengiriman selesai "Ditutup"', () => {
		expect(CUSTOMER_SHIPMENT_STATUS.completed.label).toBe('Ditutup');
		expect(SHIPMENT_STATUS.completed.label).toBe('Selesai');
	});
	it('enum tak dikenal tampil apa adanya; kosong = —', () => {
		expect(label({ a: 'A' }, 'zzz')).toBe('zzz');
		expect(label({ a: 'A' }, null)).toBe('—');
		expect(entry(SALES_ORDER_STATUS, 'baru')).toEqual({ label: 'baru', tone: 'neutral' });
		expect(docEntry('invoice', 'overdue').label).toBe('Jatuh Tempo');
		expect(docEntry('tidak-ada', 'x').label).toBe('x');
	});
	it('kalimat completion_state memuat teks kontrak', () => {
		expect(COMPLETION_STATE.invoice_unpaid.text).toBe('Masih ada invoice yang belum lunas.');
		expect(COMPLETION_STATE.ready.text).toBe('Semua invoice lunas dan barang terkirim. Siap diselesaikan.');
	});
	it('qtyText dan signed', () => {
		expect(qtyText('3', 'ekor')).toBe('3 ekor');
		expect(qtyText('3', null)).toBe('3');
		expect(signed('-1')).toBe('-1');
		expect(signed('1')).toBe('+1');
		expect(signed('0')).toBe('0');
		expect(signed(null)).toBe('—');
	});
});

describe('periode', () => {
	it('rentang bulan ini / lalu / tahun ini', () => {
		expect(dateRange('this_month', '2026-11-13')).toEqual({ from: '2026-11-01', to: '2026-11-30' });
		expect(dateRange('last_month', '2026-01-05')).toEqual({ from: '2025-12-01', to: '2025-12-31' });
		expect(dateRange('this_year', '2026-11-13')).toEqual({ from: '2026-01-01', to: '2026-12-31' });
		expect(dateRange('all', '2026-11-13')).toBeNull();
		expect(dateRange('custom', '2026-11-13')).toBeNull();
		expect(dateRange('custom', '2026-11-13', '2026-11-05', undefined)).toEqual({ from: '2026-11-05', to: '9999-12-31' });
	});
	it('kunci periode & tanggal Jakarta', () => {
		expect(isPeriodKey('this_year')).toBe(true);
		expect(isPeriodKey('minggu')).toBe(false);
		expect(jakartaToday(new Date('2026-11-12T20:00:00Z'))).toBe('2026-11-13');
	});
});

describe('penyusun badan penerimaan pengiriman', () => {
	it('parse kg & qty', () => {
		expect(parseKg('38,5')).toBe(38500);
		expect(parseKg('38.5')).toBe(38500);
		expect(parseKg(' 20 ')).toBe(20000);
		expect(parseKg('')).toBeNull();
		expect(parseKg('abc')).toBeNull();
		expect(parseQty('2')).toBe('2');
		expect(parseQty('x')).toBeNull();
		expect(jakartaIso('2026-11-13T10:42')).toBe('2026-11-13T10:42:00+07:00');
	});
	it('per item: badan lengkap', () => {
		const r = buildReceiveBody({ recipient_name: ' Pak Hasan ', mode: 'per_item', qty_a: '1', kg_a: '19,7', qty_b: '1', kg_b: '15' }, ['a', 'b']);
		expect(r).toEqual({
			ok: true,
			body: {
				recipient_name: 'Pak Hasan',
				mode: 'per_item',
				items: [
					{ item_id: 'a', received_qty: '1', received_weight_g: 19700 },
					{ item_id: 'b', received_qty: '1', received_weight_g: 15000 }
				]
			}
		});
	});
	it('semua galat tampil sekaligus dengan pesan kontrak', () => {
		const r = buildReceiveBody({ recipient_name: '', mode: 'per_item', qty_a: '-1', kg_a: '' }, ['a']);
		expect(r.ok).toBe(false);
		if (!r.ok) {
			expect(r.errors.map((e) => e.field)).toEqual(['recipient_name', 'items.0.received_qty', 'items.0.received_weight_g']);
			expect(r.errors[0].message).toBe('Nama penerima wajib diisi.');
			expect(r.errors[1].message).toBe('Qty diterima tidak boleh kurang dari 0.');
		}
	});
	it('total saja: tidak mengirim field per item', () => {
		const r = buildReceiveBody({ recipient_name: 'Ani', mode: 'total_only', total_qty: '2', total_kg: '34,7', received_at: '2026-11-08T11:10', note: 'ok' }, ['a']);
		expect(r).toEqual({
			ok: true,
			body: { recipient_name: 'Ani', mode: 'total_only', received_at: '2026-11-08T11:10:00+07:00', note: 'ok', total_received_qty: '2', total_received_weight_g: 34700 }
		});
		const bad = buildReceiveBody({ recipient_name: 'Ani', mode: 'total_only' }, []);
		expect(bad.ok).toBe(false);
		if (!bad.ok) expect(bad.errors.map((e) => e.message)).toEqual(['Total qty diterima wajib diisi.', 'Total bobot diterima wajib diisi.']);
	});
});

describe('serviceQty', () => {
	it('menampilkan jumlah per satuan apa adanya dari server', () => {
		expect(serviceQty({ qty: '1050.5', unit: 'karung/plastik PE', quantities: [{ qty: '1000', unit: 'karung' }, { qty: '50.5', unit: 'plastik PE' }] })).toBe('1.000 karung · 50,5 plastik PE');
	});
	it('tanpa order: satuan dari master; master kosong: angka saja, tidak mengarang satuan', () => {
		expect(serviceQty({ qty: '0', unit: 'plastik PE', quantities: [] })).toBe('0 plastik PE');
		expect(serviceQty({ qty: '0', unit: '' })).toBe('0');
	});
});
