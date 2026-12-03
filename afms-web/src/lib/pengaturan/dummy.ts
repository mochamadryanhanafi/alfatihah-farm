// Pembantu tampilan menu Data Contoh (aman dipakai di browser; logika berkas ada di lib/server/dummy.ts).
/** Nama kelompok untuk berkas di akar folder dummy-data (README, _shared.json, validate.js). */
export const ROOT_GROUP = '_root';

export function humanBytes(n: number): string {
	if (n < 1024) return `${n} B`;
	if (n < 1024 * 1024) return `${(n / 1024).toFixed(1).replace('.', ',')} KB`;
	return `${(n / 1024 / 1024).toFixed(1).replace('.', ',')} MB`;
}
