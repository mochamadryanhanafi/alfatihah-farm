// DATA CONTOH (fiktif) untuk Pengaturan, dibuat dari bentuk di afms-api/docs/endpoints/07-web-admin.md.
// Dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan). Halaman wajib menandainya
// ("Data contoh"). Meniru server: field uang 💰 dan perubahan uang dihilangkan menurut izin.
import { can } from '#lib/auth/can';
import audit from './sample/audit.json';
import general from './sample/general.json';
import language from './sample/language.json';
import numbering from './sample/numbering.json';
import roles from './sample/roles.json';
import system from './sample/system.json';
import templates from './sample/templates.json';
import tokens from './sample/tokens.json';
import users from './sample/users.json';
import type {
	ApiToken,
	AuditLog,
	Change,
	Dataset,
	DatasetField,
	DatasetRecord,
	DocumentTemplates,
	FieldType,
	GeneralSettings,
	LanguageSettings,
	NumberingSettings,
	PermissionModule,
	Role,
	SystemInfo,
	User
} from './types';

const clone = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T;

export const sampleGeneral = (): GeneralSettings => clone(general) as GeneralSettings;
export const sampleNumbering = (): NumberingSettings => clone(numbering) as NumberingSettings;
export const sampleLanguage = (): LanguageSettings => clone(language) as LanguageSettings;
export const sampleSystem = (): SystemInfo => clone(system) as SystemInfo;
export const sampleTokens = (): ApiToken[] => clone(tokens) as ApiToken[];
export const sampleRoles = (): Role[] => clone(roles) as Role[];
export const sampleUsers = (): User[] => clone(users) as User[];

/**
 * 💰 `chiller.*_amount`: kontrak §6.1.3 mengirimnya bila `finance.view` ATAU `settings.manage`. Data contoh sengaja lebih ketat
 * (hanya `finance.view`) agar manager/ABK tak melihat rupiah (AGENT-BRIEF §4); server asli tetap penentu.
 */
export function canSeeSettingsMoney(permissions: readonly string[]): boolean {
	return can(permissions, 'finance.view');
}
/**
 * 💰 field uang master data: kontrak §6.2.1 (WA-8) mengirimnya bila `finance.view` ATAU `master.manage`. Data contoh sengaja
 * hanya untuk `finance.view` (manager punya master.manage tetapi tak boleh melihat rupiah — AGENT-BRIEF §4).
 */
export function canSeeMasterMoney(permissions: readonly string[]): boolean {
	return can(permissions, 'finance.view');
}

export function sampleTemplates(permissions: readonly string[]): DocumentTemplates {
	const t = clone(templates) as DocumentTemplates;
	if (!canSeeSettingsMoney(permissions)) {
		delete t.chiller.rate_per_km_amount;
		delete t.chiller.driver_overtime_rate_per_hour_amount;
	}
	return t;
}

// ---- Audit ----

type SampleChange = Change & { is_money?: boolean };

/** Field uang → `old`/`new` dihilangkan dan `is_redacted=true` tanpa `finance.view` (kontrak §5.6). */
export function sampleAuditAll(permissions: readonly string[]): AuditLog[] {
	const money = can(permissions, 'finance.view');
	return (clone(audit) as unknown as (Omit<AuditLog, 'changes'> & { changes: SampleChange[] })[]).map((a) => {
		const changes = a.changes.map((c) => {
			const { is_money, ...rest } = c;
			if (is_money && !money) return { field: rest.field, label: rest.label, is_redacted: true };
			return rest;
		});
		const { changes: _full, ...head } = a;
		return { ...head, changes, changes_preview: changes.slice(0, 4) };
	});
}

// ---- Hak Akses ----

const PERM_SPEC: [string, string, [string, string][]][] = [
	['dashboard', 'Dashboard', [['view', 'Lihat']]],
	['livestock', 'Ternak', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['weighing', 'Penimbangan', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['health', 'Kesehatan', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['transfer', 'Mutasi', [['view', 'Lihat'], ['manage', 'Kelola'], ['receive', 'Terima']]],
	['feed', 'Pakan & Stok', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['scan', 'Scan & Trace', [['use', 'Pakai']]],
	['customer', 'Customer', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['sales', 'Penjualan', [['view', 'Lihat'], ['manage', 'Kelola'], ['void', 'Batalkan']]],
	['invoice', 'Invoice', [['view', 'Lihat'], ['manage', 'Kelola'], ['void', 'Batalkan']]],
	['payment', 'Pembayaran', [['view', 'Lihat'], ['manage', 'Kelola'], ['void', 'Batalkan']]],
	['finance', 'Keuangan', [['view', 'Lihat'], ['manage', 'Kelola'], ['void', 'Batalkan']]],
	['period', 'Periode', [['view', 'Lihat'], ['manage', 'Kelola'], ['adjust', 'Koreksi'], ['approve', 'Setujui']]],
	['report', 'Laporan', [['view', 'Lihat']]],
	['master', 'Master Data', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['audit', 'Audit Trail', [['view', 'Lihat']]],
	['settings', 'Pengaturan', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['system', 'Sistem', [['view', 'Lihat']]],
	['user', 'User', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['role', 'Role', [['view', 'Lihat'], ['manage', 'Kelola']]],
	['api_token', 'Token API', [['manage', 'Kelola']]],
	['export', 'Ekspor', [['run', 'Jalankan']]],
	['trace', 'Trace', [['view', 'Lihat']]]
];

/** Katalog izin contoh; `grantable=false` bila pemanggil sendiri tak memegang izin itu (kontrak §6.4). */
export function samplePermissions(permissions: readonly string[]): PermissionModule[] {
	return PERM_SPEC.map(([module, label, actions]) => ({
		module,
		label,
		wildcard: `${module}.*`,
		actions: actions.map(([key, l]) => ({ key, permission: `${module}.${key}`, label: l, grantable: can(permissions, `${module}.${key}`) }))
	}));
}

// ---- Master Data ----

const fld = (key: string, label: string, type: FieldType, o: Partial<DatasetField> = {}): DatasetField => ({
	key,
	label,
	type,
	required: false,
	read_only: false,
	max_length: null,
	min: null,
	max: null,
	enum: null,
	ref: null,
	is_money: type === 'money',
	...o
});

type DsSpec = [key: string, group: string, label: string, fields: DatasetField[], extra?: Partial<Dataset>];
const NOTES = fld('notes', 'Catatan', 'text', { max_length: 500 });
const DATASET_SPEC: DsSpec[] = [
	['farms', 'location', 'Farm', [fld('short_name', 'Nama Singkat', 'string', { required: true, max_length: 20 }), fld('location', 'Lokasi', 'string', { max_length: 120 }), fld('address', 'Alamat', 'text', { max_length: 300 }), fld('phone', 'Telepon', 'string', { max_length: 30 })], { scope: 'organization', write_permission: 'farm.admin' }],
	['pens', 'location', 'Kandang', [fld('type_label', 'Jenis Kandang', 'string', { max_length: 30 }), fld('capacity', 'Kapasitas', 'integer', { read_only: true }), fld('block_count', 'Jumlah Blok', 'integer', { read_only: true })]],
	['blocks', 'location', 'Blok Kandang', [fld('pen_id', 'Kandang', 'ref', { required: true, ref: 'pens' }), fld('capacity', 'Kapasitas', 'integer', { required: true, min: 1, max: 1000 }), fld('is_quarantine', 'Blok Karantina', 'boolean'), fld('line_no', 'Baris', 'integer', { required: true, min: 1 }), fld('row_no', 'Deret', 'integer', { required: true, min: 1 }), fld('side', 'Sisi', 'enum', { required: true, enum: ['left', 'right'] })], { filters: ['pen_id'] }],
	['shifts', 'operations', 'Shift Kerja', [fld('shift_key', 'Kunci Shift', 'enum', { read_only: true, enum: ['morning', 'afternoon', 'night'] }), fld('start_time', 'Jam Mulai', 'time', { required: true }), fld('end_time', 'Jam Selesai', 'time', { required: true })], { can_create: false, can_delete: false }],
	['task-categories', 'operations', 'Kategori Tugas', []],
	['task-templates', 'operations', 'Master Tugas', [fld('category_id', 'Kategori', 'ref', { required: true, ref: 'task-categories' }), fld('description', 'Deskripsi', 'text', { max_length: 500 })], { filters: ['category_id'] }],
	['stock-categories', 'operations', 'Kategori Persediaan', [fld('kind', 'Jenis', 'enum', { required: true, enum: ['feed', 'medicine', 'vitamin', 'supplement', 'other'] })], { filters: ['kind'] }],
	['kpi-definitions', 'operations', 'KPI ABK', [fld('kpi_key', 'Kunci KPI', 'enum', { read_only: true, enum: ['task_completion', 'punctuality', 'shift_attendance'] }), fld('weight', 'Bobot', 'integer', { required: true, min: 0, max: 100 })], { can_create: false, can_delete: false }],
	['positions', 'operations', 'Jabatan ABK', []],
	['diseases', 'health', 'Master Penyakit', [NOTES]],
	['treatment-types', 'health', 'Jenis Kegiatan Kesehatan', [fld('sort_order', 'Urutan', 'integer'), NOTES]],
	['mortality-causes', 'health', 'Penyebab Kematian', [NOTES]],
	['medicines', 'health', 'Master Obat', [fld('unit', 'Satuan', 'string', { max_length: 20 }), fld('stock_item_id', 'Item Stok', 'ref', { ref: 'stock-items' }), NOTES]],
	['vaccines', 'health', 'Master Vaksin', [fld('stock_item_id', 'Item Stok', 'ref', { ref: 'stock-items' }), NOTES]],
	['breeds', 'livestock', 'Ras Ternak', [NOTES]],
	['weight-grades', 'livestock', 'Grade Bobot', [fld('min_weight_g', 'Bobot Minimum', 'gram', { required: true, min: 0 }), fld('max_weight_g', 'Bobot Maksimum', 'gram'), fld('sort_order', 'Urutan', 'integer')]],
	['animal-types', 'livestock', 'Jenis Hewan & Harga', [fld('default_price_basis', 'Dasar Harga', 'enum', { required: true, enum: ['per_kg', 'per_head'] }), fld('default_price_amount', 'Harga Bawaan', 'money', { required: true, min: 0 })]],
	['suppliers', 'relations', 'Supplier', [fld('contact_name', 'Nama Kontak', 'string', { max_length: 100 }), fld('phone', 'Telepon', 'string', { max_length: 30 }), fld('address', 'Alamat', 'text', { max_length: 300 }), NOTES]],
	['products', 'product_warehouse', 'Produk', [fld('unit', 'Satuan', 'enum', { required: true, enum: ['kg', 'pcs'] }), fld('shelf_life_days', 'Masa Simpan (hari)', 'integer', { min: 0, max: 3650 }), fld('default_price_amount', 'Harga Bawaan', 'money', { min: 0 })]],
	['sales-services', 'product_warehouse', 'Jasa Aqiqah & Pupuk', [fld('kind', 'Jenis', 'enum', { required: true, enum: ['aqiqah', 'fertilizer'] }), fld('unit', 'Satuan', 'string', { required: true, max_length: 20 }), fld('default_price_amount', 'Harga Bawaan', 'money', { required: true, min: 1 })], { filters: ['kind'] }],
	['warehouses', 'product_warehouse', 'Storage/Gudang', [fld('type', 'Jenis', 'enum', { required: true, enum: ['cold_storage', 'chiller', 'freezer'] }), fld('capacity_weight_g', 'Kapasitas', 'gram', { required: true, min: 1 }), fld('location_note', 'Catatan Lokasi', 'string', { max_length: 200 })], { filters: ['type'] }],
	['storage-locations', 'product_warehouse', 'Lokasi Simpan (Rak/Bin)', [fld('warehouse_id', 'Gudang', 'ref', { required: true, ref: 'warehouses' }), fld('zone', 'Zona', 'string', { required: true, max_length: 20 }), fld('rack', 'Rak', 'string', { required: true, max_length: 20 }), fld('bin', 'Bin', 'string', { max_length: 20 }), fld('capacity_weight_g', 'Kapasitas', 'gram'), fld('code', 'Kode Lokasi', 'string', { read_only: true })], { filters: ['warehouse_id'] }],
	['expense-categories', 'finance', 'Kategori Biaya', [fld('group', 'Kelompok', 'enum', { required: true, enum: ['purchase', 'feed', 'medical', 'slaughter', 'transport', 'labor', 'operational', 'other'] }), fld('is_system', 'Bawaan Sistem', 'boolean', { read_only: true })], { filters: ['group'] }],
	['revenue-categories', 'finance', 'Kategori Pendapatan', [fld('is_system', 'Bawaan Sistem', 'boolean', { read_only: true })]]
];

// TODO(design): kontrak menyebut `farms` tidak dapat dihapus & `pens`/`blocks` dihapus bila tak dipakai; contoh hanya mewakili bentuk.
const rec = (id: string, name: string, extra: Record<string, unknown> = {}, o: Partial<DatasetRecord> = {}): DatasetRecord => ({
	id,
	code: null,
	name,
	is_active: true,
	usage_count: 0,
	allowed_actions: ['edit', 'delete'],
	version: 1,
	created_at: '2026-10-01T08:00:00+07:00',
	updated_at: '2026-11-01T08:00:00+07:00',
	...extra,
	...o
});

const RECORDS: Record<string, DatasetRecord[]> = {
	pens: [
		rec('sample-pen-1', 'Kandang 1', { type_label: 'Penggemukan', capacity: 60, block_count: 2 }, { code: 'K1', usage_count: 48, allowed_actions: ['edit'] }),
		rec('sample-pen-2', 'Kandang 2', { type_label: 'Penggemukan', capacity: 90, block_count: 3 }, { code: 'K2', usage_count: 70, allowed_actions: ['edit'] }),
		rec('sample-pen-3', 'Kandang 3', { type_label: 'Karantina', capacity: 20, block_count: 1 }, { code: 'K3', usage_count: 0 })
	],
	blocks: [
		rec('sample-blk-1', 'A1', { pen_id: 'sample-pen-2', pen: { id: 'sample-pen-2', name: 'Kandang 2' }, capacity: 30, is_quarantine: false, line_no: 1, row_no: 1, side: 'left' }, { code: 'K2-A1', usage_count: 24, allowed_actions: ['edit'] }),
		rec('sample-blk-2', 'A2', { pen_id: 'sample-pen-2', pen: { id: 'sample-pen-2', name: 'Kandang 2' }, capacity: 30, is_quarantine: false, line_no: 1, row_no: 2, side: 'right' }, { code: 'K2-A2', usage_count: 20, allowed_actions: ['edit'] }),
		rec('sample-blk-3', 'Q1', { pen_id: 'sample-pen-3', pen: { id: 'sample-pen-3', name: 'Kandang 3' }, capacity: 20, is_quarantine: true, line_no: 1, row_no: 1, side: 'left' }, { code: 'K3-Q1' })
	],
	shifts: [
		rec('sample-shift-1', 'Pagi', { shift_key: 'morning', start_time: '06:00', end_time: '14:00' }, { code: 'SHF-001', usage_count: 9, allowed_actions: ['edit'] }),
		rec('sample-shift-2', 'Sore', { shift_key: 'afternoon', start_time: '14:00', end_time: '22:00' }, { code: 'SHF-002', usage_count: 6, allowed_actions: ['edit'] })
	],
	breeds: [
		rec('sample-breed-1', 'Dombos', { notes: null }, { code: 'RAS-001', usage_count: 210 }),
		rec('sample-breed-2', 'Garut', { notes: 'Contoh catatan.' }, { code: 'RAS-002', usage_count: 0 }),
		rec('sample-breed-3', 'Texel', { notes: null }, { code: 'RAS-003', usage_count: 0, is_active: false })
	],
	'weight-grades': [
		rec('sample-grade-1', 'Grade C', { min_weight_g: 0, max_weight_g: 25_000, sort_order: 1 }),
		rec('sample-grade-2', 'Grade B', { min_weight_g: 25_000, max_weight_g: 35_000, sort_order: 2 }),
		rec('sample-grade-3', 'Grade A', { min_weight_g: 35_000, max_weight_g: null, sort_order: 3 })
	],
	'animal-types': [
		rec('sample-type-1', 'Domba Jantan', { default_price_basis: 'per_kg', default_price_amount: 62_000 }, { code: 'JNS-001', usage_count: 12 }),
		rec('sample-type-2', 'Domba Betina', { default_price_basis: 'per_head', default_price_amount: 2_500_000 }, { code: 'JNS-002' })
	],
	'expense-categories': [
		rec('sample-exp-1', 'Pakan', { group: 'feed', is_system: false }, { code: 'BYA-001', usage_count: 40 }),
		rec('sample-exp-2', 'Gaji ABK / Karyawan', { group: 'labor', is_system: true }, { code: 'BYA-002', usage_count: 12, allowed_actions: ['edit'] }),
		rec('sample-exp-3', 'Transport', { group: 'transport', is_system: false }, { code: 'BYA-003' })
	]
};

/** Katalog (`GET /v1/master-data`) dengan `count` = jumlah baris contoh; field uang dihilangkan tanpa izin. */
export function sampleDatasets(permissions: readonly string[]): Dataset[] {
	const money = canSeeMasterMoney(permissions);
	return DATASET_SPEC.map(([key, group, label, fields, extra]) => ({
		key,
		group,
		label,
		count: (RECORDS[key] ?? []).length,
		scope: 'farm' as const,
		can_create: true,
		can_delete: true,
		write_permission: 'master.manage',
		filters: [],
		...extra,
		fields: clone(fields).filter((f) => money || !f.is_money)
	}));
}

/** Baris contoh satu dataset (tanpa field uang bila tak diizinkan). */
export function sampleRecords(dataset: string, permissions: readonly string[]): DatasetRecord[] {
	const spec = DATASET_SPEC.find((d) => d[0] === dataset);
	const moneyKeys = (spec?.[3] ?? []).filter((f) => f.is_money).map((f) => f.key);
	const money = canSeeMasterMoney(permissions);
	return clone(RECORDS[dataset] ?? []).map((r) => {
		if (!money) for (const k of moneyKeys) delete r[k];
		return r;
	});
}
