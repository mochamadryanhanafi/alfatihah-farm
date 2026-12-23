// Biaya tambahan penjualan: SATU sumber nama untuk seluruh web, sama persis dengan PDF invoice
// (05-penjualan.md §3 `extra_cost_kind`; di server: internal/platform/salesfee).
export const EXTRA_COST_KIND: Record<string, string> = {
	shipping: 'Ongkir',
	chiller: 'Biaya chiller',
	driver: 'Biaya driver',
	driver_overtime: 'Biaya driver di luar jam kerja',
	other: 'Biaya lainnya'
};

/** Urutan tampil & kirim biaya (sama dengan API dan PDF). */
export const FEE_KINDS = ['shipping', 'chiller', 'driver', 'driver_overtime', 'other'] as const;

/** Nama biaya + keterangannya seperti di PDF: "Biaya lainnya (e-toll)". */
export function feeName(kind: string, note?: string | null): string {
	const name = EXTRA_COST_KIND[kind] ?? EXTRA_COST_KIND.other;
	const n = (note ?? '').trim();
	return n ? `${name} (${n})` : name;
}

/** Biaya di bawah nominal ini (dan lebih dari 0) diberi peringatan, tidak ditolak. Sama dengan `salesfee.LowLimit` di API. */
export const LOW_FEE_LIMIT = 1000;

/** Kode `warnings[]` API untuk biaya terlalu kecil; di form peringatannya sudah tampil di bawah isian terkait. */
export const LOW_FEE_CODE = 'extra_cost_low';

/** `null`/`undefined`/`NaN` (kosong atau tak terbaca) bukan biaya kecil. */
export const isLowFee = (amount: number | null | undefined): boolean => typeof amount === 'number' && amount > 0 && amount < LOW_FEE_LIMIT;

/**
 * Kalimat sama dengan pesan API (05 §5.2; hasil hitung Lampiran Chiller: 07 §6.13.4). TODO(design): teks baru, belum ada di prototipe.
 * `computed` = nominalnya hasil hitung Lampiran Chiller, jadi yang diperiksa jarak, jam, dan tarifnya, bukan ketikannya.
 */
export const lowFeeMessage = (kind: string, computed = false): string =>
	`${EXTRA_COST_KIND[kind] ?? EXTRA_COST_KIND.other} di bawah Rp 1.000. ${computed ? 'Periksa lagi jarak, jam, dan tarif di Template Dokumen.' : 'Periksa lagi, mungkin kurang tiga angka nol.'}`;

/**
 * Peringatan untuk daftar biaya dokumen. Tanpa izin `finance.view` API tidak mengirim `amount`, jadi hasilnya kosong.
 * `chiller` = Lampiran Chiller dokumen itu: biaya yang nominalnya masih sama dengan hasil hitungnya memakai saran lampiran.
 */
export function lowFeeMessages(costs: { kind: string; amount?: number }[] | null | undefined, chiller?: { chiller_amount?: number; overtime_amount?: number } | null): string[] {
	const computed: Record<string, number | undefined> = { chiller: chiller?.chiller_amount, driver_overtime: chiller?.overtime_amount };
	return (costs ?? []).filter((c) => isLowFee(c.amount)).map((c) => lowFeeMessage(c.kind, computed[c.kind] === c.amount));
}
