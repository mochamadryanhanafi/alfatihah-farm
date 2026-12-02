// Label Indonesia untuk enum API (API tidak mengirim label). Sumber: afms-api/docs/endpoints/03-kandang-stok.md §3.
// Enum tak dikenal ditampilkan apa adanya (`label()`).

export const label = (map: Record<string, string>, key: string | null | undefined): string => (key ? (map[key] ?? key) : '—');

export const FILL_STATE_LABEL: Record<string, string> = {
	empty: 'Kosong',
	filled: 'Terisi',
	almost_full: 'Hampir penuh',
	full: 'Penuh'
};

export const TRANSFER_TYPE_LABEL: Record<string, string> = {
	pen: 'Mutasi Kandang',
	block: 'Mutasi Blok',
	animal: 'Mutasi Hewan'
};

export const TRANSFER_STATUS_LABEL: Record<string, string> = {
	recorded: 'Tercatat',
	sent: 'Dikirim',
	received: 'Diterima',
	completed: 'Selesai'
};

export const TRANSFER_REASON_LABEL: Record<string, string> = {
	separation: 'Pemisahan',
	capacity: 'Kapasitas',
	quarantine: 'Karantina',
	other: 'Lainnya'
};

export const QUARANTINE_REASON_LABEL: Record<string, string> = {
	sick: 'Sakit',
	birth: 'Melahirkan'
};

export const RESULT_LABEL: Record<string, string> = {
	moved: 'Dipindahkan',
	in_transit: 'Dalam perjalanan',
	received: 'Diterima'
};

export const SUPPLY_STATUS_LABEL: Record<string, string> = {
	sufficient: 'Cukup',
	low: 'Kurang',
	empty: 'Habis'
};

export const STOCK_STATUS_LABEL: Record<string, string> = {
	safe: 'Aman',
	low: 'Menipis',
	out: 'Habis'
};

export const ITEM_STATUS_LABEL: Record<string, string> = {
	active: 'Aktif',
	inactive: 'Nonaktif'
};

export const MOVEMENT_TYPE_LABEL: Record<string, string> = {
	purchase: 'Pembelian',
	usage: 'Pemakaian',
	adjustment: 'Penyesuaian'
};

export const TIME_SLOT_LABEL: Record<string, string> = {
	morning: 'Pagi',
	midday: 'Siang',
	evening: 'Sore',
	night: 'Malam'
};

export const HEALTH_LABEL: Record<string, string> = {
	healthy: 'Sehat',
	sick: 'Sakit'
};

export const SEX_LABEL: Record<string, string> = {
	male: 'Jantan',
	female: 'Betina'
};

/** Nada Badge menurut status. */
export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';

export const stockTone = (s: string): Tone => (s === 'safe' ? 'success' : s === 'low' ? 'warning' : s === 'out' ? 'danger' : 'neutral');
export const supplyTone = (s: string): Tone => (s === 'sufficient' ? 'success' : s === 'low' ? 'warning' : s === 'empty' ? 'danger' : 'neutral');
export const fillTone = (s: string): Tone => (s === 'full' ? 'danger' : s === 'almost_full' ? 'warning' : s === 'filled' ? 'success' : 'neutral');

/** `quarantine_effect` → teks (contract §3). */
export function quarantineEffectText(effect: string, n: number): string {
	if (effect === 'started') return `${n} ekor mulai dikarantina`;
	if (effect === 'ended') return `${n} ekor selesai karantina`;
	return 'Mutasi ini tidak mengubah status karantina.';
}

export const PAYMENT_STATUS_LABEL: Record<string, string> = {
	unpaid: 'Belum Dibayar',
	paid: 'Sudah Dibayar'
};
