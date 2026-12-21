// Label Indonesia untuk enum Pengaturan (API mengirim nilai snake_case, bukan label).
// Sumber: afms-api/docs/endpoints/07-web-admin.md §4. Enum tak dikenal ditampilkan apa adanya.

export function label(map: Record<string, string>, value: string | null | undefined): string {
	if (value === null || value === undefined || value === '') return '—';
	return map[value] ?? value;
}

export const DATASET_GROUP_LABEL: Record<string, string> = {
	location: 'Lokasi',
	operations: 'Operasional',
	health: 'Kesehatan',
	livestock: 'Ternak',
	relations: 'Relasi',
	product_warehouse: 'Produk & Gudang',
	finance: 'Keuangan'
};
/** Urutan grup di beranda Master Data (DESIGN.md §12.2). */
export const DATASET_GROUP_ORDER = ['location', 'operations', 'health', 'livestock', 'relations', 'product_warehouse', 'finance'];

export const USER_STATUS_LABEL: Record<string, string> = { active: 'Aktif', invited: 'Diundang', inactive: 'Nonaktif' };
export const USER_STATUS_TONE: Record<string, 'success' | 'info' | 'neutral'> = { active: 'success', invited: 'info', inactive: 'neutral' };

export const NUMBERING_STYLE_LABEL: Record<string, string> = { simple: 'Sederhana', formal: 'Formal' };
export const NUMBERING_STYLE_EXAMPLE: Record<string, string> = { simple: 'INV-2026-10-0001', formal: 'IJ-0022/SI/AFB/X/2026' };
export const NUMBERING_DOC_LABEL: Record<string, string> = {
	invoice: 'Invoice',
	weigh_note: 'Nota Timbang',
	receipt: 'Kwitansi',
	delivery_note: 'Surat Jalan',
	sales_order: 'Sales Order'
};
/** Urutan field Prefix per Dokumen (DESIGN.md §12.7). */
export const NUMBERING_DOC_ORDER = ['invoice', 'weigh_note', 'receipt', 'delivery_note', 'sales_order'] as const;

export const AUDIT_ACTION_LABEL: Record<string, string> = {
	create: 'Buat',
	update: 'Ubah',
	delete: 'Hapus',
	void: 'Batalkan',
	cancel: 'Batal',
	approve: 'Setujui',
	reject: 'Tolak',
	close: 'Tutup',
	reopen: 'Buka Kembali',
	export: 'Ekspor',
	import: 'Impor',
	login: 'Login',
	other: 'Lainnya'
};
export const AUDIT_ACTION_TONE: Record<string, 'success' | 'info' | 'warning' | 'danger' | 'neutral'> = {
	create: 'success',
	update: 'info',
	delete: 'danger',
	void: 'danger',
	cancel: 'danger',
	approve: 'success',
	reject: 'danger',
	close: 'warning',
	reopen: 'warning',
	export: 'neutral',
	import: 'neutral',
	login: 'neutral',
	other: 'neutral'
};

/** Kunci domain untuk saringan Modul audit (kontrak §5.6 menyebut contoh; enum tak dikenal tetap tampil apa adanya). */
export const AUDIT_MODULES = ['sales', 'finance', 'livestock', 'master', 'period', 'settings', 'user', 'role'] as const;

export const LANGUAGE_LABEL: Record<string, string> = { id: 'Indonesia', en: 'English' };

// TODO(design): label home_variant tidak ada di kontrak (hanya nilai enum, 01 §3.2); ini padanan sementara.
export const HOME_VARIANT_LABEL: Record<string, string> = {
	super_admin: 'Super Admin',
	manager: 'Manajer',
	finance: 'Keuangan',
	staff: 'Staf (ABK)',
	cold_storage: 'Cold Storage'
};

export const SIDE_LABEL: Record<string, string> = { left: 'Kiri', right: 'Kanan' };

/** Pesan galat server `409/…` yang dipetakan ke teks (kontrak §4 kode galat baru). Selain itu pakai `error.message` apa adanya. */
export const FALLBACK_NOT_IMPLEMENTED = 'Endpoint belum tersedia di API. Perubahan tidak disimpan.';
