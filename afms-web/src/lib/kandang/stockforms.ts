// Validasi + penyusun badan untuk aksi tulis Stok, Pembelian, dan Pemberian Pakan (kontrak 03 §5.4–5.6).
// Pesan galat persis dari kontrak; yang tidak ada di kontrak ditandai TODO(design). Server tetap yang memvalidasi final.
import { ISO_DATE, isPositiveDecimal, jakartaToday, parseDecimal, parseRupiah, type FormErrors } from './formkit';

// ---- Penyesuaian stok (AFMS-306) ------------------------------------------------------------
export const ADJUST_FIELDS = ['date', 'physical_qty', 'reason'] as const;

export function validateAdjust(v: Record<string, string>, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	const date = v.date?.trim() ?? '';
	if (!ISO_DATE.test(date)) e.date = 'Tanggal wajib diisi.'; // TODO(design): teks tanggal kosong pada Penyesuaian
	else if (date > today) e.date = 'Tanggal tidak boleh melewati hari ini.';
	if (parseDecimal(v.physical_qty ?? '') === null) e.physical_qty = 'Stok fisik wajib diisi.';
	const reason = (v.reason ?? '').trim();
	if (reason.length === 0) e.reason = 'Alasan penyesuaian wajib diisi.';
	else if (reason.length > 200) e.reason = 'Alasan penyesuaian maksimal 200 karakter.'; // TODO(design)
	return e;
}

export function adjustBody(v: Record<string, string>, systemQty: string): Record<string, unknown> {
	return { date: v.date.trim(), system_qty: systemQty, physical_qty: parseDecimal(v.physical_qty), reason: v.reason.trim() };
}

// ---- Catat pemakaian item non-pakan (AFMS-307) ----------------------------------------------
export const USAGE_FIELDS = ['qty', 'date', 'pen_id', 'notes'] as const;

export function validateUsage(v: Record<string, string>, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	if (!isPositiveDecimal(parseDecimal(v.qty ?? ''))) e.qty = 'Jumlah dipakai wajib diisi.';
	const date = v.date?.trim() ?? '';
	if (!ISO_DATE.test(date)) e.date = 'Tanggal wajib diisi.';
	else if (date > today) e.date = 'Tanggal tidak boleh melewati hari ini.'; // TODO(design): teks tanggal masa depan
	if (!(v.pen_id ?? '').trim()) e.pen_id = 'Pilih kandang untuk alokasi pemakaian.';
	if ((v.notes ?? '').trim().length > 200) e.notes = 'Catatan maksimal 200 karakter.'; // TODO(design)
	return e;
}

export function usageBody(v: Record<string, string>, officerId: string): Record<string, unknown> {
	const notes = v.notes.trim();
	return { qty: parseDecimal(v.qty), date: v.date.trim(), pen_id: v.pen_id.trim(), officer_id: officerId, notes: notes === '' ? null : notes };
}

// ---- Pembelian persediaan (AFMS-303) ---------------------------------------------------------
export interface PurchaseRow {
	item_id: string;
	qty: string;
	input_unit: string;
	unit_price: string;
}
export const emptyPurchaseRow = (): PurchaseRow => ({ item_id: '', qty: '', input_unit: 'base', unit_price: '' });

export interface PurchaseValues {
	delivery_date: string;
	invoice_no: string;
	supplier_id: string;
	pen_id: string;
	payment_status: string;
	paid_date: string;
	notes: string;
	rows: PurchaseRow[];
}

export const PURCHASE_HEAD_FIELDS = ['delivery_date', 'invoice_no', 'supplier_id', 'pen_id', 'payment_status', 'paid_date', 'notes'] as const;

export function emptyPurchase(today: string): PurchaseValues {
	return { delivery_date: today, invoice_no: '', supplier_id: '', pen_id: '', payment_status: 'unpaid', paid_date: '', notes: '', rows: [emptyPurchaseRow()] };
}

/** Baris yang seluruh kolomnya kosong (selain satuan) diabaikan, kecuali tinggal satu-satunya. */
const rowBlank = (r: PurchaseRow) => !r.item_id.trim() && !r.qty.trim() && !r.unit_price.trim();

/** Baca isian form → nilai (kolom baris sejajar lewat `getAll`). */
export function readPurchase(fd: FormData): PurchaseValues {
	const s = (k: string) => String(fd.get(k) ?? '');
	const ids = fd.getAll('item_id').map(String);
	const qtys = fd.getAll('qty').map(String);
	const units = fd.getAll('input_unit').map(String);
	const prices = fd.getAll('unit_price').map(String);
	const rows = ids.map((id, i) => ({ item_id: id, qty: qtys[i] ?? '', input_unit: units[i] || 'base', unit_price: prices[i] ?? '' }));
	return {
		delivery_date: s('delivery_date'),
		invoice_no: s('invoice_no'),
		supplier_id: s('supplier_id'),
		pen_id: s('pen_id'),
		payment_status: s('payment_status'),
		paid_date: s('paid_date'),
		notes: s('notes'),
		rows: rows.length ? rows : [emptyPurchaseRow()]
	};
}

/** Indeks baris asli yang dikirim ke API (setelah membuang baris kosong). */
export function sentRowIndexes(rows: readonly PurchaseRow[]): number[] {
	const idx = rows.map((_, i) => i).filter((i) => !rowBlank(rows[i]));
	return idx.length ? idx : rows.length ? [0] : [];
}

export function validatePurchase(v: PurchaseValues, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	const d = v.delivery_date.trim();
	if (!ISO_DATE.test(d)) e.delivery_date = 'Tanggal kirim wajib diisi.';
	else if (d > today) e.delivery_date = 'Tanggal kirim tidak boleh melewati hari ini.'; // TODO(design)
	if (v.invoice_no.trim().length > 40) e.invoice_no = 'No. nota maksimal 40 karakter.'; // TODO(design)
	if (v.payment_status !== 'paid' && v.payment_status !== 'unpaid') e.payment_status = 'Status bayar wajib dipilih.';
	if (v.payment_status === 'paid') {
		const p = v.paid_date.trim();
		if (!ISO_DATE.test(p)) e.paid_date = 'Tanggal bayar wajib diisi.';
		else if (p > today) e.paid_date = 'Tanggal bayar tidak boleh melewati hari ini.';
	}
	if (v.notes.trim().length > 200) e.notes = 'Catatan maksimal 200 karakter.'; // TODO(design)
	const sent = sentRowIndexes(v.rows);
	if (sent.length === 0) e.items = 'Isi minimal satu item pembelian.';
	const seen = new Set<string>();
	for (const i of sent) {
		const r = v.rows[i];
		if (!r.item_id.trim()) e[`items.${i}.item_id`] = 'Item wajib dipilih.';
		else if (seen.has(r.item_id)) e[`items.${i}.item_id`] = 'Item tidak boleh sama di dua baris.'; // TODO(design): kontrak hanya menyebut `item_id` unik
		else seen.add(r.item_id);
		if (!isPositiveDecimal(parseDecimal(r.qty))) e[`items.${i}.qty`] = 'Jumlah wajib diisi.';
		const price = parseRupiah(r.unit_price);
		if (price === null || price <= 0) e[`items.${i}.unit_price`] = 'Harga satuan wajib diisi.';
	}
	if (sent.length > 20) e.items = 'Maksimal 20 baris item.'; // TODO(design)
	return e;
}

/** Badan POST. Total tidak dikirim (dihitung server). `pic_id` = pengguna yang masuk. */
export function purchaseBody(v: PurchaseValues, picId: string): Record<string, unknown> {
	const nul = (s: string) => (s.trim() === '' ? null : s.trim());
	return {
		delivery_date: v.delivery_date.trim(),
		invoice_no: nul(v.invoice_no),
		supplier_id: nul(v.supplier_id),
		pen_id: nul(v.pen_id),
		payment_status: v.payment_status,
		...(v.payment_status === 'paid' ? { paid_date: v.paid_date.trim() } : {}),
		pic_id: picId,
		notes: nul(v.notes),
		items: sentRowIndexes(v.rows).map((i) => ({
			item_id: v.rows[i].item_id.trim(),
			qty: parseDecimal(v.rows[i].qty),
			input_unit: v.rows[i].input_unit === 'package' ? 'package' : 'base',
			unit_price: parseRupiah(v.rows[i].unit_price)
		}))
	};
}

/** Nama field galat API → nama kontrol form: `items.N.x` dipetakan balik ke indeks baris asli. */
export function purchaseFieldRename(sent: readonly number[]): (f: string) => string {
	return (f) => {
		const m = /^items\.(\d+)\.(.+)$/.exec(f);
		return m ? `items.${sent[Number(m[1])] ?? m[1]}.${m[2]}` : f;
	};
}

export const isPurchaseField = (f: string): boolean =>
	(PURCHASE_HEAD_FIELDS as readonly string[]).includes(f) || f === 'items' || /^items\.\d+\.(item_id|qty|input_unit|unit_price)$/.test(f);

// ---- Hapus pembelian / tandai dibayar ---------------------------------------------------------
export function validateMarkPaid(paidDate: string, today = jakartaToday()): FormErrors {
	const e: FormErrors = {};
	const p = paidDate.trim();
	if (p !== '' && !ISO_DATE.test(p)) e.paid_date = 'Tanggal bayar wajib diisi.'; // TODO(design): format tanggal tidak sah
	else if (p > today) e.paid_date = 'Tanggal bayar tidak boleh melewati hari ini.';
	return e;
}

// ---- Pemberian pakan ------------------------------------------------------------------------
export const REMOVE_ITEM_FIELDS = ['feeding_item_id', 'reason'] as const;
