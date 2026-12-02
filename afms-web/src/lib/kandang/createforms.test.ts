import { describe, expect, it } from 'vitest';
import {
	feedingBody,
	handoverBody,
	isFeedingField,
	isFeedingRowFilled,
	itemCreateBody,
	itemPatchBody,
	matchEartags,
	parseCount,
	rowFieldRename,
	sentFeedingRows,
	transferBody,
	transferFieldRename,
	validateFeeding,
	validateHandover,
	validateItem,
	validateTransfer,
	type FeedingValues,
	type HandoverValues,
	type ItemValues,
	type TransferValues
} from './createforms';

const TODAY = '2026-11-26';

const feeding = (o: Partial<FeedingValues> = {}): FeedingValues => ({
	time_slot: 'evening',
	date: TODAY,
	pen_id: 'pen-1',
	block_id: '',
	purpose: 'Pakan harian',
	notes: '',
	rows: [
		{ item_id: 'i1', qty: '12', input_unit: 'base' },
		{ item_id: 'i2', qty: '', input_unit: 'base' },
		{ item_id: 'i3', qty: '0', input_unit: 'base' },
		{ item_id: 'i4', qty: '5,5', input_unit: 'package' }
	],
	...o
});

describe('Catat Pemberian Pakan (AFMS-309)', () => {
	it('hanya baris terisi (> 0) yang dikirim; kosong dan 0 dilewati', () => {
		const v = feeding();
		expect(sentFeedingRows(v.rows)).toEqual([0, 3]);
		expect(isFeedingRowFilled({ item_id: 'x', qty: 'abc', input_unit: 'base' })).toBe(true); // tetap divalidasi agar galatnya tampil
		expect(feedingBody(v)).toEqual({
			time_slot: 'evening',
			date: TODAY,
			pen_id: 'pen-1',
			block_id: null,
			purpose: 'Pakan harian',
			notes: null,
			items: [
				{ item_id: 'i1', qty: '12', input_unit: 'base' },
				{ item_id: 'i4', qty: '5.5', input_unit: 'package' }
			]
		});
	});

	it('form sah tanpa galat', () => {
		expect(validateFeeding(feeding(), TODAY)).toEqual({});
	});

	it('semua galat tampil sekaligus dengan pesan kontrak', () => {
		const e = validateFeeding(feeding({ time_slot: '', date: '2026-12-01', pen_id: '', purpose: ' ', rows: [{ item_id: 'i1', qty: '', input_unit: 'base' }] }), TODAY);
		expect(e.time_slot).toBe('Waktu pemberian wajib dipilih.');
		expect(e.date).toBe('Tanggal tidak boleh melewati hari ini.');
		expect(e.pen_id).toBe('Kandang wajib dipilih.');
		expect(e.purpose).toBe('Tujuan wajib diisi.');
		expect(e.items).toBe('Isi jumlah minimal satu jenis pakan.');
	});

	it('jumlah tak sah (huruf, negatif, > 3 desimal) ditolak per baris', () => {
		const e = validateFeeding(feeding({ rows: [{ item_id: 'i1', qty: 'abc', input_unit: 'base' }, { item_id: 'i2', qty: '-1', input_unit: 'base' }, { item_id: 'i3', qty: '1,2345', input_unit: 'base' }] }), TODAY);
		expect(e['items.0.qty']).toBe('Jumlah harus lebih dari 0.');
		expect(e['items.1.qty']).toBe('Jumlah harus lebih dari 0.');
		expect(e['items.2.qty']).toBe('Jumlah harus lebih dari 0.');
	});

	it('galat server items.N.qty dipetakan ke indeks baris asli', () => {
		const rename = rowFieldRename(sentFeedingRows(feeding().rows)); // [0, 3]
		expect(rename('items.0.qty')).toBe('items.0.qty');
		expect(rename('items.1.qty')).toBe('items.3.qty');
		expect(rename('pen_id')).toBe('pen_id');
		expect(isFeedingField('items.3.qty')).toBe(true);
		expect(isFeedingField('officer_id')).toBe(false);
	});
});

const transfer = (o: Partial<TransferValues> = {}): TransferValues => ({
	type: 'pen',
	date: TODAY,
	source_pen_id: 'p1',
	source_block_id: '',
	dest_pen_id: 'p2',
	dest_block_id: 'b2',
	reason: 'separation',
	quarantine_reason: '',
	reason_note: '',
	notes: '',
	livestock_ids: ['l1', 'l2'],
	...o
});

describe('Buat Mutasi (AFMS-205)', () => {
	it('mutasi kandang sah', () => {
		expect(validateTransfer(transfer(), TODAY)).toEqual({});
		expect(transferBody(transfer())).toEqual({
			type: 'pen',
			date: TODAY,
			source_pen_id: 'p1',
			livestock_ids: ['l1', 'l2'],
			dest_pen_id: 'p2',
			dest_block_id: 'b2',
			reason: 'separation',
			notes: null
		});
	});

	it('Mutasi Hewan tidak mengirim field asal; alasan karantina/lainnya mengirim field turunannya', () => {
		const b = transferBody(transfer({ type: 'animal', source_pen_id: 'p1', reason: 'quarantine', quarantine_reason: 'sick' }));
		expect(b).not.toHaveProperty('source_pen_id');
		expect(b).not.toHaveProperty('source_block_id');
		expect(b.quarantine_reason).toBe('sick');
		const o = transferBody(transfer({ reason: 'other', reason_note: ' Selesai adaptasi ' }));
		expect(o.reason_note).toBe('Selesai adaptasi');
		expect(o).not.toHaveProperty('quarantine_reason');
	});

	it('pesan galat persis kontrak', () => {
		const e = validateTransfer(transfer({ type: '', date: '2026-12-31', livestock_ids: [], dest_pen_id: '', dest_block_id: '', reason: '' }), TODAY);
		expect(e.type).toBe('Jenis mutasi wajib dipilih.');
		expect(e.date).toBe('Tanggal mutasi tidak boleh melewati hari ini.');
		expect(e.livestock_ids).toBe('Pilih minimal satu ternak.');
		expect(e.dest_pen_id).toBe('Kandang tujuan wajib dipilih.');
		expect(e.dest_block_id).toBe('Blok tujuan wajib dipilih.');
		expect(e.reason).toBe('Alasan mutasi wajib dipilih.');
		expect(validateTransfer(transfer({ source_pen_id: '' }), TODAY).source_pen_id).toBe('Kandang asal wajib dipilih.');
	});

	it('aturan jenis: kandang harus beda, blok harus kandang sama dan blok berbeda', () => {
		expect(validateTransfer(transfer({ dest_pen_id: 'p1' }), TODAY).dest_pen_id).toBe('Mutasi Kandang harus ke kandang lain.');
		const blk = transfer({ type: 'block', source_pen_id: 'p1', source_block_id: 'b1', dest_pen_id: 'p1', dest_block_id: 'b1' });
		expect(validateTransfer(blk, TODAY).dest_block_id).toBe('Blok tujuan sama dengan blok asal.');
		expect(validateTransfer({ ...blk, dest_pen_id: 'p2', dest_block_id: 'b9' }, TODAY).dest_pen_id).toBe('Mutasi Blok harus di kandang yang sama.');
		expect(validateTransfer({ ...blk, source_block_id: '' }, TODAY).source_block_id).toBe('Blok asal wajib dipilih.');
	});

	it('alasan karantina dan keterangan lainnya wajib; 200 ternak maksimum', () => {
		expect(validateTransfer(transfer({ reason: 'quarantine' }), TODAY).quarantine_reason).toBe('Alasan karantina wajib dipilih.');
		expect(validateTransfer(transfer({ reason: 'quarantine', quarantine_reason: 'birth' }), TODAY).quarantine_reason).toBeUndefined();
		expect(validateTransfer(transfer({ reason: 'other' }), TODAY).reason_note).toBe('Keterangan alasan wajib diisi.');
		expect(validateTransfer(transfer({ reason: 'other', reason_note: 'x'.repeat(121) }), TODAY).reason_note).toBe('Keterangan alasan wajib diisi.');
		expect(validateTransfer(transfer({ livestock_ids: Array.from({ length: 201 }, (_, i) => `l${i}`) }), TODAY).livestock_ids).toBeDefined();
	});

	it('livestock_ids.N dari server dilipat ke satu tempat galat; matchEartags memetakan tempelan ke id', () => {
		expect(transferFieldRename('livestock_ids.3')).toBe('livestock_ids');
		const c = [
			{ livestock_id: 'l1', eartag: 'DMB-0001' },
			{ livestock_id: 'l2', eartag: 'DMB-0002' }
		];
		expect(matchEartags('dmb-0001, DMB-0002\nDMB-9999 dmb-0001', c)).toEqual({ ids: ['l1', 'l2'], missing: ['DMB-9999'] });
	});
});

const handover = (o: Partial<HandoverValues> = {}): HandoverValues => ({
	date: TODAY,
	handover_time: '14:00',
	from_shift_id: 's1',
	to_shift_id: 's2',
	receiver_id: 'u2',
	pen_id: 'p1',
	block_id: '',
	physical_count: '48',
	sick_count: '2',
	quarantine_count: '',
	dead_count: '0',
	feed_status: 'low',
	water_status: 'sufficient',
	issue: '',
	follow_up: '',
	notes: '',
	...o
});

describe('Serah Terima (AFMS-208)', () => {
	it('sah; body tidak memuat jumlah sistem (hitung buta) dan memakai bawaan 0', () => {
		expect(validateHandover(handover(), TODAY)).toEqual({});
		const b = handoverBody(handover());
		expect(b).not.toHaveProperty('system_count');
		expect(b).not.toHaveProperty('giver_id');
		expect(b).toMatchObject({ physical_count: 48, sick_count: 2, quarantine_count: 0, dead_count: 0, block_id: null, issue: null });
	});

	it('pesan galat persis kontrak', () => {
		const e = validateHandover(handover({ handover_time: '', from_shift_id: '', to_shift_id: '', receiver_id: '', pen_id: '', physical_count: '', feed_status: '', water_status: '', date: '2027-01-01' }), TODAY);
		expect(e.handover_time).toBe('Jam serah terima wajib diisi.');
		expect(e.from_shift_id).toBe('Shift asal wajib dipilih.');
		expect(e.to_shift_id).toBe('Shift berikutnya wajib dipilih.');
		expect(e.receiver_id).toBe('Petugas menerima wajib dipilih.');
		expect(e.pen_id).toBe('Kandang wajib dipilih.');
		expect(e.physical_count).toBe('Jumlah fisik wajib diisi.');
		expect(e.feed_status).toBe('Status pakan wajib dipilih.');
		expect(e.water_status).toBe('Status air wajib dipilih.');
		expect(e.date).toBeDefined();
	});

	it('shift harus berbeda; jumlah tak negatif; rentang jumlah fisik', () => {
		expect(validateHandover(handover({ to_shift_id: 's1' }), TODAY).to_shift_id).toBe('Shift berikutnya harus berbeda dari shift asal.');
		expect(validateHandover(handover({ sick_count: '-1' }), TODAY).sick_count).toBe('Jumlah tidak boleh kurang dari 0.');
		expect(validateHandover(handover({ physical_count: '100000' }), TODAY).physical_count).toBeDefined();
		expect(validateHandover(handover({ physical_count: '0' }), TODAY).physical_count).toBeUndefined();
		expect(validateHandover(handover({ handover_time: '24:00' }), TODAY).handover_time).toBe('Jam serah terima wajib diisi.');
		expect(parseCount('12')).toBe(12);
		expect(parseCount('1.5')).toBeNull();
		expect(parseCount('')).toBeNull();
	});
});

const item = (o: Partial<ItemValues> = {}): ItemValues => ({
	name: 'Konsentrat',
	category_id: 'c1',
	unit: 'KG',
	package_unit: 'karung',
	package_size_qty: '50',
	default_supplier_id: '',
	min_qty: '100',
	last_price: '6.000',
	status: 'active',
	...o
});

describe('Item Stok (AFMS-305)', () => {
	it('sah; body create memakai huruf kecil dan harga terakhir', () => {
		expect(validateItem(item())).toEqual({});
		expect(itemCreateBody(item())).toEqual({ name: 'Konsentrat', category_id: 'c1', unit: 'kg', package_unit: 'karung', package_size_qty: '50', min_qty: '100', last_price: 6000, status: 'active' });
	});

	it('pesan galat persis kontrak', () => {
		const e = validateItem(item({ name: '', category_id: '', unit: '', status: '', min_qty: '-1' }));
		expect(e.name).toBe('Nama item wajib diisi.');
		expect(e.category_id).toBe('Kategori wajib dipilih.');
		expect(e.unit).toBe('Satuan wajib diisi.');
		expect(e.status).toBe('Status wajib dipilih.');
		expect(e.min_qty).toBe('Stok minimum tidak boleh kurang dari 0.');
		expect(validateItem(item({ package_unit: 'kg' })).package_unit).toBe('Kemasan tidak boleh sama dengan satuan.');
		expect(validateItem(item({ package_size_qty: '' })).package_size_qty).toBe('Isi per kemasan wajib diisi bila satuan kemasan diisi.');
		expect(validateItem(item({ last_price: 'abc' })).last_price).toBe('Harga terakhir tidak boleh kurang dari 0.');
		expect(validateItem(item({ last_price: 'abc' }), 'edit').last_price).toBeUndefined(); // terkunci saat ubah
	});

	it('PATCH hanya memuat field berubah + version, tidak pernah last_price; kemasan dikosongkan → null', () => {
		const orig = item({ unit: 'kg', last_price: '' });
		expect(itemPatchBody(item({ unit: 'kg', min_qty: '120' }), orig, 7)).toEqual({ min_qty: '120', version: 7 });
		expect(itemPatchBody(item({ unit: 'kg', package_unit: '', package_size_qty: '' }), orig, 3)).toEqual({ package_unit: null, version: 3 });
		expect(itemPatchBody(item({ unit: 'kg', name: 'Konsentrat B' }), orig, 1)).not.toHaveProperty('last_price');
		expect(itemPatchBody(item({ unit: 'kg' }), orig, 1)).toEqual({ version: 1 });
	});
});
