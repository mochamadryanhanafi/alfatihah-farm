// Form Buat & Ubah Surat Jalan (POST /v1/delivery-notes, kontrak 05 §5.6; PATCH …/{id}, kontrak 07 §6.13.6). Validasi saat simpan menampilkan SEMUA galat
// sekaligus dengan pesan persis kontrak; nomor (SJ-…), status, dan pengiriman dibuat server. Murni (dapat diuji).

export const DELIVERY_HEADER_FIELDS = [
	'invoice_id',
	'date',
	'type',
	'customer_id',
	'destination',
	'purpose',
	'origin_unit',
	'destination_unit',
	'vehicle',
	'plate_number',
	'driver_name',
	'note'
] as const;
export type DeliveryField = (typeof DELIVERY_HEADER_FIELDS)[number];
export type DeliveryValues = Record<DeliveryField, string>;

/** Satu baris item di form (dari invoice = `invoice_item_id` terisi; baris manual = kosong). */
export interface DeliveryRow {
	/** Kunci tampilan (stabil untuk `{#each}`), tidak dikirim. */
	k: number;
	invoice_item_id: string;
	title: string;
	subtitle: string;
	unit: string;
	qty: string;
	/** Bobot dalam kg (isian pengguna, "38,5"); dikirim sebagai gram. */
	weight_kg: string;
	note: string;
}

export interface RowErrors {
	qty?: string;
	weight_g?: string;
	note?: string;
	invoice_item_id?: string;
}

export const DELIVERY_MSG = {
	type: 'Jenis surat jalan wajib dipilih.',
	date: 'Tanggal tidak valid.',
	customer: 'Customer wajib dipilih.',
	destination: 'Tujuan / alamat kirim wajib diisi.',
	purpose: 'Keperluan terlalu panjang.',
	unit: 'Nama unit terlalu panjang.',
	vehicle: 'Akomodasi terlalu panjang.',
	plate: 'Nomor polisi terlalu panjang.',
	driver: 'Nama driver terlalu panjang.',
	note: 'Catatan terlalu panjang.',
	items: 'Tambahkan minimal satu item barang.',
	qty: 'Jumlah harus lebih dari 0.',
	weight: 'Bobot tidak boleh kurang dari 0.',
	itemNote: 'Keterangan terlalu panjang.'
} as const;

export const MAX_ITEMS = 200;
const ISO = /^\d{4}-\d{2}-\d{2}$/;

function isIsoDate(s: string): boolean {
	if (!ISO.test(s)) return false;
	const d = new Date(`${s}T00:00:00Z`);
	return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

/** Panjang dalam karakter (bukan unit UTF-16). */
const len = (s: string) => [...s].length;

/** "38,5" / "38.5" / "38" → gram bulat; kosong → `null`; bukan angka → `NaN`. */
export function kgToGrams(text: string): number | null {
	const t = text.trim().replace(/\s/g, '').replace(',', '.');
	if (t === '') return null;
	if (!/^-?\d+(\.\d+)?$/.test(t)) return Number.NaN;
	return Math.round(Number(t) * 1000);
}

/** gram → isian kg ("38500" → "38,5"). */
export function gramsToKg(g: number | null | undefined): string {
	if (g === null || g === undefined) return '';
	return String(g / 1000).replace('.', ',');
}

/** Qty > 0 sebagai string kontrak ("1", "2.5"); selain itu `null`. */
export function parseQtyPositive(text: string): string | null {
	const t = text.trim().replace(',', '.');
	if (!/^\d+(\.\d+)?$/.test(t)) return null;
	const n = Number(t);
	return n > 0 ? String(n) : null;
}

export function readDeliveryHeader(fd: FormData): DeliveryValues {
	const v = {} as DeliveryValues;
	for (const f of DELIVERY_HEADER_FIELDS) v[f] = String(fd.get(f) ?? '').trim();
	return v;
}

/** Baris dari isian paralel (`item_invoice_item_id[]`, `item_qty[]`, …) menurut urutan DOM. */
export function readDeliveryRows(fd: FormData): DeliveryRow[] {
	const col = (n: string) => fd.getAll(n).map(String);
	const ids = col('item_invoice_item_id');
	const titles = col('item_title');
	const subs = col('item_subtitle');
	const units = col('item_unit');
	const qtys = col('item_qty');
	const kgs = col('item_weight_kg');
	const notes = col('item_note');
	return ids.map((id, i) => ({
		k: i,
		invoice_item_id: id.trim(),
		title: titles[i] ?? '',
		subtitle: subs[i] ?? '',
		unit: units[i] ?? '',
		qty: (qtys[i] ?? '').trim(),
		weight_kg: (kgs[i] ?? '').trim(),
		note: (notes[i] ?? '').trim()
	}));
}

export interface DeliveryErrors {
	fields: Partial<Record<DeliveryField, string>>;
	rows: Record<number, RowErrors>;
	items?: string;
}

/** `itemsLocked` = sudah berangkat: tanggal, jenis, customer, dan item tidak ada di formulir sehingga tidak diperiksa. */
export function validateDelivery(v: DeliveryValues, rows: DeliveryRow[], { itemsLocked = false, dateRequired = false } = {}): DeliveryErrors {
	const fields: DeliveryErrors['fields'] = {};
	const rowErrors: Record<number, RowErrors> = {};
	if (!itemsLocked) {
		if (v.type !== 'live_animal' && v.type !== 'meat_product') fields.type = DELIVERY_MSG.type;
		if (v.date ? !isIsoDate(v.date) : dateRequired) fields.date = DELIVERY_MSG.date;
		if (!v.customer_id) fields.customer_id = DELIVERY_MSG.customer;
	}
	if (!v.destination || len(v.destination) > 300) fields.destination = DELIVERY_MSG.destination;
	if (len(v.purpose) > 120) fields.purpose = DELIVERY_MSG.purpose;
	if (len(v.origin_unit) > 80) fields.origin_unit = DELIVERY_MSG.unit;
	if (len(v.destination_unit) > 80) fields.destination_unit = DELIVERY_MSG.unit;
	if (len(v.vehicle) > 60) fields.vehicle = DELIVERY_MSG.vehicle;
	if (len(v.plate_number) > 15) fields.plate_number = DELIVERY_MSG.plate;
	if (len(v.driver_name) > 80) fields.driver_name = DELIVERY_MSG.driver;
	if (len(v.note) > 500) fields.note = DELIVERY_MSG.note;

	let items: string | undefined;
	if (itemsLocked) return { fields, rows: rowErrors, items };
	if (rows.length < 1 || rows.length > MAX_ITEMS) items = DELIVERY_MSG.items;
	rows.forEach((r, i) => {
		const e: RowErrors = {};
		if (parseQtyPositive(r.qty === '' ? '1' : r.qty) === null) e.qty = DELIVERY_MSG.qty;
		const g = kgToGrams(r.weight_kg);
		if (g !== null && (Number.isNaN(g) || g < 0)) e.weight_g = DELIVERY_MSG.weight;
		if (len(r.note) > 160) e.note = DELIVERY_MSG.itemNote;
		if (Object.keys(e).length) rowErrors[i] = e;
	});
	return { fields, rows: rowErrors, items };
}

export const hasDeliveryErrors = (e: DeliveryErrors) => Object.keys(e.fields).length > 0 || Object.keys(e.rows).length > 0 || Boolean(e.items);

const nul = (s: string) => (s === '' ? null : s);

const itemsBody = (rows: DeliveryRow[]) =>
	rows.map((r) => {
		const g = kgToGrams(r.weight_kg);
		return {
			invoice_item_id: nul(r.invoice_item_id),
			weight_g: g === null || Number.isNaN(g) ? null : g,
			qty: parseQtyPositive(r.qty === '' ? '1' : r.qty) ?? '1',
			note: nul(r.note)
		};
	});

/** Badan POST: opsional kosong = `null`; `date` kosong dihilangkan (bawaan server: hari ini). */
export function deliveryBody(v: DeliveryValues, rows: DeliveryRow[]): Record<string, unknown> {
	const body: Record<string, unknown> = {
		invoice_id: nul(v.invoice_id),
		type: v.type,
		customer_id: v.customer_id,
		destination: v.destination,
		purpose: nul(v.purpose),
		origin_unit: nul(v.origin_unit),
		destination_unit: nul(v.destination_unit),
		vehicle: nul(v.vehicle),
		plate_number: nul(v.plate_number),
		driver_name: nul(v.driver_name),
		note: nul(v.note),
		items: itemsBody(rows)
	};
	if (v.date) body.date = v.date;
	return body;
}

/** Badan PATCH. Setelah berangkat hanya header pengantaran yang dikirim (field lain ditolak server); customer hanya untuk surat jalan mandiri. */
export function deliveryPatchBody(v: DeliveryValues, rows: DeliveryRow[], version: number | undefined, itemsLocked: boolean): Record<string, unknown> {
	const body: Record<string, unknown> = {
		version,
		destination: v.destination,
		purpose: nul(v.purpose),
		origin_unit: nul(v.origin_unit),
		destination_unit: nul(v.destination_unit),
		vehicle: nul(v.vehicle),
		plate_number: nul(v.plate_number),
		driver_name: nul(v.driver_name),
		note: nul(v.note)
	};
	if (itemsLocked) return body;
	return { ...body, date: v.date, type: v.type, ...(v.invoice_id ? {} : { customer_id: v.customer_id }), items: itemsBody(rows) };
}

interface SourceItem {
	invoice_item_id?: string | null;
	title: string;
	subtitle: string | null;
	unit: string;
	qty: string;
	weight_g: number | null;
	note?: string | null;
}

/** Item API (prefill invoice / detail surat jalan) → baris form. */
export function rowsFromItems(items: readonly SourceItem[]): DeliveryRow[] {
	return items.map((it, k) => {
		const manual = !it.invoice_item_id;
		return {
			k,
			invoice_item_id: it.invoice_item_id ?? '',
			title: manual ? '' : it.title,
			subtitle: it.subtitle ?? '',
			unit: manual ? '' : it.unit,
			qty: it.qty,
			// Baris manual tanpa bobot tersimpan 0; tampilkan kosong seperti saat diisi.
			weight_kg: manual && !it.weight_g ? '' : gramsToKg(it.weight_g),
			note: it.note ?? ''
		};
	});
}

/** Galat per baris dari API: `items[2].qty` / `items.2.qty` → { 2: { qty } }; sisanya (bukan baris) dikembalikan terpisah. */
export function splitApiFieldErrors(fields: readonly { field: string; message: string; code?: string }[]): { header: Record<string, string>; rows: Record<number, RowErrors>; other: string[] } {
	const header: Record<string, string> = {};
	const rows: Record<number, RowErrors> = {};
	const other: string[] = [];
	for (const f of fields) {
		const m = /^items(?:\[(\d+)\]|\.(\d+))\.(\w+)$/.exec(f.field);
		if (m) {
			const i = Number(m[1] ?? m[2]);
			const key = m[3] as keyof RowErrors;
			(rows[i] ??= {})[key] ??= f.message;
		} else if ((DELIVERY_HEADER_FIELDS as readonly string[]).includes(f.field)) header[f.field] ??= f.message;
		else other.push(f.message);
	}
	return { header, rows, other };
}
