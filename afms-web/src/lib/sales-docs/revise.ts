// Revisi invoice terbatas (07 §6.13.3): `PATCH /v1/invoices/{id}` hanya berisi field yang berubah.
// Server menghitung ulang subtotal/total/terbilang/status — klien tidak menghitung apa pun.
import type { InvoiceDetail } from './types';

export const FEE_KINDS = ['shipping', 'chiller', 'driver', 'driver_overtime', 'other'] as const;
export type FeeKind = (typeof FEE_KINDS)[number];

const MONEY = /^\d+$/;

/** Rupiah bulat dari isian ("1.500.000" → 1500000). Kosong → null; tak valid → -1 (dikirim agar API yang menolak dengan pesannya). */
export function parseRupiah(raw: string | null | undefined): number | null {
	const s = (raw ?? '').trim().replace(/[.\s]/g, '');
	if (s === '') return null;
	return MONEY.test(s) && Number.isSafeInteger(Number(s)) ? Number(s) : -1;
}

const nz = (v: string | null | undefined) => {
	const t = (v ?? '').trim();
	return t === '' ? null : t;
};

export interface ReviseFee {
	kind: string;
	amount: number;
	note: string;
}

/** Baris biaya yang dikirim, urut sesuai `FEE_KINDS`; baris tanpa nominal dilewati. Indeksnya = indeks galat `extra_costs.N`. */
export function feeRows(get: (name: string) => string): ReviseFee[] {
	const out: ReviseFee[] = [];
	for (const kind of FEE_KINDS) {
		const amount = parseRupiah(get(`fee_${kind}_amount`));
		if (amount === null) continue;
		out.push({ kind, amount, note: get(`fee_${kind}_note`).trim() });
	}
	return out;
}

/** Isian awal `fee_*` dari invoice. */
export function currentFees(inv: Pick<InvoiceDetail, 'extra_costs'>): Record<string, { amount: string; note: string }> {
	const m: Record<string, { amount: string; note: string }> = {};
	for (const k of FEE_KINDS) m[k] = { amount: '', note: '' };
	for (const x of inv.extra_costs ?? []) m[x.kind] = { amount: String(x.amount), note: x.note ?? '' };
	return m;
}

/**
 * Badan PATCH dari isian form dibanding invoice terkini. Hanya field yang berubah dikirim; tidak ada perubahan
 * → hanya `reason`/`version` (API menjawab "Tidak ada perubahan yang dikirim.").
 */
export function buildReviseBody(inv: InvoiceDetail, get: (name: string) => string, withItems: boolean, withFees: boolean): Record<string, unknown> {
	const body: Record<string, unknown> = { reason: get('reason').trim() };
	if (inv.version !== undefined) body.version = inv.version;

	const due = nz(get('due_date'));
	if (due !== null && due !== inv.due_date) body.due_date = due;
	const po = nz(get('customer_po'));
	if (po !== (inv.customer_po ?? null)) body.customer_po = po;
	const sd = nz(get('ship_date'));
	if (sd !== (inv.ship_date ?? null)) body.ship_date = sd;
	const sa = nz(get('ship_address'));
	if (sa !== (inv.ship_address ?? null)) body.ship_address = sa;

	if (withItems) {
		const rows = inv.items.map((it, i) => ({ id: it.id ?? '', unit_price: parseRupiah(get(`item_${i}_price`)) }));
		const changed = rows.some((r, i) => r.unit_price !== (inv.items[i].unit_price ?? null));
		if (changed) body.items = rows;
	}
	if (withFees) {
		const next = feeRows(get);
		const cur = (inv.extra_costs ?? []).filter((x) => x.amount > 0);
		// Nominal tak valid (-1) selalu dikirim agar API yang menolak dengan pesannya.
		const same =
			!next.some((x) => x.amount < 0) &&
			next.filter((x) => x.amount > 0).length === cur.length &&
			next.filter((x) => x.amount > 0).every((x) => cur.some((c) => c.kind === x.kind && c.amount === x.amount && (c.note ?? '') === x.note));
		if (!same) body.extra_costs = next;
	}
	return body;
}
