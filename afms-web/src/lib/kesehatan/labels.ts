// Label Indonesia untuk enum API (API tidak mengirim label). Sumber: afms-api/docs/endpoints/02-ternak.md §3.
// Enum tak dikenal ditampilkan apa adanya.
import { weight } from '#lib/format/index';
import type { Location } from './types';

export const SEX_LABEL: Record<string, string> = { male: 'Jantan', female: 'Betina' };

export const HEALTH_STATUS_AFTER_LABEL: Record<string, string> = { active: 'Aktif', quarantine: 'Karantina' };

export const QUARANTINE_STATUS_LABEL: Record<string, string> = { active: 'Karantina', cleared: 'Clearance', dead: 'Mati' };

export const LIVESTOCK_STATUS_LABEL: Record<string, string> = {
	active: 'Aktif',
	dead: 'Mati',
	sold_alive: 'Terjual Hidup',
	slaughtered: 'Dipotong',
	exited: 'Keluar'
};

export const DESTINATION_LABEL: Record<string, string> = {
	origin_block: 'Kembali ke blok asal',
	other_pen: 'Pindah ke kandang lain',
	stay: 'Tetap di blok ini'
};

export const WEIGHING_TYPE_LABEL: Record<string, string> = { initial: 'Bobot awal', routine: 'Rutin' };

export function label(map: Record<string, string>, key: string | null | undefined): string {
	if (key === null || key === undefined || key === '') return '—';
	return map[key] ?? key;
}

/** Kartu "Jantan · Dorper". */
export function sexBreed(sex: string, breed: string | null): string {
	return [label(SEX_LABEL, sex), breed].filter(Boolean).join(' · ');
}

/** "Kandang 2 · A1" atau "Kandang 2" bila tanpa blok. */
export function locationText(loc: Location | null | undefined): string {
	if (!loc) return '—';
	return loc.block_code ? `${loc.pen_name} · ${loc.block_code}` : loc.pen_name;
}

/** Selisih bertanda: 900 → "+0,9 kg"; -1500 → "-1,5 kg"; 0 → "0 kg". */
export function signedWeight(grams: number | null | undefined): string {
	if (grams === null || grams === undefined) return '—';
	if (grams > 0) return `+${weight(grams)}`;
	return weight(grams);
}

/** Persen bertanda satu desimal: 2.3 → "+2,3%". */
export function signedPercent(value: number | null | undefined): string {
	if (value === null || value === undefined) return '';
	const v = Math.round(value * 10) / 10;
	return `${v > 0 ? '+' : ''}${String(v).replace('.', ',')}%`;
}

/** "38,5" / "38.5" / "38" (kg) → gram bulat; kosong/tidak valid → null. */
export function kgToGrams(input: string): number | null {
	const s = input.trim().replace(/\s/g, '');
	if (!/^\d+([.,]\d{1,3})?$/.test(s)) return null;
	const n = Number(s.replace(',', '.'));
	if (!Number.isFinite(n)) return null;
	return Math.round(n * 1000);
}

/** Obat + dosis: "B-Kompleks (2 ml)". */
export function medicineText(medicine: { name: string } | null | undefined, dose: string | null | undefined): string {
	if (!medicine) return dose ?? '—';
	return dose ? `${medicine.name} (${dose})` : medicine.name;
}
