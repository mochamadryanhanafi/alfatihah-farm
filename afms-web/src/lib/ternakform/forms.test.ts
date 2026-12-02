import { describe, expect, it } from 'vitest';
import {
	canAction,
	editPatch,
	editValues,
	emptyExit,
	emptyHealth,
	emptyIntake,
	emptyMortality,
	exitBody,
	healthBody,
	intakeBody,
	isEmptyPatch,
	kgToGrams,
	lossPreview,
	mapError,
	mortalityBody,
	normField,
	rowKey,
	uniqueEartags,
	validateBatch,
	validateEdit,
	validateExit,
	validateHealth,
	validateIntake,
	validateMortality
} from './forms';

const TODAY = '2026-11-26';

describe('kgToGrams', () => {
	it('mengonversi desimal koma/titik ke gram bulat', () => {
		expect(kgToGrams('38,5')).toBe(38500);
		expect(kgToGrams('27.8')).toBe(27800);
		expect(kgToGrams('1.005')).toBe(1005);
		expect(kgToGrams('0')).toBe(0);
	});
	it('menolak isian bukan angka / lebih dari 3 desimal / negatif', () => {
		expect(kgToGrams('')).toBeNull();
		expect(kgToGrams('abc')).toBeNull();
		expect(kgToGrams('1,2345')).toBeNull();
		expect(kgToGrams('-3')).toBeNull();
	});
});

describe('lossPreview', () => {
	it('mengikuti rumus kontrak: 26.400 g × Rp 90.000 = Rp 2.376.000', () => {
		expect(lossPreview(26400, 90000)).toBe(2376000);
	});
});

describe('normField / mapError', () => {
	it('menormalkan eartags.N', () => {
		expect(normField('eartags.3')).toBe('eartags');
		expect(normField('weight_g')).toBe('weight_g');
	});
	it('memetakan galat API apa adanya; field tak dikenal → extra; stale_version → reload', () => {
		const m = mapError(
			{ status: 409, code: 'stale_version', message: 'Data sudah berubah.', fields: [{ field: 'eartag', code: 'duplicate', message: 'Eartag sudah ada sebelumnya.' }, { field: 'zzz', code: 'x', message: 'Lain.' }] },
			['eartag']
		);
		expect(m.errors).toEqual({ eartag: 'Eartag sudah ada sebelumnya.' });
		expect(m.extra).toEqual(['Lain.']);
		expect(m.banner).toBe('Data sudah berubah.');
		expect(m.reload).toBe(true);
	});
});

describe('Ternak Masuk', () => {
	const ctx = { today: TODAY, canPrice: true };
	it('formulir kosong menampilkan SEMUA galat wajib sekaligus dengan pesan kontrak', () => {
		const e = validateIntake({ ...emptyIntake(TODAY), entry_date: '', origin: '', condition: '' }, ctx);
		expect(e.eartag).toBe('Eartag wajib diisi.');
		expect(e.sex).toBe('Kelamin wajib dipilih.');
		expect(e.origin).toBe('Asal ternak wajib dipilih.');
		expect(e.entry_date).toBe('Tanggal masuk wajib diisi.');
		expect(e.initial_weight_g).toBe('Bobot awal wajib diisi.');
		expect(e.pen_id).toBe('Kandang wajib dipilih.');
	});
	it('tanggal masa depan, lahir setelah masuk, warna & catatan terlalu panjang', () => {
		const v = { ...emptyIntake(TODAY), eartag: 'DMB-1', sex: 'male', initial_weight_kg: '27,8', pen_id: 'p', entry_date: '2026-11-27', birth_date: '2026-11-28', eartag_color: 'x'.repeat(31), notes: 'x'.repeat(1001) };
		const e = validateIntake(v, ctx);
		expect(e.entry_date).toBe('Tanggal tidak boleh melewati hari ini.');
		expect(e.birth_date).toBe('Tanggal lahir tidak boleh setelah tanggal masuk.');
		expect(e.eartag_color).toBe('Warna eartag terlalu panjang.');
		expect(e.notes).toBe('Catatan terlalu panjang.');
	});
	it('formulir sah tanpa galat', () => {
		const v = { ...emptyIntake(TODAY), eartag: 'DMB-1', sex: 'male', initial_weight_kg: '27,8', pen_id: 'p' };
		expect(validateIntake(v, ctx)).toEqual({});
	});
	it('badan hanya memuat field sumber sesuai asal; 💰 hanya bila berizin', () => {
		const base = { ...emptyIntake(TODAY), eartag: 'DMB-1', sex: 'male', initial_weight_kg: '27,8', pen_id: 'p', supplier_id: 's', dam_id: 'd', partner_id: 'm', purchase_price: '1850000' };
		const buy = intakeBody({ ...base, origin: 'purchase' }, { today: TODAY, canPrice: true });
		expect(buy).toMatchObject({ supplier_id: 's', purchase_price_amount: 1850000, initial_weight_g: 27800 });
		expect(buy).not.toHaveProperty('dam_id');
		expect(buy).not.toHaveProperty('partner_id');
		// Tanpa izin harga: field 💰 tidak terkirim.
		expect(intakeBody({ ...base, origin: 'purchase' }, { today: TODAY, canPrice: false })).not.toHaveProperty('purchase_price_amount');
		const born = intakeBody({ ...base, origin: 'born_on_farm' }, ctx);
		expect(born).toMatchObject({ dam_id: 'd' });
		expect(born).not.toHaveProperty('supplier_id');
		expect(born).not.toHaveProperty('purchase_price_amount');
		expect(intakeBody({ ...base, origin: 'partner_consignment' }, ctx)).toMatchObject({ partner_id: 'm' });
	});
});

describe('Penimbangan per kandang', () => {
	it('hanya baris terisi; bobot ≤ 0 / bukan angka ditolak per baris; tanpa isian = galat umum', () => {
		const rows = [
			{ id: 'a', eartag: 'A', kg: '30' },
			{ id: 'b', eartag: 'B', kg: '' },
			{ id: 'c', eartag: 'C', kg: '0' },
			{ id: 'd', eartag: 'D', kg: 'x' }
		];
		const r = validateBatch(rows, TODAY, TODAY);
		expect(r.filled.map((x) => x.id)).toEqual(['a', 'c', 'd']);
		expect(r.errors.w_c).toBe('Bobot wajib diisi dan harus lebih dari 0.');
		expect(r.errors.w_d).toBe('Bobot wajib diisi dan harus lebih dari 0.');
		expect(r.errors.w_a).toBeUndefined();
		expect(validateBatch([{ id: 'a', eartag: 'A', kg: '' }], TODAY, TODAY).errors._).toBeTruthy();
		expect(validateBatch([{ id: 'a', eartag: 'A', kg: '1' }], '2026-12-01', TODAY).errors.date).toBe('Tanggal tidak boleh melewati hari ini.');
	});
	it('kunci idempotensi per baris stabil, unik, dan ≤ 64 karakter', () => {
		const attempt = '0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b';
		const k = rowKey(attempt, '01930000-0000-7000-8000-000000001001');
		expect(k).toBe(rowKey(attempt, '01930000-0000-7000-8000-000000001001'));
		expect(k).not.toBe(rowKey(attempt, '01930000-0000-7000-8000-000000001002'));
		expect(k.length).toBeLessThanOrEqual(64);
	});
});

describe('Catat Kesehatan', () => {
	it('eartag unik, huruf besar, urutan terjaga', () => {
		expect(uniqueEartags(['dmb-1', 'DMB-1', ' dmb-2 ', ''])).toEqual(['DMB-1', 'DMB-2']);
	});
	it('semua galat wajib sekaligus; karantina menuntut kandang + blok', () => {
		const e = validateHealth({ ...emptyHealth(TODAY), date: '', status_after: '' }, [], TODAY);
		expect(e.date).toBe('Tanggal wajib diisi.');
		expect(e.eartags).toBe('Tambahkan minimal satu ternak.');
		expect(e.treatment_type_id).toBe('Jenis penanganan wajib dipilih.');
		expect(e.status_after).toBe('Status sesudah penanganan wajib dipilih.');
		const q = validateHealth({ ...emptyHealth(TODAY), treatment_type_id: 't', status_after: 'quarantine' }, ['A'], TODAY);
		expect(q.quarantine_pen_id).toBe('Kandang karantina wajib dipilih.');
		expect(q.quarantine_block_id).toBe('Blok karantina wajib dipilih.');
	});
	it('status `dead` tidak pernah bisa dikirim', () => {
		expect(validateHealth({ ...emptyHealth(TODAY), treatment_type_id: 't', status_after: 'dead' }, ['A'], TODAY).status_after).toBeTruthy();
	});
	it('badan: karantina hanya bila status karantina', () => {
		const v = { ...emptyHealth(TODAY), treatment_type_id: 't', quarantine_pen_id: 'p', quarantine_block_id: 'b', complaint: 'Diare' };
		expect(healthBody({ ...v, status_after: 'active' }, ['A'])).not.toHaveProperty('quarantine_block_id');
		expect(healthBody({ ...v, status_after: 'quarantine' }, ['A'])).toMatchObject({ quarantine_pen_id: 'p', quarantine_block_id: 'b', complaint: 'Diare', eartags: ['A'] });
	});
});

describe('Catat Kematian', () => {
	it('galat wajib dengan pesan kontrak', () => {
		const e = validateMortality({ ...emptyMortality(TODAY), date: '' }, { today: TODAY, showPrice: false });
		expect(e.date).toBe('Tanggal wajib diisi.');
		expect(e.eartag).toBe('Eartag wajib diisi dengan ternak yang masih ada di farm.');
		expect(e.death_weight_g).toBe('Bobot saat mati wajib diisi.');
		expect(e.cause).toBe('Penyebab wajib diisi.');
		expect(e.officer_id).toBe('Petugas wajib dipilih.');
	});
	it('harga/kg 💰 tidak pernah terkirim bila form tidak menampilkannya', () => {
		const v = { ...emptyMortality(TODAY), eartag: 'A', death_weight_kg: '26,4', cause: 'Kembung', officer_id: 'o', price_per_kg: '90000' };
		expect(mortalityBody(v, { showPrice: false })).not.toHaveProperty('price_per_kg_amount');
		expect(mortalityBody(v, { showPrice: true })).toMatchObject({ price_per_kg_amount: 90000, death_weight_g: 26400 });
	});
});

describe('Ternak Keluar manual', () => {
	it('hanya hibah / pindah farm / lainnya', () => {
		expect(validateExit({ ...emptyExit(TODAY), livestock_id: 'x', category: 'sold' }, TODAY).category).toBe('Jenis keluar wajib dipilih.');
		expect(validateExit({ ...emptyExit(TODAY), livestock_id: '' }, TODAY).livestock_id).toBe('Pilih ternak yang akan dicatat keluar.');
		expect(validateExit({ ...emptyExit(TODAY), livestock_id: 'x', exit_weight_kg: '0' }, TODAY).exit_weight_g).toBe('Bobot saat keluar harus lebih dari 0.');
		expect(validateExit({ ...emptyExit(TODAY), livestock_id: 'x' }, TODAY)).toEqual({});
	});
	it('badan hanya memuat isian yang terisi', () => {
		expect(exitBody({ ...emptyExit(TODAY), livestock_id: 'x', exit_weight_kg: '42,5', destination: 'Yayasan' })).toEqual({ livestock_id: 'x', category: 'grant', exit_date: TODAY, exit_weight_g: 42500, destination: 'Yayasan' });
	});
});

describe('Ubah Ternak', () => {
	const detail = {
		eartag: 'DMB-0142',
		sex: 'male',
		breed: { id: 'b1', name: 'Garut' },
		birth_date: '2026-03-14',
		eartag_color: 'Kuning',
		origin: 'purchase',
		supplier: { id: 's1', name: 'UD Berkah' },
		partner: null,
		dam: null,
		entry_date: '2026-09-03',
		purchase_price_amount: 1850000,
		notes: null
	};
	it('nilai awal dari detail; 💰 kosong bila field tidak dikirim', () => {
		expect(editValues(detail).purchase_price).toBe('1850000');
		const { purchase_price_amount: _p, ...noPrice } = detail;
		expect(editValues(noPrice).purchase_price).toBe('');
	});
	it('PATCH hanya memuat field yang berubah + version (tanpa menyentuh tanggal/harga bila tak diubah)', () => {
		const orig = editValues(detail);
		const same = editPatch({ ...orig }, orig, 4, { canPrice: true });
		expect(same).toEqual({ version: 4 });
		expect(isEmptyPatch(same)).toBe(true);
		const p = editPatch({ ...orig, eartag: 'DMB-9', notes: 'baru', birth_date: '' }, orig, 4, { canPrice: true });
		expect(p).toEqual({ version: 4, eartag: 'DMB-9', notes: 'baru', birth_date: null });
	});
	it('asal diubah dari Pembelian mengosongkan supplier (harga beli dikosongkan server, tidak dikirim)', () => {
		const orig = editValues(detail);
		const p = editPatch({ ...orig, origin: 'born_on_farm', dam_id: 'd1' }, orig, 4, { canPrice: true });
		expect(p).toMatchObject({ origin: 'born_on_farm', supplier_id: null, dam_id: 'd1' });
		expect(p).not.toHaveProperty('purchase_price_amount');
	});
	it('tanpa izin 💰 harga beli tidak pernah dikirim', () => {
		const orig = editValues(detail);
		expect(editPatch({ ...orig, purchase_price: '1' }, orig, 4, { canPrice: false })).not.toHaveProperty('purchase_price_amount');
	});
	it('foto: unggahan baru atau hapus', () => {
		const orig = editValues(detail);
		expect(editPatch({ ...orig }, orig, 1, { canPrice: false }, { uploadId: 'u1' })).toMatchObject({ photo_upload_id: 'u1' });
		expect(editPatch({ ...orig }, orig, 1, { canPrice: false }, { remove: true })).toMatchObject({ photo_upload_id: null });
	});
	it('validasi: eartag kosong, tanggal masa depan', () => {
		const orig = editValues(detail);
		const e = validateEdit({ ...orig, eartag: '', birth_date: '2026-12-01', entry_date: '2026-12-02' }, { today: TODAY, canPrice: true });
		expect(e.eartag).toBe('Eartag wajib diisi.');
		expect(e.birth_date).toBe('Tanggal lahir tidak boleh melewati hari ini.');
		expect(e.entry_date).toBe('Tanggal masuk tidak boleh melewati hari ini.');
	});
});

describe('canAction', () => {
	it('memakai allowed_actions bila ada, selain itu fallback izin + status', () => {
		expect(canAction('edit', ['edit'], false)).toBe(true);
		expect(canAction('edit', [], true)).toBe(false);
		expect(canAction('edit', undefined, true)).toBe(true);
		expect(canAction('edit', undefined, false)).toBe(false);
	});
});
