// Label Indonesia untuk enum (API tidak mengirim label) — 05-penjualan.md §3. Enum tak dikenal ditampilkan apa adanya.

export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';

export const INVOICE_STATUS_LABEL: Record<string, string> = {
	unpaid: 'Belum Lunas',
	partially_paid: 'Dibayar Sebagian',
	overdue: 'Jatuh Tempo',
	paid: 'Lunas',
	cancelled: 'Dibatalkan'
};

export const RECEIPT_STATUS_LABEL: Record<string, string> = {
	unpaid: 'Belum Lunas',
	down_payment: 'DP',
	paid: 'Lunas',
	cancelled: 'Dibatalkan'
};

export const PAYMENT_STATUS_LABEL: Record<string, string> = {
	posted: 'Tercatat',
	void: 'Dibatalkan'
};

export const PAYMENT_METHOD_LABEL: Record<string, string> = {
	cash: 'Tunai',
	transfer: 'Transfer Bank',
	qris: 'QRIS',
	giro: 'Giro/Cek',
	other: 'Lainnya'
};

export const PAYMENT_OUTCOME_LABEL: Record<string, string> = {
	full: 'Pelunasan',
	partial: 'Pembayaran sebagian',
	overpaid: 'Kelebihan bayar'
};

export const SALE_TYPE_LABEL: Record<string, string> = {
	live_animal: 'Hewan Hidup',
	meat_cut: 'Daging Potong',
	carcass: 'Karkas',
	aqiqah_service: 'Jasa Potong Aqiqah',
	fertilizer: 'Pupuk Kandang (Kohe)',
	mixed: 'Campuran'
};

export const EXTRA_COST_LABEL: Record<string, string> = {
	shipping: 'Ongkir',
	chiller: 'Biaya chiller',
	driver: 'Biaya driver',
	driver_overtime: 'Biaya driver di luar jam kerja',
	other: 'Biaya lainnya'
};

export const RECEIPT_KIND_LABEL: Record<string, string> = {
	payment: 'Dari pembayaran',
	auto_from_sales_order: 'Otomatis dari sales order (lama)'
};

/** Pilihan saringan status (urutan = siklus hidup). */
export const INVOICE_STATUS_OPTIONS = ['unpaid', 'partially_paid', 'overdue', 'paid', 'cancelled'] as const;
export const RECEIPT_STATUS_OPTIONS = ['unpaid', 'down_payment', 'paid', 'cancelled'] as const;
export const PAYMENT_STATUS_OPTIONS = ['posted', 'void'] as const;
export const PAYMENT_METHOD_OPTIONS = ['cash', 'transfer', 'qris', 'giro', 'other'] as const;

export function label(map: Record<string, string>, key: string | null | undefined): string {
	if (key === null || key === undefined) return '—';
	return map[key] ?? key;
}

/** Warna lencana status invoice/kwitansi (mengikuti makna: lunas hijau, tempo merah, sebagian kuning). */
export function docStatusTone(status: string): Tone {
	switch (status) {
		case 'paid':
			return 'success';
		case 'overdue':
			return 'danger';
		case 'partially_paid':
		case 'down_payment':
			return 'warning';
		case 'cancelled':
		case 'void':
			return 'neutral';
		default:
			return 'info';
	}
}

/** Teks Tujuan tautan DocRef; `null` = tampil sebagai teks biasa tanpa tautan (can_open=false). */
export function docHref(kind: 'invoice' | 'receipt' | 'payment' | 'customer' | 'sales-order' | 'weigh-note' | 'delivery-note' | 'shipment', id: string | undefined): string | null {
	if (!id) return null;
	const base = {
		invoice: '/invoices',
		receipt: '/receipts',
		payment: '/payments',
		customer: '/customers',
		'sales-order': '/sales-orders',
		'weigh-note': '/weighing-notes',
		'delivery-note': '/delivery-notes',
		shipment: '/shipments'
	}[kind];
	return `${base}/${id}`;
}
