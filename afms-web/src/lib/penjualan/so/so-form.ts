// Pembantu murni formulir Buat/Ubah Sales Order (AFMS-505). Kontrak: afms-api/docs/endpoints/05-penjualan.md §5.2.
// Klien TIDAK menghitung total/terbilang/status: semua angka datang dari `POST /v1/sales-orders/preview` dan respons simpan.
// Di sini hanya: bentuk isian ↔ badan permintaan, pembacaan angka dari teks, dan pemetaan galat field `items.N.…`.
import { kgToGrams } from '../weighnote';

export type LineType = 'livestock' | 'product_weight' | 'product_unit' | 'carcass' | 'service' | 'custom';

/** Satu baris keranjang (keadaan form). `key` hanya untuk render; urutan array = indeks `items.N`. */
export interface Line {
	key: number;
	type: LineType;
	/** livestock_id / stock_id / product_id / carcass_id / service_id sesuai `type`; kosong untuk `custom`. */
	refId: string;
	title: string;
	subtitle: string;
	/** Bobot kg (livestock: bobot transaksi; product_weight: berat). Karkas: hanya tampilan (terkunci). */
	weightKg: string;
	/** Bobot kg yang tampil terkunci (karkas) atau bobot terakhir (ternak). */
	lockedWeightG: number | null;
	lastWeightG: number | null;
	availableWeightG: number | null;
	availableQty: string | null;
	qty: string;
	unit: string;
	description: string;
	unitPrice: string;
	defaultPrice: number | null;
	priceUnit: string;
	/** Jasa di draft lama: harga bawaan yang tersimpan (dihitung ulang dari master bila draft disimpan lagi). */
	savedPrice: number | null;
}

export interface ExtraCostsValues {
	shipping_amount: string;
	shipping_note: string;
	chiller_amount: string;
	driver_amount: string;
	driver_overtime_amount: string;
	other_amount: string;
	other_note: string;
}

export interface HeaderValues {
	customer_id: string;
	customer_label: string;
	order_date: string;
	customer_po: string;
	price_basis: string;
	base_price: string;
	note: string;
}

export const EXTRA_AMOUNT_FIELDS = ['shipping_amount', 'chiller_amount', 'driver_amount', 'driver_overtime_amount', 'other_amount'] as const;

export function emptyExtraCosts(): ExtraCostsValues {
	return { shipping_amount: '', shipping_note: '', chiller_amount: '', driver_amount: '', driver_overtime_amount: '', other_amount: '', other_note: '' };
}

export function emptyHeader(today: string): HeaderValues {
	return { customer_id: '', customer_label: '', order_date: today, customer_po: '', price_basis: 'per_kg', base_price: '', note: '' };
}

/** Rupiah bulat dari isian ("150000", "150.000", "Rp 150.000"). Kosong → `undefined`; tidak valid → `NaN`. */
export function parseMoney(text: string): number | undefined {
	const t = text.replace(/^\s*Rp\s*/i, '').replace(/[\s.]/g, '');
	if (t === '') return undefined;
	if (!/^\d+$/.test(t)) return Number.NaN;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : Number.NaN;
}

/** Jumlah (desimal, maks. 3 angka) dari isian "2,5" → "2.5". Tidak valid → string asli (server yang menolak). */
export function normalizeQty(text: string): string {
	const s = text.trim().replace(/\s+/g, '').replace(',', '.');
	return /^\d+(\.\d{1,3})?$/.test(s) ? s : text.trim();
}

let seq = 1;
export const nextKey = () => seq++;

const blank = (): Omit<Line, 'key' | 'type'> => ({
	refId: '',
	title: '',
	subtitle: '',
	weightKg: '',
	lockedWeightG: null,
	lastWeightG: null,
	availableWeightG: null,
	availableQty: null,
	qty: '1',
	unit: '',
	description: '',
	unitPrice: '',
	defaultPrice: null,
	priceUnit: '',
	savedPrice: null
});

export function newLine(type: LineType, init: Partial<Line> = {}): Line {
	return { ...blank(), key: nextKey(), type, ...init };
}

/** Badan item untuk API dari satu baris. `canMoney=false` → tanpa `unit_price` (peran tanpa `finance.view` tidak mengirim 💰). */
export function lineBody(l: Line, canMoney: boolean): Record<string, unknown> {
	const b: Record<string, unknown> = { type: l.type };
	switch (l.type) {
		case 'livestock':
			b.livestock_id = l.refId;
			if (l.weightKg.trim() !== '') b.transaction_weight_g = kgToGrams(l.weightKg); // tidak valid → 0 → server menolak per baris
			break;
		case 'product_weight':
			b.stock_id = l.refId;
			b.weight_g = kgToGrams(l.weightKg);
			break;
		case 'product_unit':
			b.product_id = l.refId;
			b.qty = normalizeQty(l.qty);
			break;
		case 'carcass':
			b.carcass_id = l.refId; // berat terkunci: tidak dikirim
			break;
		case 'service':
			b.service_id = l.refId;
			b.qty = normalizeQty(l.qty);
			break;
		case 'custom':
			b.description = l.description.trim();
			b.qty = normalizeQty(l.qty);
			if (l.unit.trim() !== '') b.unit = l.unit.trim();
			break;
	}
	if (canMoney) {
		const p = parseMoney(l.unitPrice);
		if (p !== undefined) b.unit_price = Number.isNaN(p) ? 0 : p; // tidak valid → 0 → server: "Harga harus lebih dari 0."
	}
	return b;
}

export interface BodyInput {
	header: HeaderValues;
	lines: Line[];
	extra: ExtraCostsValues;
	canMoney: boolean;
}

/** Badan header + item + biaya (tanpa `intent`/`version`). Field kosong tidak dikirim agar bawaan server berlaku. */
export function buildBody(i: BodyInput): Record<string, unknown> {
	const h = i.header;
	const b: Record<string, unknown> = {};
	if (h.customer_id) b.customer_id = h.customer_id;
	if (h.order_date) b.order_date = h.order_date;
	b.customer_po = h.customer_po.trim() === '' ? null : h.customer_po.trim();
	b.note = h.note.trim() === '' ? null : h.note.trim();
	if (h.price_basis) b.price_basis = h.price_basis;
	if (i.canMoney) {
		const bp = parseMoney(h.base_price);
		b.base_price = bp === undefined ? null : Number.isNaN(bp) ? 0 : bp;
	}
	b.items = i.lines.map((l) => lineBody(l, i.canMoney));
	if (i.canMoney) {
		const x = i.extra;
		const ec: Record<string, unknown> = {};
		for (const f of EXTRA_AMOUNT_FIELDS) {
			const v = parseMoney(x[f]);
			if (v !== undefined) ec[f] = Number.isNaN(v) ? -1 : v; // tidak valid → -1 → server: "Biaya tidak boleh kurang dari 0."
		}
		if (x.shipping_note.trim() !== '') ec.shipping_note = x.shipping_note.trim();
		if (x.other_note.trim() !== '') ec.other_note = x.other_note.trim();
		b.extra_costs = ec;
	}
	return b;
}

/** Sanitasi di server: buang field yang bukan milik kontrak dan, tanpa `finance.view`, semua field 💰. */
export function sanitizeBody(raw: unknown, canMoney: boolean): Record<string, unknown> | null {
	if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null;
	const r = raw as Record<string, unknown>;
	const out: Record<string, unknown> = {};
	for (const k of ['customer_id', 'order_date', 'customer_po', 'note', 'price_basis']) if (k in r) out[k] = r[k];
	if (canMoney && 'base_price' in r) out.base_price = r.base_price;
	if (Array.isArray(r.items)) {
		out.items = r.items
			.filter((x): x is Record<string, unknown> => !!x && typeof x === 'object' && !Array.isArray(x))
			.map((x) => {
				const y: Record<string, unknown> = {};
				for (const k of ['type', 'livestock_id', 'transaction_weight_g', 'stock_id', 'weight_g', 'product_id', 'qty', 'carcass_id', 'service_id', 'description', 'unit']) {
					if (k in x && x[k] !== undefined) y[k] = x[k];
				}
				if (canMoney && 'unit_price' in x) y.unit_price = x.unit_price;
				return y;
			});
	}
	if (canMoney && r.extra_costs && typeof r.extra_costs === 'object' && !Array.isArray(r.extra_costs)) {
		const ec = r.extra_costs as Record<string, unknown>;
		const o: Record<string, unknown> = {};
		for (const k of [...EXTRA_AMOUNT_FIELDS, 'shipping_note', 'other_note']) if (k in ec) o[k] = ec[k];
		out.extra_costs = o;
	}
	return out;
}

export interface FieldError {
	field: string;
	message: string;
}

export interface MappedErrors {
	/** Galat kolom header / biaya (`customer_id`, `extra_costs.shipping_amount`, `items` …). */
	top: Record<string, string>;
	/** Galat per indeks baris → nama field (`unit_price`, `weight_g` …) → pesan. */
	lines: Record<number, Record<string, string>>;
}

/** `items.2.unit_price` → baris 2, `unit_price`. Field lain → `top`. Pesan APA ADANYA dari API. */
export function mapFieldErrors(fields: FieldError[]): MappedErrors {
	const top: Record<string, string> = {};
	const lines: Record<number, Record<string, string>> = {};
	for (const f of fields) {
		const m = /^items\.(\d+)(?:\.(.+))?$/.exec(f.field);
		if (m) {
			const idx = Number(m[1]);
			(lines[idx] ??= {})[m[2] ?? '_'] = f.message;
		} else if (!(f.field in top)) {
			top[f.field] = f.message;
		}
	}
	return { top, lines };
}

/** Pesan baris untuk ditampilkan di bawah baris keranjang (semua field baris digabung, tanpa duplikat). */
export function lineMessages(e: Record<string, string> | undefined): string[] {
	return e ? [...new Set(Object.values(e))] : [];
}

export type Intent = 'save_draft' | 'propose' | 'submit';
export const INTENTS: readonly Intent[] = ['save_draft', 'propose', 'submit'];
export const isIntent = (v: string): v is Intent => (INTENTS as readonly string[]).includes(v);

/** Prefill dari `GET /v1/sales-orders/{id}` (mode Ubah). Harga diisi hanya bila diketik pada dokumen (`price_source = item`). */
export interface DetailItemLike {
	type: string;
	title: string;
	subtitle: string | null;
	livestock?: { id?: string } | null;
	stock_id?: string | null;
	product_id?: string | null;
	carcass_id?: string | null;
	service_id?: string | null;
	qty: string;
	unit: string;
	weight_g: number | null;
	last_weight_g: number | null;
	price_unit: string;
	unit_price?: number;
	price_source: string;
}

const gramsKg = (g: number | null) => (g && g > 0 ? String(g / 1000).replace('.', ',') : '');

export function lineFromDetail(it: DetailItemLike, canMoney: boolean): Line | null {
	const price = canMoney && it.price_source === 'item' && it.unit_price !== undefined ? String(it.unit_price) : '';
	const common = { title: it.title, subtitle: it.subtitle ?? '', unitPrice: price, priceUnit: it.price_unit, unit: it.unit, qty: it.qty };
	switch (it.type) {
		case 'livestock':
			return newLine('livestock', { ...common, refId: it.livestock?.id ?? '', weightKg: gramsKg(it.weight_g), lastWeightG: it.last_weight_g });
		case 'product_weight':
			return newLine('product_weight', { ...common, refId: it.stock_id ?? '', weightKg: gramsKg(it.weight_g) });
		case 'product_unit':
			return newLine('product_unit', { ...common, refId: it.product_id ?? '' });
		case 'carcass':
			return newLine('carcass', { ...common, refId: it.carcass_id ?? '', lockedWeightG: it.weight_g });
		case 'service':
			return newLine('service', { ...common, refId: it.service_id ?? '', savedPrice: canMoney && it.price_source !== 'item' ? (it.unit_price ?? null) : null });
		case 'custom':
			return newLine('custom', { ...common, description: it.title });
		default:
			return null;
	}
}
