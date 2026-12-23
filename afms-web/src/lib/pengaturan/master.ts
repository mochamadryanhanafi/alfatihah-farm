// Pembantu tampilan Master Data generik (murni, diuji).
import { rupiah, weight } from '#lib/format/index';
import type { Dataset, DatasetField, DatasetRecord, Ref } from './types';

// TODO(design): kontrak tidak memberi label enum field dataset (hanya nilai `snake_case`); ini padanan sementara.
// Nilai tak dikenal ditampilkan apa adanya.
export const ENUM_VALUE_LABEL: Record<string, string> = {
	left: 'Kiri',
	right: 'Kanan',
	per_kg: 'Per kg',
	per_head: 'Per ekor',
	kg: 'kg',
	pcs: 'pcs',
	cold_storage: 'Cold Storage',
	chiller: 'Chiller',
	freezer: 'Freezer',
	feed: 'Pakan',
	medicine: 'Obat',
	vitamin: 'Vitamin',
	supplement: 'Suplemen',
	other: 'Lainnya',
	purchase: 'Pembelian',
	medical: 'Medis',
	slaughter: 'Pemotongan',
	transport: 'Transportasi',
	labor: 'Tenaga Kerja',
	operational: 'Operasional',
	morning: 'Pagi',
	afternoon: 'Sore',
	night: 'Malam',
	task_completion: 'Penyelesaian Tugas',
	punctuality: 'Ketepatan Waktu',
	shift_attendance: 'Kehadiran Shift',
	aqiqah: 'Jasa Aqiqah',
	fertilizer: 'Pupuk'
};

/** Petunjuk di bawah isian tertentu (`dataset.field`). TODO(design): teks baru, belum ada di DESIGN.md. */
export const FIELD_HINT: Record<string, string> = {
	'sales-services.unit': 'Contoh: ekor, karung, plastik PE. Dipakai juga sebagai satuan harga. Order yang sudah tersimpan tidak berubah.'
};

/** Nilai satu field → teks tampilan. Uang hanya bila nilainya ada (tidak pernah "Rp 0" pengganti). */
export function formatField(f: DatasetField, rec: DatasetRecord): string {
	const v = rec[f.key];
	if (v === undefined) return '—';
	if (v === null || v === '') return f.type === 'gram' && f.key.startsWith('max') ? 'Tanpa batas' : '—';
	switch (f.type) {
		case 'boolean':
			return v ? 'Ya' : 'Tidak';
		case 'gram':
			return weight(Number(v));
		case 'money':
			return rupiah(Number(v));
		case 'percent':
			return `${v}%`;
		case 'enum':
			return ENUM_VALUE_LABEL[String(v)] ?? String(v);
		case 'ref': {
			const ref = rec[f.key.replace(/_id$/, '')] as Ref | undefined;
			return ref?.name ?? String(v);
		}
		default:
			return String(v);
	}
}

/** Kolom khusus dataset yang ditampilkan di daftar: maksimal 4, tanpa teks panjang. */
export function listFields(ds: Pick<Dataset, 'fields'>, max = 4): DatasetField[] {
	return ds.fields.filter((f) => f.type !== 'text' && f.key !== 'code').slice(0, max);
}

/** Boleh menulis dataset: `master.manage` DAN izin tambahan dataset (farm.admin untuk `farms`). */
export function canWriteDataset(can: (p: string) => boolean, ds: Pick<Dataset, 'write_permission'>): boolean {
	return can('master.manage') && can(ds.write_permission);
}

/** Untuk bentuk body: kode kosong = dihilangkan (server membuat kode otomatis). */
export function withoutEmptyCode<T extends Record<string, unknown>>(body: T): T {
	const out = { ...body };
	if (out.code === null || out.code === '' || out.code === undefined) delete out.code;
	return out;
}

/** Nilai awal input untuk satu field (gram → kg dengan koma desimal). */
export function inputValue(f: DatasetField, rec?: DatasetRecord | null): string {
	const v = rec?.[f.key];
	if (v === undefined || v === null) return '';
	if (f.type === 'gram') return String(Number(v) / 1000).replace('.', ',');
	return String(v);
}
