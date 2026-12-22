// Label Indonesia untuk enum modul umum (API tidak mengirim label; kecuali laporan, lihat 06 §5.10).
// Sumber: 06 §3.4, 01 §3.3/§3.9/§3.10, 07 §4 (scan_kind, trace_node_key). Enum tak dikenal ditampilkan apa adanya.
import { STATUS_LABEL } from '#lib/dashboard/labels';
import type { ReportGroup, ReportPeriod } from './types';

export const label = (map: Record<string, string>, key: string): string => map[key] ?? key;

// ---- Laporan ----
export const REPORT_GROUP_ORDER: ReportGroup[] = ['livestock', 'operations', 'slaughter_warehouse', 'sales_finance', 'partner', 'control'];

/**
 * Laporan Utama di atas Pusat Laporan: yang paling sering dipakai, urutan tampil = urutan di sini.
 * Hanya tampil bila ada di katalog server (izin tetap dari server). TODO(design): belum ada di DESIGN.md (usulan pemilik, Des 2026).
 * "Arus Kas" diusulkan juga, tetapi laporannya belum ada — tambahkan id-nya di sini setelah laporan dibuat.
 */
export const MAIN_REPORT_IDS: readonly string[] = ['livestock-population', 'sales', 'receivables-aging', 'profit-loss', 'feed-stock-card'];

export const REPORT_GROUP_LABEL: Record<string, string> = {
	livestock: 'Ternak',
	operations: 'Operasional',
	slaughter_warehouse: 'Pemotongan & Gudang',
	sales_finance: 'Penjualan & Keuangan',
	partner: 'Mitra',
	control: 'Kontrol'
};

/** Ikon yang sudah ada di lib/ui/icons.ts (tidak menambah ikon baru). */
export const REPORT_GROUP_ICON: Record<string, string> = {
	livestock: 'rabbit',
	operations: 'warehouse',
	slaughter_warehouse: 'snowflake',
	sales_finance: 'shopping-cart',
	partner: 'handshake',
	control: 'scale'
};

export const REPORT_PERIOD_LABEL: Record<string, string> = {
	today: 'Hari Ini',
	this_week: 'Minggu Ini',
	this_month: 'Bulan Ini',
	this_year: 'Tahun Ini',
	all: 'Semua',
	custom: 'Pilih Tanggal'
};

/** Tautan cepat Pusat Laporan (DESIGN.md §11.1: tanpa "Semua"). */
export const INDEX_QUICK_PERIODS: ReportPeriod[] = ['today', 'this_week', 'this_month', 'this_year'];
/** Periode cepat halaman laporan (DESIGN.md §11.2: ada "Semua"). */
export const REPORT_QUICK_PERIODS: ReportPeriod[] = ['today', 'this_week', 'this_month', 'this_year', 'all'];

export const EXPORT_LABEL: Record<string, string> = { pdf: 'Download PDF', xlsx: 'Export Excel', csv: 'Export CSV' };

// ---- Notifikasi ----
// TODO(design): label lencana jenis notifikasi belum ada di DESIGN.md; diturunkan dari judul di 01 §3.10.
export const NOTIFICATION_TYPE_LABEL: Record<string, string> = {
	invoice_overdue: 'Invoice jatuh tempo',
	weight_anomaly: 'Bobot tidak wajar',
	livestock_sick: 'Ternak sakit',
	feed_stock_low: 'Stok pakan menipis',
	handover_variance: 'Variance serah terima',
	pen_almost_full: 'Kandang hampir penuh',
	livestock_death: 'Kematian ternak'
};

/** Izin yang menyaring jenis notifikasi (01 §3.10); dipakai hanya oleh data contoh meniru server. */
export const NOTIFICATION_PERMISSION: Record<string, string> = {
	invoice_overdue: 'invoice.view',
	weight_anomaly: 'weighing.view',
	livestock_sick: 'health.view',
	feed_stock_low: 'feed.view',
	handover_variance: 'variance.view',
	pen_almost_full: 'farm.view',
	livestock_death: 'mortality.view'
};

export const SEVERITY_TONE: Record<string, 'danger' | 'warning' | 'info'> = { important: 'danger', warning: 'warning', info: 'info' };
export const SEVERITY_NAME: Record<string, string> = { important: 'Penting', warning: 'Peringatan', info: 'Info' };

/**
 * Tujuan notifikasi (`target.screen` = ID layar Android) → rute web. Kontrak tidak memberi pemetaan web;
 * ini mengikuti href di lib/nav.ts + pola `[id]`.
 * TODO(design): konfirmasi pemetaan layar → rute web dengan pemilik tiap modul.
 */
const TARGET_ROUTE: Record<string, string> = {
	'AFMS-510': '/invoices',
	'AFMS-102': '/animals',
	'AFMS-111': '/health',
	'AFMS-302': '/feed',
	'AFMS-209': '/handovers',
	'AFMS-202': '/barns',
	'AFMS-119': '/mortalities'
};

export function notificationHref(target?: { screen: string; id?: string | null; params?: Record<string, string> } | null): string | null {
	if (!target) return null;
	const base = TARGET_ROUTE[target.screen];
	if (!base) return null;
	const path = target.id ? `${base}/${encodeURIComponent(target.id)}` : base;
	const q = new URLSearchParams(target.params ?? {}).toString();
	return q ? `${path}?${q}` : path;
}

// ---- Pencarian ----
export const SEARCH_GROUP_ORDER = ['livestock', 'customer', 'invoice', 'partner', 'meat_product', 'carcass'] as const;

export const SEARCH_GROUP_LABEL: Record<string, string> = {
	livestock: 'Ternak',
	customer: 'Customer',
	invoice: 'Invoice',
	partner: 'Mitra',
	meat_product: 'Produk Daging Potong',
	carcass: 'Karkas'
};

/** Izin grup pencarian (01 §3.9). */
export const SEARCH_GROUP_PERMISSION: Record<string, string> = {
	livestock: 'livestock.view',
	customer: 'customer.view',
	invoice: 'invoice.view',
	partner: 'partner.view',
	meat_product: 'inventory.view',
	carcass: 'carcass.view'
};

const SEARCH_ROUTE: Record<string, string> = {
	livestock: '/animals',
	customer: '/customers',
	invoice: '/invoices',
	partner: '/partners',
	meat_product: '/lots',
	carcass: '/carcasses'
};

export function searchHref(type: string, id: string): string | null {
	const base = SEARCH_ROUTE[type];
	return base ? `${base}/${encodeURIComponent(id)}` : null;
}

export const SEX_LABEL: Record<string, string> = { male: 'Jantan', female: 'Betina' };
export const CUSTOMER_TYPE_LABEL: Record<string, string> = { corporate: 'Corporate', reseller: 'Reseller', retail: 'Retail' };
export { STATUS_LABEL as LIVESTOCK_STATUS_LABEL };

// ---- Scan & Trace ----
export const SCAN_KIND_LABEL: Record<string, string> = {
	livestock: 'Ternak',
	carcass: 'Karkas',
	product_lot: 'LOT',
	shipment: 'Pengiriman',
	delivery_note: 'Surat Jalan',
	slaughter_batch: 'Batch Potong',
	block: 'Blok'
};

/** `scan_kind` → segmen path `trace_type` (07 §4). Jenis lain tidak punya trace. */
export const TRACE_TYPE: Record<string, string> = {
	livestock: 'livestock',
	carcass: 'carcass',
	product_lot: 'product-lot',
	shipment: 'shipment',
	slaughter_batch: 'slaughter-batch'
};

export const TRACE_NODE_LABEL: Record<string, string> = {
	origin: 'Supplier/Mitra',
	livestock: 'Ternak',
	location: 'Kandang & Blok',
	slaughter: 'Pemotongan',
	carcass: 'Karkas',
	lot: 'LOT',
	shipment: 'Pengiriman',
	customer: 'Customer'
};

/** Rute detail per jenis hasil scan (mengikuti lib/nav.ts). TODO(design): rute detail blok belum ada → daftar kandang. */
const SCAN_ROUTE: Record<string, string> = {
	livestock: '/animals',
	carcass: '/carcasses',
	product_lot: '/lots',
	shipment: '/shipments',
	delivery_note: '/delivery-notes',
	slaughter_batch: '/slaughter'
};

export function scanDetailHref(kind: string, id: string): string | null {
	if (kind === 'block') return '/barns';
	const base = SCAN_ROUTE[kind];
	return base ? `${base}/${encodeURIComponent(id)}` : null;
}
