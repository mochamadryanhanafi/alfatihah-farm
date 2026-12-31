import { describe, expect, it } from 'vitest';
import { actorName, formatChangeValue, previewChanges } from './audit';
import { AUDIT_ACTION_LABEL, DATASET_GROUP_LABEL, label, USER_STATUS_LABEL } from './labels';
import { canWriteDataset, formatField, inputValue, listFields, withoutEmptyCode } from './master';
import { bulkSet, collapseChecked, expandChecked } from './roles';
import {
	sampleAuditAll,
	sampleDatasets,
	sampleGeneral,
	samplePermissions,
	sampleRecords,
	sampleRoles,
	sampleTemplates,
	sampleUsers
} from './sample';
import { settingsTabs } from './tabs';
import {
	parseDatasetRecord,
	parseDecimal,
	parseGeneral,
	parseNumbering,
	parsePasswordReset,
	parseRole,
	parseTemplates,
	parseToken,
	parseUser
} from './validate';

describe('label', () => {
	it('memetakan enum dan menampilkan nilai tak dikenal apa adanya', () => {
		expect(label(USER_STATUS_LABEL, 'invited')).toBe('Diundang');
		expect(label(USER_STATUS_LABEL, 'baru_banget')).toBe('baru_banget');
		expect(label(USER_STATUS_LABEL, null)).toBe('—');
		expect(label(AUDIT_ACTION_LABEL, 'reopen')).toBe('Buka Kembali');
		expect(label(DATASET_GROUP_LABEL, 'product_warehouse')).toBe('Produk & Gudang');
	});
});

describe('tab Pengaturan', () => {
	it('super-admin melihat 13 tab (10 DESIGN.md + Farm + Backup + Email); tanpa izin tidak ada', () => {
		expect(settingsTabs(['*'])).toHaveLength(13);
		expect(settingsTabs([])).toHaveLength(0);
		// Import Massal ada di menu samping, bukan tab Pengaturan.
		expect(settingsTabs(['*']).some((t) => t.href === '/imports')).toBe(false);
	});
	it('hanya tab yang diizinkan, tab pertama = Umum untuk settings.view', () => {
		const t = settingsTabs(['settings.view', 'audit.view']);
		expect(t.map((x) => x.title)).toEqual(['Umum', 'Audit Trail', 'Bahasa', 'Nomor Dokumen', 'Template Dokumen']);
		expect(t.map((x) => x.href)).toEqual(['/settings/general', '/settings/audit', '/settings/language', '/settings/numbering', '/settings/templates']);
	});
});

describe('validasi Umum', () => {
	const ok = {
		'company.name': 'Alfatihah Farm',
		'operations.animal_id_prefix': 'afb',
		'operations.weight_change_threshold_percent': '30',
		'operations.max_weight_kg': '250,5',
		'operations.pen_utilization_warning_percent': '90',
		'operations.default_block_capacity': '30',
		'operations.near_expiry_days': '7'
	};
	it('isian benar: awalan huruf besar, kg → gram', () => {
		const r = parseGeneral(ok, false);
		expect(r.errors).toEqual({});
		const b = r.body as { operations: { animal_id_prefix: string; max_weight_g: number; enforce_block_capacity: boolean } };
		expect(b.operations.animal_id_prefix).toBe('AFB');
		expect(b.operations.max_weight_g).toBe(250_500);
		expect(b.operations.enforce_block_capacity).toBe(false);
	});
	it('menampilkan SEMUA galat sekaligus dengan pesan kontrak', () => {
		const r = parseGeneral(
			{
				'company.name': ' ',
				'company.phone': 'abc',
				'company.email': 'x',
				'operations.animal_id_prefix': 'a',
				'operations.weight_change_threshold_percent': '0',
				'operations.max_weight_kg': '5000',
				'operations.pen_utilization_warning_percent': '101',
				'operations.default_block_capacity': '0',
				'operations.near_expiry_days': '400'
			},
			false
		);
		expect(r.errors['company.name']).toBe('Nama perusahaan wajib diisi.');
		expect(r.errors['company.phone']).toBe('Nomor telepon tidak valid.');
		expect(r.errors['company.email']).toBe('Format email tidak valid.');
		expect(r.errors['operations.animal_id_prefix']).toBe('Awalan Animal ID tidak valid.');
		expect(r.errors['operations.weight_change_threshold_percent']).toBe('Batas perubahan bobot harus 1–100 %.');
		expect(r.errors['operations.max_weight_kg']).toBe('Bobot maksimum harus 1–1.000 kg.');
		expect(r.errors['operations.pen_utilization_warning_percent']).toBe('Batas utilisasi harus 1–100 %.');
		expect(r.errors['operations.default_block_capacity']).toBe('Kapasitas blok harus 1–1.000.');
		expect(r.errors['operations.near_expiry_days']).toBe('Hari hampir kedaluwarsa harus 1–365.');
	});
	it('hapus logo dikirim sebagai null; bukan bila tak dicentang', () => {
		expect((parseGeneral({ ...ok, 'company.remove_logo': 'on' }, false).body as { company: Record<string, unknown> }).company.logo_upload_id).toBeNull();
		expect('logo_upload_id' in (parseGeneral(ok, false).body as { company: object }).company).toBe(false);
	});
	it('harga kematian 💰: diabaikan tanpa izin; kosong → null; diisi → tervalidasi', () => {
		type OpBody = { operations: Record<string, unknown> };
		expect('mortality_default_price_per_kg_amount' in (parseGeneral(ok, false).body as OpBody).operations).toBe(false);
		expect((parseGeneral(ok, true).body as OpBody).operations.mortality_default_price_per_kg_amount).toBeNull();
		const r = parseGeneral({ ...ok, 'operations.mortality_default_price_per_kg_amount': '95000' }, true);
		expect(r.errors).toEqual({});
		expect((r.body as OpBody).operations.mortality_default_price_per_kg_amount).toBe(95000);
		const bad = parseGeneral({ ...ok, 'operations.mortality_default_price_per_kg_amount': '-1' }, true);
		expect(bad.errors['operations.mortality_default_price_per_kg_amount']).toBe('Harga per kg tidak valid.');
	});
	it('parseDecimal menerima koma dan titik', () => {
		expect(parseDecimal('12,5')).toBe(12.5);
		expect(parseDecimal('abc')).toBeNaN();
		expect(parseDecimal('')).toBeNaN();
	});
});

describe('validasi Nomor Dokumen', () => {
	const base = { style: 'simple', 'prefixes.invoice': 'INV', 'prefixes.weigh_note': 'NT', 'prefixes.receipt': 'KW', 'prefixes.delivery_note': 'SJ', 'prefixes.sales_order': 'SO' };
	it('sederhana lolos; kode tetap dibuang', () => {
		const r = parseNumbering({ ...base, formal_fixed_code: 'SI/AFB' });
		expect(r.errors).toEqual({});
		expect((r.body as { formal_fixed_code: unknown }).formal_fixed_code).toBeNull();
	});
	it('formal wajib kode tetap; awalan kembar & kosong ditolak', () => {
		const r = parseNumbering({ ...base, style: 'formal', 'prefixes.receipt': 'INV', 'prefixes.sales_order': '' });
		expect(r.errors.formal_fixed_code).toBe('Kode tetap wajib diisi untuk gaya formal.');
		expect(r.errors['prefixes.receipt']).toBe('Awalan tidak boleh sama dengan dokumen lain.');
		expect(r.errors['prefixes.sales_order']).toBe('Awalan wajib diisi.');
	});
	it('gaya tak dikenal', () => expect(parseNumbering({ ...base, style: 'x' }).errors.style).toBe('Gaya penomoran tidak dikenal.'));
});

describe('validasi Template Dokumen', () => {
	const ok = { default_tax_percent: '11', 'chiller.work_start_time': '08:00', 'chiller.work_end_time': '17:00', 'chiller.rate_per_km_amount': '5000', 'chiller.driver_overtime_rate_per_hour_amount': '25000' };
	it('lolos dan membawa tarif hanya bila withChiller', () => {
		expect(parseTemplates(ok, true).errors).toEqual({});
		expect('rate_per_km_amount' in ((parseTemplates(ok, true).body as { chiller: object }).chiller)).toBe(true);
		expect('rate_per_km_amount' in ((parseTemplates(ok, false).body as { chiller: object }).chiller)).toBe(false);
	});
	it('galat kontrak: pajak, tarif, jam', () => {
		const r = parseTemplates({ ...ok, default_tax_percent: '101', 'chiller.rate_per_km_amount': '-1', 'chiller.work_start_time': '18:00' }, true);
		expect(r.errors.default_tax_percent).toBe('Pajak harus 0–100 %.');
		expect(r.errors['chiller.rate_per_km_amount']).toBe('Tarif harus 0 atau lebih.');
		expect(r.errors['chiller.work_start_time']).toBe('Jam kerja mulai harus sebelum jam selesai.');
	});
});

describe('validasi token, user, role', () => {
	it('token: nama minimal 3 karakter', () => {
		expect(parseToken({ name: 'ab' }).errors.name).toBe('Nama token wajib diisi (minimal 3 karakter).');
		expect(parseToken({ name: 'Android Timbang' }).errors).toEqual({});
	});
	it('user baru: password atau undangan, minimal satu farm', () => {
		const e = parseUser({ name: '', email: '', 'role.f1': '' }, 'create', ['f1']).errors;
		expect(e.name).toBe('Nama wajib diisi.');
		expect(e.email).toBe('Email wajib diisi.');
		expect(e.memberships).toBe('Pilih minimal satu farm dan role.');
		expect(e.password).toBe('Isi password atau kirim undangan.');
		const ok = parseUser({ name: 'A', email: 'A@B.id', 'role.f1': 'r1', send_invitation: 'on' }, 'create', ['f1']);
		expect(ok.errors).toEqual({});
		expect(ok.body).toMatchObject({ email: 'a@b.id', memberships: [{ farm_id: 'f1', role_id: 'r1' }], send_invitation: true });
		expect(parseUser({ name: 'A', email: 'a@b.id', 'role.f1': 'r1', password: 'abc', password_confirmation: 'abc' }, 'create', ['f1']).errors.password).toBe('Password minimal 8 karakter.');
	});
	it('reset password: set_password butuh 8 karakter', () => {
		expect(parsePasswordReset({ mode: 'send_invitation' }).errors).toEqual({});
		expect(parsePasswordReset({ mode: 'set_password', password: '1' }).errors.password).toBe('Password minimal 8 karakter.');
	});
	it('role: nama, beranda, kode', () => {
		const e = parseRole({ name: '', home_variant: '', code: 'Bad Code' }, 'create', []).errors;
		expect(e.name).toBe('Nama role wajib diisi.');
		expect(e.home_variant).toBe('Pilih tampilan beranda.');
		expect(e.code).toBe('Kode role tidak valid.');
		expect(parseRole({ name: 'X', home_variant: 'manager' }, 'edit', ['a.b']).body).toMatchObject({ permissions: ['a.b'] });
	});
});

describe('validasi master data menurut katalog', () => {
	const ds = sampleDatasets(['*']);
	const field = (key: string) => ds.find((d) => d.key === key)!.fields;
	it('pesan baku wajib/di luar batas/tidak valid', () => {
		const r = parseDatasetRecord({ name: '', capacity: '0', side: 'x', pen_id: '', line_no: '1', row_no: '1' }, field('blocks'));
		expect(r.errors.name).toBe('Nama wajib diisi.');
		expect(r.errors.capacity).toBe('Kapasitas di luar batas (1–1000).');
		expect(r.errors.side).toBe('Sisi tidak valid.');
		expect(r.errors.pen_id).toBe('Kandang wajib diisi.');
	});
	it('rupiah dengan titik ribuan tidak dibaca sebagai desimal', () => {
		const price = (text: string) => parseDatasetRecord({ name: 'Pupuk', kind: 'fertilizer', unit: 'plastik PE', default_price_amount: text }, field('sales-services'));
		for (const text of ['15000', '15.000', 'Rp 15.000']) expect(price(text)).toMatchObject({ errors: {}, body: { default_price_amount: 15_000, unit: 'plastik PE' } });
		for (const text of ['12,5', '-1', 'abc']) expect(price(text).errors.default_price_amount).toBe('Harga Bawaan tidak valid.');
		expect(price('0').errors.default_price_amount).toBe('Harga Bawaan di luar batas (1–).');
		const t = parseTemplates({ default_tax_percent: '11', 'chiller.work_start_time': '08:00', 'chiller.work_end_time': '17:00', 'chiller.rate_per_km_amount': '5.000', 'chiller.driver_overtime_rate_per_hour_amount': 'Rp 25.000' }, true);
		expect(t).toMatchObject({ errors: {}, body: { chiller: { rate_per_km_amount: 5000, driver_overtime_rate_per_hour_amount: 25_000 } } });
	});
	it('gram dari kg, kode kosong = null, boolean', () => {
		const r = parseDatasetRecord({ name: 'Grade X', min_weight_g: '25', max_weight_g: '' }, field('weight-grades'));
		expect(r.errors).toEqual({});
		expect(r.body).toMatchObject({ min_weight_g: 25_000, max_weight_g: null, code: null, is_active: false });
		expect(withoutEmptyCode(r.body)).not.toHaveProperty('code');
	});
});

describe('Hak Akses', () => {
	const cat = samplePermissions(['*']);
	it('memperluas wildcard dan *', () => {
		const c = expandChecked(['livestock.*', 'dashboard.view'], cat);
		expect(c.has('livestock.view') && c.has('livestock.manage') && c.has('dashboard.view')).toBe(true);
		expect(c.has('weighing.view')).toBe(false);
		expect(expandChecked(['*'], cat).size).toBe(cat.reduce((n, m) => n + m.actions.length, 0));
	});
	it('mempertahankan wildcard & izin di luar katalog saat disimpan', () => {
		const original = ['livestock.*', 'dashboard.view', 'domain_baru.aksi'];
		const out = collapseChecked(expandChecked(original, cat), original, cat);
		expect(out).toContain('livestock.*');
		expect(out).toContain('dashboard.view');
		expect(out).toContain('domain_baru.aksi');
		expect(out).not.toContain('livestock.view');
	});
	it('sebagian aksi → eksplisit', () => {
		const original = ['livestock.*'];
		const c = expandChecked(original, cat);
		c.delete('livestock.manage');
		expect(collapseChecked(c, original, cat)).toEqual(['livestock.view']);
	});
	it('tombol massal tidak menyentuh izin yang tak boleh diberikan', () => {
		const limited = samplePermissions(['dashboard.view', 'livestock.view']);
		const all = bulkSet('all', new Set(), limited);
		expect([...all].sort()).toEqual(['dashboard.view', 'livestock.view']);
		const locked = new Set(['audit.view']);
		expect(bulkSet('none', locked, limited).has('audit.view')).toBe(true);
		expect([...bulkSet('view', new Set(), samplePermissions(['*']))].every((p) => p.endsWith('.view'))).toBe(true);
	});
});

describe('Master Data helper', () => {
	const ds = sampleDatasets(['*']);
	const get = (k: string) => ds.find((d) => d.key === k)!;
	it('format field: uang, gram, enum, ref, boolean, tanpa batas', () => {
		const types = sampleRecords('animal-types', ['*'])[0];
		const money = get('animal-types').fields.find((f) => f.key === 'default_price_amount')!;
		expect(formatField(money, types)).toBe('Rp 62.000');
		const grade = sampleRecords('weight-grades', ['*']);
		const maxG = get('weight-grades').fields.find((f) => f.key === 'max_weight_g')!;
		expect(formatField(maxG, grade[2])).toBe('Tanpa batas');
		expect(formatField(maxG, grade[0])).toBe('25 kg');
		const blk = sampleRecords('blocks', ['*'])[0];
		expect(formatField(get('blocks').fields.find((f) => f.key === 'pen_id')!, blk)).toBe('Kandang 2');
		expect(formatField(get('blocks').fields.find((f) => f.key === 'side')!, blk)).toBe('Kiri');
		expect(formatField(get('blocks').fields.find((f) => f.key === 'is_quarantine')!, blk)).toBe('Tidak');
	});
	it('daftar menampilkan paling banyak 4 kolom, tanpa teks panjang', () => {
		expect(listFields(get('suppliers')).every((f) => f.type !== 'text')).toBe(true);
		expect(listFields(get('blocks')).length).toBeLessThanOrEqual(4);
	});
	it('izin tulis: master.manage DAN izin dataset', () => {
		const can = (set: string[]) => (p: string) => set.includes(p);
		expect(canWriteDataset(can(['master.manage']), { write_permission: 'master.manage' })).toBe(true);
		expect(canWriteDataset(can(['master.manage']), { write_permission: 'farm.admin' })).toBe(false);
		expect(canWriteDataset(can([]), { write_permission: 'master.manage' })).toBe(false);
	});
	it('nilai awal input: gram → kg koma', () => {
		const f = get('weight-grades').fields.find((x) => x.key === 'min_weight_g')!;
		expect(inputValue(f, { ...sampleRecords('weight-grades', ['*'])[1] })).toBe('25');
		expect(inputValue(f, null)).toBe('');
	});
});

describe('data contoh menurut izin', () => {
	it('uang master data hanya untuk finance.view (manager dengan master.manage tidak melihat rupiah)', () => {
		const rec = (p: string[]) => sampleRecords('animal-types', p)[0];
		expect(rec(['master.view']).default_price_amount).toBeUndefined();
		expect(rec(['master.manage']).default_price_amount).toBeUndefined();
		expect(rec(['finance.view']).default_price_amount).toBe(62_000);
		expect(rec(['*']).default_price_amount).toBe(62_000);
		const money = (p: string[]) => sampleDatasets(p).find((d) => d.key === 'animal-types')!.fields.some((f) => f.is_money);
		expect(money(['master.manage'])).toBe(false);
		expect(money(['finance.view'])).toBe(true);
	});
	it('tarif chiller hanya untuk finance.view', () => {
		expect(sampleTemplates(['settings.view']).chiller.rate_per_km_amount).toBeUndefined();
		expect(sampleTemplates(['settings.manage']).chiller.rate_per_km_amount).toBeUndefined();
		expect(sampleTemplates(['finance.view']).chiller.rate_per_km_amount).toBe(5000);
	});
	it('audit: perubahan uang disembunyikan tanpa finance.view; nilai & is_money tak bocor', () => {
		const hidden = sampleAuditAll(['audit.view'])[0];
		const total = hidden.changes!.find((c) => c.field === 'total_amount')!;
		expect(total.is_redacted).toBe(true);
		expect(total).not.toHaveProperty('old');
		expect(total).not.toHaveProperty('new');
		expect(JSON.stringify(sampleAuditAll(['audit.view']))).not.toContain('4100000');
		const shown = sampleAuditAll(['finance.view'])[0].changes!.find((c) => c.field === 'total_amount')!;
		expect(shown.new).toBe(4_100_000);
		expect(shown).not.toHaveProperty('is_money');
		expect(sampleAuditAll(['*'])[0].changes_preview!.length).toBeLessThanOrEqual(4);
	});
	it('katalog izin: grantable mengikuti izin pemanggil', () => {
		const cat = samplePermissions(['livestock.view']);
		expect(cat.find((m) => m.module === 'livestock')!.actions.map((a) => a.grantable)).toEqual([true, false]);
	});
	it('contoh dasar konsisten dengan kontrak', () => {
		expect(sampleGeneral().operations.max_weight_g).toBe(250_000);
		expect(sampleRoles().find((r) => r.code === 'super_admin')!.permissions).toEqual(['*']);
		expect(sampleUsers().map((u) => u.status)).toEqual(['active', 'active', 'invited', 'inactive']);
		expect(sampleDatasets(['*'])).toHaveLength(24);
	});
});

describe('Audit helper', () => {
	it('format nilai', () => {
		expect(formatChangeValue(null)).toBe('—');
		expect(formatChangeValue(true)).toBe('Ya');
		expect(formatChangeValue(4_100_000)).toBe((4_100_000).toLocaleString('id-ID'));
		expect(formatChangeValue('2026-11-17')).toBe('2026-11-17');
	});
	it('pratinjau maksimal 4 dan aktor sistem', () => {
		const changes = Array.from({ length: 6 }, (_, i) => ({ field: `f${i}`, label: `F${i}`, is_redacted: false }));
		expect(previewChanges({ changes })).toHaveLength(4);
		expect(actorName({ actor: null })).toBe('Sistem');
	});
});
