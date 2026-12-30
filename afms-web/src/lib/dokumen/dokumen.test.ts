import { describe, expect, it } from 'vitest';
import { successMessage } from './actions.server';
import {
	DELIVERY_MSG,
	deliveryBody,
	deliveryPatchBody,
	rowsFromItems,
	gramsToKg,
	hasDeliveryErrors,
	kgToGrams,
	parseQtyPositive,
	readDeliveryHeader,
	readDeliveryRows,
	splitApiFieldErrors,
	validateDelivery,
	type DeliveryRow
} from './delivery';
import { exportFilters, parseExportFormat } from './export.server';
import { uploadErrorMessage } from './foto';
import { TRANSFER_MSG, readTransfer, transferBody, validateTransfer } from './transfer';

function fd(entries: [string, string][]): FormData {
	const f = new FormData();
	for (const [k, v] of entries) f.append(k, v);
	return f;
}

describe('surat jalan: konversi', () => {
	it('kg <-> gram', () => {
		expect(kgToGrams('38,5')).toBe(38500);
		expect(kgToGrams('38.5')).toBe(38500);
		expect(kgToGrams(' ')).toBeNull();
		expect(kgToGrams('abc')).toBeNaN();
		expect(kgToGrams('-1')).toBe(-1000);
		expect(gramsToKg(38500)).toBe('38,5');
		expect(gramsToKg(20000)).toBe('20');
		expect(gramsToKg(null)).toBe('');
	});
	it('qty > 0', () => {
		expect(parseQtyPositive('1')).toBe('1');
		expect(parseQtyPositive('2,5')).toBe('2.5');
		expect(parseQtyPositive('0')).toBeNull();
		expect(parseQtyPositive('-1')).toBeNull();
		expect(parseQtyPositive('x')).toBeNull();
	});
});

const row = (o: Partial<DeliveryRow> = {}): DeliveryRow => ({ k: 0, invoice_item_id: '', title: '', subtitle: '', unit: '', qty: '1', weight_kg: '', note: '', ...o });
const header = (o: Record<string, string> = {}) =>
	readDeliveryHeader(fd(Object.entries({ type: 'live_animal', customer_id: 'c1', destination: 'Solo', ...o })));

describe('surat jalan: validasi saat simpan', () => {
	it('menampilkan semua galat sekaligus dengan pesan kontrak', () => {
		const v = readDeliveryHeader(fd([['destination', ' ']]));
		const e = validateDelivery(v, []);
		expect(e.fields.type).toBe(DELIVERY_MSG.type);
		expect(e.fields.customer_id).toBe('Customer wajib dipilih.');
		expect(e.fields.destination).toBe('Tujuan / alamat kirim wajib diisi.');
		expect(e.items).toBe('Tambahkan minimal satu item barang.');
		expect(hasDeliveryErrors(e)).toBe(true);
	});
	it('batas panjang & tanggal', () => {
		const e = validateDelivery(
			header({ date: '2026-13-40', purpose: 'x'.repeat(121), vehicle: 'x'.repeat(61), plate_number: 'x'.repeat(16), driver_name: 'x'.repeat(81), note: 'x'.repeat(501), origin_unit: 'x'.repeat(81), destination_unit: 'x'.repeat(81) }),
			[row()]
		);
		expect(Object.keys(e.fields).sort()).toEqual(['date', 'destination_unit', 'driver_name', 'note', 'origin_unit', 'plate_number', 'purpose', 'vehicle']);
		expect(e.fields.plate_number).toBe('Nomor polisi terlalu panjang.');
	});
	it('galat baris: qty, bobot, keterangan', () => {
		const e = validateDelivery(header(), [row({ qty: '0' }), row({ k: 1, weight_kg: '-1' }), row({ k: 2, note: 'x'.repeat(161) }), row({ k: 3 })]);
		expect(e.rows[0]).toEqual({ qty: 'Jumlah harus lebih dari 0.' });
		expect(e.rows[1]).toEqual({ weight_g: 'Bobot tidak boleh kurang dari 0.' });
		expect(e.rows[2]).toEqual({ note: 'Keterangan terlalu panjang.' });
		expect(e.rows[3]).toBeUndefined();
	});
	it('valid → tanpa galat; badan permintaan sesuai kontrak', () => {
		const rows = [row({ invoice_item_id: 'i1', qty: '1', weight_kg: '38,5' }), row({ k: 1, qty: '', note: 'Pakan' })];
		const v = header({ invoice_id: 'inv', date: '2026-11-13', vehicle: 'Mobil' });
		expect(hasDeliveryErrors(validateDelivery(v, rows))).toBe(false);
		const b = deliveryBody(v, rows) as { items: Record<string, unknown>[] } & Record<string, unknown>;
		expect(b.invoice_id).toBe('inv');
		expect(b.date).toBe('2026-11-13');
		expect(b.purpose).toBeNull();
		expect(b.items[0]).toEqual({ invoice_item_id: 'i1', weight_g: 38500, qty: '1', note: null });
		expect(b.items[1]).toEqual({ invoice_item_id: null, weight_g: null, qty: '1', note: 'Pakan' });
	});
	it('tanggal kosong tidak dikirim (bawaan server)', () => {
		expect('date' in deliveryBody(header(), [row()])).toBe(false);
	});
});

describe('ubah surat jalan', () => {
	const v = header({ invoice_id: 'inv', date: '2026-11-13', driver_name: 'Uji' });
	it('belum berangkat: item ikut dikirim; customer hanya untuk surat jalan mandiri', () => {
		const b = deliveryPatchBody(v, [row({ invoice_item_id: 'i1', weight_kg: '38,5' })], 3, false) as { items: unknown[] } & Record<string, unknown>;
		expect(b.version).toBe(3);
		expect(b.items).toEqual([{ invoice_item_id: 'i1', weight_g: 38500, qty: '1', note: null }]);
		expect(b).not.toHaveProperty('customer_id');
		expect(b).not.toHaveProperty('invoice_id');
		expect(deliveryPatchBody(header({ customer_id: 'c2' }), [row()], 1, false)).toHaveProperty('customer_id', 'c2');
	});
	it('sudah berangkat: hanya header pengantaran, tanpa memeriksa yang terkunci', () => {
		const b = deliveryPatchBody(v, [], 3, true);
		for (const k of ['date', 'type', 'customer_id', 'items']) expect(b).not.toHaveProperty(k);
		expect(b.driver_name).toBe('Uji');
		expect(hasDeliveryErrors(validateDelivery(header({ type: '', customer_id: '' }), [], { itemsLocked: true }))).toBe(false);
		expect(validateDelivery(header({ destination: '' }), [], { itemsLocked: true }).fields.destination).toBe('Tujuan / alamat kirim wajib diisi.');
	});
	it('tanggal wajib saat mengubah', () => {
		expect(validateDelivery(header({ date: '' }), [row()], { dateRequired: true }).fields.date).toBe('Tanggal tidak valid.');
	});
	it('item API menjadi baris form', () => {
		const [a, m] = rowsFromItems([
			{ invoice_item_id: 'i1', title: 'DMB-1', subtitle: null, unit: 'ekor', qty: '1', weight_g: 38500, note: null },
			{ invoice_item_id: null, title: 'Baris 2', subtitle: null, unit: 'pcs', qty: '2', weight_g: 0, note: 'Tali' }
		]);
		expect(a).toMatchObject({ k: 0, invoice_item_id: 'i1', title: 'DMB-1', weight_kg: '38,5', note: '' });
		expect(m).toMatchObject({ k: 1, invoice_item_id: '', title: '', weight_kg: '', note: 'Tali' });
	});
});

describe('surat jalan: isian & galat API', () => {
	it('membaca baris paralel menurut urutan', () => {
		const rows = readDeliveryRows(
			fd([
				['item_invoice_item_id', 'a'],
				['item_invoice_item_id', ''],
				['item_title', 'DMB-1'],
				['item_title', ''],
				['item_qty', '1'],
				['item_qty', '2'],
				['item_weight_kg', '38,5'],
				['item_weight_kg', ''],
				['item_note', ''],
				['item_note', 'Tali']
			])
		);
		expect(rows).toHaveLength(2);
		expect(rows[0]).toMatchObject({ invoice_item_id: 'a', title: 'DMB-1', qty: '1', weight_kg: '38,5' });
		expect(rows[1]).toMatchObject({ invoice_item_id: '', qty: '2', note: 'Tali' });
	});
	it('memisahkan galat API: header, baris, lainnya', () => {
		const s = splitApiFieldErrors([
			{ field: 'destination', code: 'invalid', message: 'A' },
			{ field: 'items[2].qty', code: 'invalid', message: 'B' },
			{ field: 'items.0.invoice_item_id', code: 'invalid', message: 'C' },
			{ field: 'items', code: 'invalid', message: 'D' },
			{ field: 'zzz', code: 'invalid', message: 'E' }
		]);
		expect(s.header).toEqual({ destination: 'A' });
		expect(s.rows[2]).toEqual({ qty: 'B' });
		expect(s.rows[0]).toEqual({ invoice_item_id: 'C' });
		expect(s.other).toEqual(['D', 'E']);
	});
});

describe('perpindahan ABK', () => {
	it('semua galat sekaligus, pesan kontrak', () => {
		const e = validateTransfer(readTransfer(fd([])));
		expect(e).toEqual({
			employee_id: TRANSFER_MSG.employee,
			pen_id: 'Kandang tujuan wajib dipilih.',
			block_id: 'Blok tujuan wajib dipilih.',
			shift: 'Shift tujuan wajib dipilih.',
			effective_date: 'Tanggal efektif wajib diisi.',
			reason: 'Alasan wajib diisi.'
		});
	});
	it('alasan spasi saja dianggap kosong; tanggal tak sah ditolak', () => {
		const v = readTransfer(fd([['employee_id', 'e'], ['pen_id', 'p'], ['block_id', 'b'], ['shift', 'morning'], ['effective_date', '2026-02-30'], ['reason', '   ']]));
		expect(Object.keys(validateTransfer(v)).sort()).toEqual(['effective_date', 'reason']);
	});
	it('valid → badan hanya enam field kontrak (tanpa type/from)', () => {
		const v = readTransfer(fd([['employee_id', 'e'], ['pen_id', 'p'], ['block_id', 'b'], ['shift', 'morning'], ['effective_date', '2026-11-17'], ['reason', ' Rotasi ']]));
		expect(validateTransfer(v)).toEqual({});
		expect(transferBody(v)).toEqual({ employee_id: 'e', pen_id: 'p', block_id: 'b', shift: 'morning', effective_date: '2026-11-17', reason: 'Rotasi' });
	});
});

describe('ekspor', () => {
	it('format dibatasi ke yang didukung sumber', () => {
		expect(parseExportFormat('pdf', ['xlsx', 'csv'])).toBeNull();
		expect(parseExportFormat('pdf', ['pdf', 'xlsx', 'csv'])).toBe('pdf');
		expect(parseExportFormat(null, ['xlsx'])).toBeNull();
	});
	it('saringan = periode terselesaikan + parameter daftar; tanpa kursor', () => {
		const u = new URL('http://x/costs?q=pakan&cursor=abc&status=posted&junk=1');
		expect(exportFilters(u, ['q', 'status'])).toEqual({ q: 'pakan', status: 'posted', period: 'this_month' });
		const c = new URL('http://x/costs?period=custom&from=2026-11-01&to=2026-11-30');
		expect(exportFilters(c, [])).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-30' });
		const bad = new URL('http://x/costs?period=custom&from=2026-11-30&to=2026-11-01');
		expect(exportFilters(bad, [])).toEqual({ period: 'this_month' });
	});
});

describe('unggah foto & peringatan', () => {
	it('pesan unggahan: field file lebih dulu, lalu pesan umum', () => {
		expect(uploadErrorMessage({ message: 'Umum', fields: [{ field: 'file', code: 'too_large', message: 'Ukuran berkas terlalu besar.' }] })).toBe('Ukuran berkas terlalu besar.');
		expect(uploadErrorMessage({ message: 'Umum', fields: [] })).toBe('Umum');
	});
	it('pesan sukses memuat peringatan server dan nomor SELISIH', () => {
		expect(successMessage('OK.', undefined)).toBe('OK.');
		expect(successMessage('OK.', [{ code: 'shipment_variance', message: 'Selisih −1 qty.' }], { number: 'SELISIH-2026-11-0003' })).toBe('OK. Selisih −1 qty. Dokumen selisih: SELISIH-2026-11-0003.');
		expect(successMessage('OK.', [{ code: 'x' }, null], null)).toBe('OK.');
	});
});
