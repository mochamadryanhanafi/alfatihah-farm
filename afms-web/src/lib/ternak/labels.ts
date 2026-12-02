// Label Indonesia untuk enum modul Ternak (API tidak mengirim label).
// Sumber: afms-api/docs/endpoints/02-ternak.md §3. Enum tak dikenal ditampilkan apa adanya.

export type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';

export const STATUS_LABEL: Record<string, string> = {
	active: 'Aktif',
	dead: 'Mati',
	sold_alive: 'Terjual Hidup',
	slaughtered: 'Dipotong',
	exited: 'Keluar'
};

export const CONDITION_LABEL: Record<string, string> = {
	healthy: 'Sehat',
	sick: 'Sakit',
	weak: 'Lemah',
	nursing: 'Menyusui',
	weaned: 'Sapih',
	adapting: 'Adaptasi Ternak Baru'
};

export const SEX_LABEL: Record<string, string> = { male: 'Jantan', female: 'Betina' };

export const ORIGIN_LABEL: Record<string, string> = {
	purchase: 'Pembelian',
	born_on_farm: 'Lahir di Farm',
	partner_consignment: 'Titipan Mitra'
};

export const WEIGHING_TYPE_LABEL: Record<string, string> = { initial: 'Bobot awal', routine: 'Rutin' };

export const MOVEMENT_TYPE_LABEL: Record<string, string> = {
	intake: 'Masuk',
	transfer_in: 'Mutasi Masuk',
	transfer_out: 'Mutasi Keluar'
};

export const HEALTH_STATUS_AFTER_LABEL: Record<string, string> = { active: 'Aktif', quarantine: 'Karantina' };

export const EXIT_CATEGORY_LABEL: Record<string, string> = {
	sold: 'Terjual',
	slaughtered: 'Dipotong',
	dead: 'Mati',
	grant: 'Hibah',
	farm_transfer: 'Pindah Farm',
	other: 'Lainnya'
};

export const EXIT_SOURCE_LABEL: Record<string, string> = {
	invoice: 'Invoice',
	slaughter: 'Pemotongan',
	mortality: 'Kematian',
	manual: 'Manual'
};

export const MORTALITY_STATUS_LABEL: Record<string, string> = { reported: 'Dilaporkan', approved: 'Disetujui' };

/** Enum tak dikenal ditampilkan apa adanya (jangan menyembunyikan nilai baru dari server). */
export const label = (map: Record<string, string>, key: string): string => map[key] ?? key;

export function statusTone(status: string): Tone {
	switch (status) {
		case 'active':
			return 'success';
		case 'dead':
			return 'danger';
		case 'sold_alive':
		case 'slaughtered':
		case 'exited':
			return 'neutral';
		default:
			return 'neutral';
	}
}

export function conditionTone(condition: string): Tone {
	switch (condition) {
		case 'healthy':
			return 'success';
		case 'sick':
			return 'danger';
		case 'weak':
			return 'warning';
		default:
			return 'info';
	}
}

export function exitCategoryTone(category: string): Tone {
	switch (category) {
		case 'sold':
			return 'success';
		case 'dead':
			return 'danger';
		case 'slaughtered':
			return 'warning';
		default:
			return 'neutral';
	}
}

export function mortalityStatusTone(status: string): Tone {
	return status === 'approved' ? 'success' : status === 'reported' ? 'warning' : 'neutral';
}

/** "Kandang 2 · A1"; blok kosong → hanya kandang; lokasi kosong → "—". */
export function locationText(loc: { pen_name: string; block_code: string | null } | null | undefined): string {
	if (!loc) return '—';
	return loc.block_code ? `${loc.pen_name} · ${loc.block_code}` : loc.pen_name;
}

/** Ukuran berkas byte → "1,2 MB" (satu desimal paling banyak). */
export function fileSize(bytes: number): string {
	const fmt = (v: number) => (Number.isInteger(Math.round(v * 10) / 10) ? String(Math.round(v * 10) / 10) : (Math.round(v * 10) / 10).toFixed(1).replace('.', ','));
	if (bytes < 1024) return `${bytes} B`;
	if (bytes < 1024 * 1024) return `${fmt(bytes / 1024)} KB`;
	return `${fmt(bytes / (1024 * 1024))} MB`;
}

/** Selisih bobot bertanda: +1,7 kg / -0,5 kg. */
export function signedKg(grams: number): string {
	const kg = Math.round(Math.abs(grams) / 100) / 10;
	const t = Number.isInteger(kg) ? String(kg) : kg.toFixed(1).replace('.', ',');
	return `${grams > 0 ? '+' : grams < 0 ? '-' : ''}${t} kg`;
}
