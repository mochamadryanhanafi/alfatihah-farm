// Label Indonesia untuk enum API (API tidak mengirim label) + helper tampilan murni.
// Sumber: afms-api/docs/endpoints/04-pemotongan-gudang.md §3. Label bertanda ⚠ di sana = keputusan dokumen kontrak.
import type { Carcass, ProductStock, StorageLocationRef } from './types';

export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';

/** Enum tak dikenal ditampilkan apa adanya (jangan menyembunyikan data baru dari server). */
export const lbl = (map: Record<string, string>, key: string): string => map[key] ?? key;

export const BATCH_STATUS_LABEL: Record<string, string> = {
	scheduled: 'Terjadwal',
	slaughtering: 'Dipotong',
	carcass_recorded: 'Karkas Tercatat',
	completed: 'Selesai',
	cancelled: 'Dibatalkan'
};

/** Saringan status daftar batch (nilai boleh koma). `active` = batch aktif (belum selesai). */
export const BATCH_FILTER_OPTIONS: { value: string; label: string }[] = [
	{ value: '', label: 'Semua' },
	{ value: 'scheduled,slaughtering,carcass_recorded', label: 'Aktif (belum selesai)' },
	{ value: 'scheduled', label: 'Terjadwal' },
	{ value: 'slaughtering', label: 'Dipotong' },
	{ value: 'carcass_recorded', label: 'Karkas Tercatat' },
	{ value: 'completed', label: 'Selesai' },
	{ value: 'cancelled', label: 'Dibatalkan' }
];

export const ACTIVE_BATCH_STATUSES = 'scheduled,slaughtering,carcass_recorded';

export const REASON_LABEL: Record<string, string> = { sale: 'Dijual', sick: 'Sakit' };

export const ITEM_STATUS_LABEL: Record<string, string> = { scheduled: 'Terjadwal', slaughtered: 'Dipotong' };

export const CARCASS_STATUS_LABEL: Record<string, string> = {
	fresh: 'Fresh',
	stored: 'Tersimpan',
	processed: 'Diproses',
	shipped: 'Terkirim',
	rejected: 'Reject'
};

export const WAREHOUSE_TYPE_LABEL: Record<string, string> = {
	cold_storage: 'Cold Storage',
	chiller: 'Chiller',
	freezer: 'Freezer'
};

export const STOCK_STATUS_LABEL: Record<string, string> = {
	out_of_stock: 'Habis',
	expired: 'Kedaluwarsa',
	reserved: 'Dipesan',
	near_expiry: 'Hampir Kedaluwarsa',
	available: 'Tersedia'
};

export const STOCK_CONDITION_LABEL: Record<string, string> = {
	in_stock: 'Ada stok',
	near_expiry: 'Hampir kedaluwarsa',
	expired: 'Kedaluwarsa',
	out_of_stock: 'Habis',
	all: 'Semua'
};

export const STOCK_SORT_LABEL: Record<string, string> = { fefo: 'FEFO', fifo: 'FIFO', newest: 'Terbaru' };

export const OCCUPANCY_LABEL: Record<string, string> = {
	all: 'Semua lokasi',
	occupied: 'Lokasi terisi',
	empty: 'Lokasi kosong'
};

export const MOVEMENT_LABEL: Record<string, string> = {
	receipt: 'Penerimaan',
	transfer: 'Pindah Lokasi',
	adjustment: 'Penyesuaian Stok',
	process_out: 'Proses (bahan)',
	process_in: 'Hasil Proses',
	shipment: 'Pengiriman'
};

export const SEX_LABEL: Record<string, string> = { male: 'Jantan', female: 'Betina' };

export const AGING_LABEL: Record<string, string> = {
	d0_7: '0–7 hari',
	d8_30: '8–30 hari',
	d31_90: '31–90 hari',
	d90_plus: '> 90 hari'
};

export const BATCH_STAGES = ['Dijadwalkan', 'Dipotong', 'Karkas Tercatat', 'Selesai'] as const;

/** Tahap stepper dari status batch (diturunkan aplikasi, kontrak §3). -1 = dibatalkan (tak ada tahap aktif). */
export function batchStage(status: string): number {
	switch (status) {
		case 'scheduled':
			return 0;
		case 'slaughtering':
			return 1;
		case 'carcass_recorded':
			return 2;
		case 'completed':
			return 3;
		default:
			return -1;
	}
}

export function batchStatusTone(status: string): Tone {
	return status === 'completed' ? 'success' : status === 'cancelled' ? 'danger' : status === 'scheduled' ? 'info' : 'warning';
}

export function carcassStatusTone(status: string): Tone {
	switch (status) {
		case 'fresh':
			return 'info';
		case 'stored':
			return 'success';
		case 'rejected':
			return 'danger';
		default:
			return 'neutral';
	}
}

export function stockStatusTone(status: string): Tone {
	switch (status) {
		case 'expired':
			return 'danger';
		case 'near_expiry':
			return 'warning';
		case 'available':
			return 'success';
		case 'reserved':
			return 'info';
		default:
			return 'neutral';
	}
}

/** Bar kapasitas: hijau; amber ≥ 75%; merah ≥ 90% (DESIGN.md §8.3). */
export function capacityTone(percent: number): 'success' | 'warning' | 'danger' {
	return percent >= 90 ? 'danger' : percent >= 75 ? 'warning' : 'success';
}

/** Lebar bar 0–100 (isi lokasi dapat melebihi kapasitas; kontrak §5.12 butir 6). */
export function clampPercent(value: number): number {
	if (!Number.isFinite(value)) return 0;
	return Math.min(100, Math.max(0, value));
}

/** Rasio isi/kapasitas (%) hanya untuk panjang bar; 0 bila kapasitas tak positif. */
export function fillPercent(stockG: number, capacityG: number): number {
	return capacityG > 0 ? (stockG / capacityG) * 100 : 0;
}

/**
 * Warna baris tabel LOT: kedaluwarsa merah, hampir kedaluwarsa (≤ 7 hari) amber — hanya untuk stok berberat > 0.
 * Memakai `days_to_expiry` agar stok "Dipesan" yang hampir kedaluwarsa tetap tersorot (status memakai prioritas lain).
 */
export function stockRowTone(row: Pick<ProductStock, 'weight_g' | 'days_to_expiry'>): 'danger' | 'warning' | null {
	if (row.weight_g <= 0) return null;
	if (row.days_to_expiry < 0) return 'danger';
	if (row.days_to_expiry <= 7) return 'warning';
	return null;
}

/** Teks status kedaluwarsa (bukan hanya warna): "Lewat 6 hari", "Hari ini", "3 hari". */
export function daysToExpiryText(days: number): string {
	if (days < 0) return `Lewat ${Math.abs(days)} hari`;
	if (days === 0) return 'Hari ini';
	return `${days} hari`;
}

/** `Chiller 1 · R1-A`. */
export function locationText(loc: StorageLocationRef | null | undefined, empty = 'Belum ditempatkan'): string {
	return loc ? `${loc.warehouse_name} · ${loc.code}` : empty;
}

/** Lokasi karkas: fresh + null → belum masuk; status lain + null → tidak di cold storage (kontrak §4.4). */
export function carcassLocationText(c: Pick<Carcass, 'status' | 'location'>): string {
	if (c.location) return locationText(c.location);
	return c.status === 'fresh' ? 'Belum masuk cold storage' : 'Tidak di cold storage';
}

/** Nomor stok 5 digit diberi awalan "No. " (kontrak §4.8). */
export function stockNumber(n: string): string {
	return `No. ${n}`;
}

/** Bilangan bertanda untuk selisih: 6 → "+6", -1 → "-1" (string desimal dari API apa adanya). */
export function signedQty(q: string): string {
	return /^[-+]/.test(q) ? q.replace('.', ',') : `+${q.replace('.', ',')}`;
}

export function signedGrams(g: number, format: (g: number) => string): string {
	return g > 0 ? `+${format(g)}` : format(g);
}

/** Query tanggal: dua-duanya terisi → `period=custom`; sebagian → diabaikan (kontrak konvensi §5: from/to wajib bersama). */
export function dateQuery(from: string | null, to: string | null): Record<string, string> {
	const ok = (s: string | null): s is string => Boolean(s && /^\d{4}-\d{2}-\d{2}$/.test(s));
	if (ok(from) && ok(to) && from <= to) return { period: 'custom', from, to };
	return {};
}
