// Rincian nota timbang draft lama (07 §6.13.2): `PUT /v1/weigh-notes/{id}/lines` mengganti seluruh baris.
// Klien hanya mengubah "38,5" (kg) menjadi gram bulat; batas bobot, eartag kembar, dsb. divalidasi API.

/** "38,5" / "38.5" / "38" → gram bulat (maks. 3 desimal). Kosong/tak valid → 0 (API menjawab "Bobot wajib diisi dan harus lebih dari 0."). */
export function kgToGrams(raw: string | null | undefined): number {
	const s = (raw ?? '').trim().replace(/\s+/g, '').replace(',', '.');
	if (!/^\d+(\.\d{1,3})?$/.test(s)) return 0;
	return Math.round(Number(s) * 1000);
}

/** Gram → isian kg ("38500" → "38,5"). */
export function gramsToKgInput(grams: number): string {
	if (!Number.isFinite(grams) || grams <= 0) return '';
	return String(grams / 1000).replace('.', ',');
}

export interface LineInput {
	seq: number;
	eartag: string;
	weight_g: number;
}

/** Baris form (array sejajar) → badan `PUT`. Urutan form = `seq` 1..n; indeks galat `lines.N` = indeks array ini. */
export function buildLines(eartags: string[], weightsKg: string[]): LineInput[] {
	return eartags.map((e, i) => ({ seq: i + 1, eartag: e.trim(), weight_g: kgToGrams(weightsKg[i]) }));
}
