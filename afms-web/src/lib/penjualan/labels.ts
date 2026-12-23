import type { ServiceStat } from './types';

// Label Indonesia untuk enum modul Penjualan (API tidak mengirim label) — 05-penjualan.md §3.
// Enum yang tidak dikenal ditampilkan apa adanya (`label()`).

export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';
type Entry = { label: string; tone: Tone };
type EntryMap = Record<string, Entry>;

export const CUSTOMER_TYPE: Record<string, string> = {
	retail: 'Retail',
	reseller: 'Reseller',
	institution: 'Instansi',
	partner: 'Partner',
	corporate: 'Corporate',
	other: 'Lainnya'
};

export const SALES_ORDER_STATUS: EntryMap = {
	draft: { label: 'Draft', tone: 'neutral' },
	proposed: { label: 'Diajukan', tone: 'warning' },
	processing: { label: 'Diproses', tone: 'info' },
	shipped: { label: 'Dikirim', tone: 'info' },
	completed: { label: 'Selesai', tone: 'success' },
	cancelled: { label: 'Dibatalkan', tone: 'danger' }
};

export const SALE_TYPE: Record<string, string> = {
	live_animal: 'Hewan Hidup',
	meat_cut: 'Daging Potong',
	carcass: 'Karkas',
	aqiqah_service: 'Jasa Potong Aqiqah',
	fertilizer: 'Pupuk Kandang (Kohe)',
	mixed: 'Campuran'
};

export const PRICE_BASIS: Record<string, string> = { per_kg: 'Per Kg', per_head: 'Per Ekor', package: 'Paket' };

export const ITEM_TYPE: Record<string, string> = {
	livestock: 'Hewan Hidup',
	product_weight: 'Produk Cold Storage',
	product_unit: 'Produk Cold Storage',
	carcass: 'Karkas',
	service: 'Jasa Aqiqah & Pupuk',
	custom: 'Paket / Lainnya'
};

export const SERVICE_KIND: Record<string, string> = { aqiqah: 'Jasa Potong Aqiqah', fertilizer: 'Pupuk Kandang (Kohe)' };

export { EXTRA_COST_KIND } from './fees';

export const WEIGH_NOTE_STATUS: EntryMap = {
	draft: { label: 'Draft', tone: 'neutral' },
	completed: { label: 'Selesai', tone: 'success' },
	cancelled: { label: 'Dibatalkan', tone: 'danger' }
};

export const INVOICE_STATUS: EntryMap = {
	unpaid: { label: 'Belum Lunas', tone: 'warning' },
	partially_paid: { label: 'Dibayar Sebagian', tone: 'info' },
	overdue: { label: 'Jatuh Tempo', tone: 'danger' },
	paid: { label: 'Lunas', tone: 'success' },
	cancelled: { label: 'Dibatalkan', tone: 'danger' }
};

export const RECEIPT_STATUS: EntryMap = {
	unpaid: { label: 'Belum Lunas', tone: 'warning' },
	down_payment: { label: 'DP', tone: 'info' },
	paid: { label: 'Lunas', tone: 'success' },
	cancelled: { label: 'Dibatalkan', tone: 'danger' }
};

export const DELIVERY_NOTE_STATUS: EntryMap = {
	issued: { label: 'Terbit', tone: 'success' },
	void: { label: 'Dibatalkan', tone: 'danger' }
};

export const DELIVERY_NOTE_TYPE: Record<string, string> = { live_animal: 'Hewan Hidup', meat_product: 'Daging / Produk' };

export const SHIPMENT_STATUS: EntryMap = {
	not_departed: { label: 'Belum Berangkat', tone: 'neutral' },
	in_transit: { label: 'Dalam Perjalanan', tone: 'info' },
	received: { label: 'Diterima Customer', tone: 'success' },
	completed: { label: 'Selesai', tone: 'success' },
	cancelled: { label: 'Dibatalkan', tone: 'danger' }
};

export const PAYMENT_METHOD: Record<string, string> = {
	cash: 'Tunai',
	transfer: 'Transfer Bank',
	qris: 'QRIS',
	giro: 'Giro/Cek',
	other: 'Lainnya'
};

/** Tab riwayat customer memakai pil `Ditutup` untuk pengiriman `completed` (kontrak §3, ⚠ A-17). */
export const CUSTOMER_SHIPMENT_STATUS: EntryMap = { ...SHIPMENT_STATUS, completed: { label: 'Ditutup', tone: 'neutral' } };

/** Peta status per jenis dokumen untuk `DocRef.status` di Alur Dokumen & Dokumen Terkait. */
export const DOC_STATUS: Record<string, EntryMap> = {
	sales_order: SALES_ORDER_STATUS,
	weigh_note: WEIGH_NOTE_STATUS,
	invoice: INVOICE_STATUS,
	receipt: RECEIPT_STATUS,
	delivery_note: DELIVERY_NOTE_STATUS,
	shipment: SHIPMENT_STATUS
};

/** Kalimat langkah 6 Alur Dokumen (kontrak §5.2 `completion_state`). */
export const COMPLETION_STATE: Record<string, { text: string; tone: Tone }> = {
	no_invoice: { text: 'Sales order belum memiliki invoice terbit.', tone: 'neutral' },
	invoice_unpaid: { text: 'Masih ada invoice yang belum lunas.', tone: 'warning' },
	// TODO(design): kontrak tidak punya kalimat untuk not_delivered; ini mengikuti pesan galat 409 `complete`.
	not_delivered: { text: 'Barang belum diterima customer.', tone: 'warning' },
	ready: { text: 'Semua invoice lunas dan barang terkirim. Siap diselesaikan.', tone: 'success' },
	// TODO(design): kalimat untuk completed belum ada di spesifikasi.
	completed: { text: 'Sales order selesai.', tone: 'success' },
	cancelled: { text: 'Sales order dibatalkan.', tone: 'danger' }
};

export function label(map: Record<string, string>, key: string | null | undefined): string {
	if (key === null || key === undefined || key === '') return '—';
	return map[key] ?? key;
}

export function entry(map: EntryMap, key: string | null | undefined): Entry {
	if (key === null || key === undefined || key === '') return { label: '—', tone: 'neutral' };
	return map[key] ?? { label: key, tone: 'neutral' };
}

export function docEntry(kind: string, key: string | null | undefined): Entry {
	return entry(DOC_STATUS[kind] ?? {}, key);
}

/** Satuan tampilan untuk total qty: `qty_unit` bila ada, jika tidak hanya angka (kontrak §4.4). */
export function qtyText(qty: string, unit: string | null | undefined): string {
	return unit ? `${qty} ${unit}` : qty;
}

/** Jumlah jasa per satuan: "100 karung · 50 plastik PE" (satuan apa adanya dari server, angka format Indonesia). */
export function serviceQty(s: Pick<ServiceStat, 'qty' | 'unit' | 'quantities'>): string {
	const parts = s.quantities?.length ? s.quantities : [{ qty: s.qty, unit: s.unit }];
	return parts.map((p) => qtyText(Number(p.qty).toLocaleString('id-ID'), p.unit)).join(' · ');
}

/** Selisih bertanda: "-1", "0", "1" → "−1", "0", "+1" (angka dari server, hanya diberi tanda tampil). */
export function signed(v: string | number | null | undefined): string {
	if (v === null || v === undefined) return '—';
	const n = typeof v === 'number' ? v : Number(v);
	if (!Number.isFinite(n)) return String(v);
	return n > 0 ? `+${n}` : String(n);
}
