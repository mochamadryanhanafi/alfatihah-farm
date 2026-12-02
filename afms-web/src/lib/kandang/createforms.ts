// Validasi + penyusun badan formulir PEMBUATAN/UBAH modul Kandang & Stok (gelombang 2b):
// Catat Pemberian Pakan (AFMS-309), Buat Mutasi (AFMS-205), Serah Terima (AFMS-208), Item Stok (AFMS-305).
// Pesan galat persis dari kontrak afms-api/docs/endpoints/03-kandang-stok.md; yang tidak ada di kontrak ditandai TODO(design).
// Server tetap memvalidasi final dan tetap penentu (kapasitas, karantina, stok, selisih, nomor dokumen).
import { ISO_DATE, isPositiveDecimal, jakartaToday, parseDecimal, parseRupiah, type FormErrors } from './formkit';

const nul = (s: string): string | null => (s.trim() === '' ? null : s.trim());
const sv = (fd: FormData, k: string) => String(fd.get(k) ?? '');

/** Nama field galat API `items.N.x` → `items.<indeks asli>.x` (N = urutan di antara baris yang dikirim). */
export function rowFieldRename(sent: readonly number[]): (f: string) => string {
	return (f) => {
		const m = /^items\.(\d+)\.(.+)$/.exec(f);
		return m ? `items.${sent[Number(m[1])] ?? m[1]}.${m[2]}` : f;
	};
}

// ---- Catat Pemberian Pakan (AFMS-309) -------------------------------------------------------------
export const TIME_SLOTS = ['morning', 'midday', 'evening', 'night'] as const;
export const FEEDING_HEAD_FIELDS = ['time_slot', 'date', 'pen_id', 'block_id', 'purpose', 'notes'] as const;

export interface FeedingRow {
	item_id: string;
	qty: string;
	input_unit: string;
}

export interface FeedingValues {
	time_slot: string;
	date: string;
	pen_id: string;
	block_id: string;
	purpose: string;
	notes: string;
	rows: FeedingRow[];
}

export function readFeeding(fd: FormData): FeedingValues {
	const ids = fd.getAll('item_id').map(String);
	const qtys = fd.getAll('qty').map(String);
	const units = fd.getAll('input_unit').map(String);
	return {
		time_slot: sv(fd, 'time_slot'),
		date: sv(fd, 'date'),
		pen_id: sv(fd, 'pen_id'),
		block_id: sv(fd, 'block_id'),
		purpose: sv(fd, 'purpose'),
		notes: sv(fd, 'notes'),
		rows: ids.map((id, i) => ({ item_id: id, qty: qtys[i] ?? '', input_unit: units[i] || 'base' }))
	};
}

/** Baris yang diisi (> 0). Kosong atau "0" dianggap tidak diisi; teks tak sah tetap dihitung agar galatnya tampil. */
export function isFeedingRowFilled(r: FeedingRow): boolean {
	const t = r.qty.trim();
	if (t === '') return false;
	const d = parseDecimal(t, 10);
	return d === null ? true : Number(d) !== 0;
}

export const sentFeedingRows = (rows: readonly FeedingRow[]): number[] => rows.map((_, i) => i).filter((i) => isFeedingRowFilled(rows[i]));

export function validateFeeding(v: FeedingValues, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	if (!(TIME_SLOTS as readonly string[]).includes(v.time_slot)) e.time_slot = 'Waktu pemberian wajib dipilih.';
	const d = v.date.trim();
	if (!ISO_DATE.test(d)) e.date = 'Tanggal wajib diisi.'; // TODO(design): teks tanggal kosong pada Catat Pemberian
	else if (d > today) e.date = 'Tanggal tidak boleh melewati hari ini.';
	if (!v.pen_id.trim()) e.pen_id = 'Kandang wajib dipilih.';
	const purpose = v.purpose.trim();
	if (purpose.length === 0) e.purpose = 'Tujuan wajib diisi.';
	else if (purpose.length > 80) e.purpose = 'Tujuan maksimal 80 karakter.'; // TODO(design)
	if (v.notes.trim().length > 200) e.notes = 'Keterangan maksimal 200 karakter.'; // TODO(design)
	const sent = sentFeedingRows(v.rows);
	if (sent.length === 0) e.items = 'Isi jumlah minimal satu jenis pakan.';
	const seen = new Set<string>();
	for (const i of sent) {
		const r = v.rows[i];
		if (!isPositiveDecimal(parseDecimal(r.qty))) e[`items.${i}.qty`] = 'Jumlah harus lebih dari 0.';
		if (seen.has(r.item_id)) e[`items.${i}.item_id`] = 'Item tidak boleh sama di dua baris.'; // TODO(design): kontrak hanya menyebut `item_id` unik
		seen.add(r.item_id);
	}
	return e;
}

/** Badan POST /v1/feedings. `officer` = pengguna dari token (tidak dikirim). */
export function feedingBody(v: FeedingValues): Record<string, unknown> {
	return {
		time_slot: v.time_slot,
		date: v.date.trim(),
		pen_id: v.pen_id.trim(),
		block_id: nul(v.block_id),
		purpose: v.purpose.trim(),
		notes: nul(v.notes),
		items: sentFeedingRows(v.rows).map((i) => ({
			item_id: v.rows[i].item_id,
			qty: parseDecimal(v.rows[i].qty),
			input_unit: v.rows[i].input_unit === 'package' ? 'package' : 'base'
		}))
	};
}

export const isFeedingField = (f: string): boolean =>
	(FEEDING_HEAD_FIELDS as readonly string[]).includes(f) || f === 'items' || /^items\.\d+\.(item_id|qty|input_unit)$/.test(f);

// ---- Buat Mutasi (AFMS-205) --------------------------------------------------------------------------
export const TRANSFER_TYPES = ['pen', 'block', 'animal'] as const;
export const TRANSFER_REASONS = ['separation', 'capacity', 'quarantine', 'other'] as const;
export const TRANSFER_HEAD_FIELDS = [
	'type',
	'date',
	'source_pen_id',
	'source_block_id',
	'dest_pen_id',
	'dest_block_id',
	'reason',
	'quarantine_reason',
	'reason_note',
	'notes'
] as const;

export interface TransferValues {
	type: string;
	date: string;
	source_pen_id: string;
	source_block_id: string;
	dest_pen_id: string;
	dest_block_id: string;
	reason: string;
	quarantine_reason: string;
	reason_note: string;
	notes: string;
	livestock_ids: string[];
}

export function readTransfer(fd: FormData): TransferValues {
	return {
		type: sv(fd, 'type'),
		date: sv(fd, 'date'),
		source_pen_id: sv(fd, 'source_pen_id'),
		source_block_id: sv(fd, 'source_block_id'),
		dest_pen_id: sv(fd, 'dest_pen_id'),
		dest_block_id: sv(fd, 'dest_block_id'),
		reason: sv(fd, 'reason'),
		quarantine_reason: sv(fd, 'quarantine_reason'),
		reason_note: sv(fd, 'reason_note'),
		notes: sv(fd, 'notes'),
		livestock_ids: [...new Set(fd.getAll('livestock_ids').map(String).filter(Boolean))]
	};
}

export function validateTransfer(v: TransferValues, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	if (!(TRANSFER_TYPES as readonly string[]).includes(v.type)) e.type = 'Jenis mutasi wajib dipilih.';
	const d = v.date.trim();
	if (!ISO_DATE.test(d)) e.date = 'Tanggal mutasi wajib diisi.'; // TODO(design): teks tanggal kosong pada Buat Mutasi
	else if (d > today) e.date = 'Tanggal mutasi tidak boleh melewati hari ini.';
	if (v.type !== 'animal' && !v.source_pen_id.trim()) e.source_pen_id = 'Kandang asal wajib dipilih.';
	if (v.type === 'block' && !v.source_block_id.trim()) e.source_block_id = 'Blok asal wajib dipilih.';
	if (v.livestock_ids.length === 0) e.livestock_ids = 'Pilih minimal satu ternak.';
	else if (v.livestock_ids.length > 200) e.livestock_ids = 'Maksimal 200 ternak per mutasi.'; // TODO(design): batas 200 dari kontrak tanpa teks
	if (!v.dest_pen_id.trim()) e.dest_pen_id = 'Kandang tujuan wajib dipilih.';
	else if (v.type === 'pen' && v.dest_pen_id === v.source_pen_id) e.dest_pen_id = 'Mutasi Kandang harus ke kandang lain.';
	else if (v.type === 'block' && v.dest_pen_id !== v.source_pen_id) e.dest_pen_id = 'Mutasi Blok harus di kandang yang sama.';
	if (!v.dest_block_id.trim()) e.dest_block_id = 'Blok tujuan wajib dipilih.';
	else if (v.type === 'block' && v.dest_block_id === v.source_block_id) e.dest_block_id = 'Blok tujuan sama dengan blok asal.';
	if (!(TRANSFER_REASONS as readonly string[]).includes(v.reason)) e.reason = 'Alasan mutasi wajib dipilih.';
	if (v.reason === 'quarantine' && v.quarantine_reason !== 'sick' && v.quarantine_reason !== 'birth') e.quarantine_reason = 'Alasan karantina wajib dipilih.';
	if (v.reason === 'other') {
		const n = v.reason_note.trim();
		if (n.length === 0 || n.length > 120) e.reason_note = 'Keterangan alasan wajib diisi.';
	}
	if (v.notes.trim().length > 500) e.notes = 'Catatan maksimal 500 karakter.'; // TODO(design)
	return e;
}

/** Badan POST /v1/transfers. `type=animal`: field asal tidak dikirim (server menurunkannya dari lokasi ternak). */
export function transferBody(v: TransferValues): Record<string, unknown> {
	return {
		type: v.type,
		date: v.date.trim(),
		...(v.type !== 'animal' ? { source_pen_id: v.source_pen_id } : {}),
		...(v.type === 'block' ? { source_block_id: v.source_block_id } : {}),
		livestock_ids: v.livestock_ids,
		dest_pen_id: v.dest_pen_id,
		dest_block_id: v.dest_block_id,
		reason: v.reason,
		...(v.reason === 'quarantine' ? { quarantine_reason: v.quarantine_reason } : {}),
		...(v.reason === 'other' ? { reason_note: v.reason_note.trim() } : {}),
		notes: nul(v.notes)
	};
}

export const isTransferField = (f: string): boolean => (TRANSFER_HEAD_FIELDS as readonly string[]).includes(f) || f === 'livestock_ids' || /^livestock_ids\.\d+$/.test(f);

/** `livestock_ids.N` → `livestock_ids` (satu tempat galat untuk daftar ternak). */
export const transferFieldRename = (f: string): string => (/^livestock_ids\.\d+$/.test(f) ? 'livestock_ids' : f);

/** Eartag dari teks tempel → id ternak yang ada di daftar kandidat. Tidak ditemukan dikembalikan terpisah. */
export function matchEartags(text: string, candidates: readonly { livestock_id: string; eartag: string }[]): { ids: string[]; missing: string[] } {
	const byTag = new Map(candidates.map((c) => [c.eartag.toUpperCase(), c.livestock_id]));
	const ids: string[] = [];
	const missing: string[] = [];
	for (const part of text.split(/[\s,;]+/)) {
		const t = part.trim().toUpperCase();
		if (!t) continue;
		const id = byTag.get(t);
		if (id) {
			if (!ids.includes(id)) ids.push(id);
		} else if (!missing.includes(t)) missing.push(t);
	}
	return { ids, missing };
}

// ---- Serah Terima (AFMS-208) -------------------------------------------------------------------------
export const SUPPLY = ['sufficient', 'low', 'empty'] as const;
export const HANDOVER_FIELDS = [
	'date',
	'handover_time',
	'from_shift_id',
	'to_shift_id',
	'receiver_id',
	'pen_id',
	'block_id',
	'physical_count',
	'sick_count',
	'quarantine_count',
	'dead_count',
	'feed_status',
	'water_status',
	'issue',
	'follow_up',
	'notes'
] as const;

export type HandoverValues = Record<(typeof HANDOVER_FIELDS)[number], string>;

export function readHandover(fd: FormData): HandoverValues {
	return Object.fromEntries(HANDOVER_FIELDS.map((k) => [k, sv(fd, k)])) as HandoverValues;
}

/** Bilangan bulat tak negatif dari isian; `null` bila bukan bilangan bulat. */
export function parseCount(text: string): number | null {
	const t = text.trim();
	return /^\d+$/.test(t) ? Number(t) : null;
}

export function validateHandover(v: HandoverValues, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	const d = v.date.trim();
	if (!ISO_DATE.test(d)) e.date = 'Tanggal wajib diisi.';
	else if (d > today) e.date = 'Tanggal tidak boleh melewati hari ini.'; // TODO(design): teks tanggal masa depan pada Serah Terima
	if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(v.handover_time.trim())) e.handover_time = 'Jam serah terima wajib diisi.';
	if (!v.from_shift_id.trim()) e.from_shift_id = 'Shift asal wajib dipilih.';
	if (!v.to_shift_id.trim()) e.to_shift_id = 'Shift berikutnya wajib dipilih.';
	else if (v.to_shift_id === v.from_shift_id) e.to_shift_id = 'Shift berikutnya harus berbeda dari shift asal.';
	if (!v.receiver_id.trim()) e.receiver_id = 'Petugas menerima wajib dipilih.';
	if (!v.pen_id.trim()) e.pen_id = 'Kandang wajib dipilih.';
	const phys = parseCount(v.physical_count);
	if (phys === null) e.physical_count = 'Jumlah fisik wajib diisi.';
	else if (phys > 99999) e.physical_count = 'Jumlah fisik maksimal 99.999.'; // TODO(design): batas 99.999 dari kontrak tanpa teks
	for (const k of ['sick_count', 'quarantine_count', 'dead_count'] as const) {
		const t = v[k].trim();
		if (t !== '' && parseCount(t) === null) e[k] = 'Jumlah tidak boleh kurang dari 0.'; // TODO(design): teks "bukan bilangan bulat"
	}
	if (!(SUPPLY as readonly string[]).includes(v.feed_status)) e.feed_status = 'Status pakan wajib dipilih.';
	if (!(SUPPLY as readonly string[]).includes(v.water_status)) e.water_status = 'Status air wajib dipilih.';
	for (const k of ['issue', 'follow_up', 'notes'] as const) {
		if (v[k].trim().length > 500) e[k] = 'Maksimal 500 karakter.'; // TODO(design)
	}
	return e;
}

/** Badan POST /v1/handovers. `giver` = pengguna dari token (tidak dikirim). Jumlah sistem TIDAK dikenal klien (hitung buta). */
export function handoverBody(v: HandoverValues): Record<string, unknown> {
	return {
		date: v.date.trim(),
		handover_time: v.handover_time.trim(),
		from_shift_id: v.from_shift_id,
		to_shift_id: v.to_shift_id,
		receiver_id: v.receiver_id.trim(),
		pen_id: v.pen_id,
		block_id: nul(v.block_id),
		physical_count: parseCount(v.physical_count),
		sick_count: parseCount(v.sick_count) ?? 0,
		quarantine_count: parseCount(v.quarantine_count) ?? 0,
		dead_count: parseCount(v.dead_count) ?? 0,
		feed_status: v.feed_status,
		water_status: v.water_status,
		issue: nul(v.issue),
		follow_up: nul(v.follow_up),
		notes: nul(v.notes)
	};
}

export const isHandoverField = (f: string): boolean => (HANDOVER_FIELDS as readonly string[]).includes(f);

// ---- Item Stok (AFMS-305: Item Baru / Ubah Item) ----------------------------------------------------
export const ITEM_FIELDS = ['name', 'category_id', 'unit', 'package_unit', 'package_size_qty', 'default_supplier_id', 'min_qty', 'last_price', 'status'] as const;
export type ItemValues = Record<(typeof ITEM_FIELDS)[number], string>;

export function readItem(fd: FormData): ItemValues {
	return Object.fromEntries(ITEM_FIELDS.map((k) => [k, sv(fd, k)])) as ItemValues;
}

export function validateItem(v: ItemValues, mode: 'create' | 'edit' = 'create'): FormErrors {
	const e: FormErrors = {};
	const name = v.name.trim();
	if (name.length === 0) e.name = 'Nama item wajib diisi.';
	else if (name.length > 80) e.name = 'Nama item maksimal 80 karakter.'; // TODO(design)
	if (!v.category_id.trim()) e.category_id = 'Kategori wajib dipilih.';
	const unit = v.unit.trim();
	if (unit.length === 0) e.unit = 'Satuan wajib diisi.';
	else if (unit.length > 10) e.unit = 'Satuan maksimal 10 karakter.'; // TODO(design)
	const pu = v.package_unit.trim();
	if (pu.length > 10) e.package_unit = 'Kemasan maksimal 10 karakter.'; // TODO(design)
	else if (pu !== '' && pu.toLowerCase() === unit.toLowerCase()) e.package_unit = 'Kemasan tidak boleh sama dengan satuan.';
	if (pu !== '') {
		if (!isPositiveDecimal(parseDecimal(v.package_size_qty))) e.package_size_qty = 'Isi per kemasan wajib diisi bila satuan kemasan diisi.';
	}
	const min = v.min_qty.trim();
	if (min !== '' && parseDecimal(min) === null) e.min_qty = 'Stok minimum tidak boleh kurang dari 0.';
	if (mode === 'create' && v.last_price.trim() !== '' && parseRupiah(v.last_price) === null) e.last_price = 'Harga terakhir tidak boleh kurang dari 0.';
	if (v.status !== 'active' && v.status !== 'inactive') e.status = 'Status wajib dipilih.';
	return e;
}

/** Badan POST /v1/stock-items. `last_price` 💰 hanya dikirim bila diisi (formulirnya hanya dirender untuk peran beruang). */
export function itemCreateBody(v: ItemValues): Record<string, unknown> {
	const pu = v.package_unit.trim();
	const price = v.last_price.trim() === '' ? null : parseRupiah(v.last_price);
	return {
		name: v.name.trim(),
		category_id: v.category_id,
		unit: v.unit.trim().toLowerCase(),
		...(pu ? { package_unit: pu.toLowerCase(), package_size_qty: parseDecimal(v.package_size_qty) } : {}),
		...(v.default_supplier_id.trim() ? { default_supplier_id: v.default_supplier_id } : {}),
		min_qty: parseDecimal(v.min_qty) ?? '0',
		...(price !== null ? { last_price: price } : {}),
		status: v.status
	};
}

/**
 * Badan PATCH /v1/stock-items/{id}: hanya field yang berubah + `version` (kontrak §5.4.4).
 * `last_price` tidak pernah dikirim (terkunci); `unit` hanya bila berubah (terkunci setelah ada transaksi).
 */
export function itemPatchBody(v: ItemValues, orig: ItemValues, version: number): Record<string, unknown> {
	const cur = itemCreateBody({ ...v, last_price: '' });
	const was = itemCreateBody({ ...orig, last_price: '' });
	const diff: Record<string, unknown> = {};
	for (const k of Object.keys(cur)) {
		if (JSON.stringify(cur[k]) !== JSON.stringify(was[k])) diff[k] = cur[k];
	}
	// Kemasan dikosongkan: key tidak ada di `cur`, tetapi ada di `was` → kirim null agar server mengosongkannya.
	if ('package_unit' in was && !('package_unit' in cur)) diff.package_unit = null;
	if (!('default_supplier_id' in cur) && 'default_supplier_id' in was) diff.default_supplier_id = null;
	return { ...diff, version };
}

export const isItemField = (f: string): boolean => (ITEM_FIELDS as readonly string[]).includes(f);
