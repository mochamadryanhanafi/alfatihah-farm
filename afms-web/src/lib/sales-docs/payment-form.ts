// Validasi form "Terima Pembayaran" (POST /v1/payments, 05-penjualan.md §5.7). Dijalankan saat simpan di server
// action agar semua galat tampil sekaligus; server tetap penentu akhir (galat API dipetakan balik ke field).
import { PAYMENT_METHOD_LABEL } from './labels';

export interface PaymentInput {
	invoice_id: string;
	amount: string;
	payment_date: string;
	method: string;
	bank_account: string;
	reference_number: string;
	note: string;
}

export type PaymentErrors = Partial<Record<keyof PaymentInput, string>>;

export const PAYMENT_MESSAGES = {
	invoice: 'Invoice wajib dipilih.',
	amount: 'Nominal wajib diisi, lebih dari 0.',
	dateFuture: 'Tanggal bayar tidak boleh melewati hari ini.',
	method: 'Metode pembayaran tidak dikenal.',
	bank: 'Rekening tujuan terlalu panjang.',
	reference: 'No. referensi terlalu panjang.',
	note: 'Catatan terlalu panjang.'
} as const;

/** Nominal rupiah bulat positif dari isian ("5600000", "5.600.000"); selain itu `null`. */
export function parseAmount(raw: string): number | null {
	const t = raw.trim().replace(/\./g, '');
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) && n > 0 ? n : null;
}

/** `today` = tanggal hari ini Asia/Jakarta (YYYY-MM-DD). */
export function validatePayment(input: PaymentInput, today: string): PaymentErrors {
	const e: PaymentErrors = {};
	if (!input.invoice_id) e.invoice_id = PAYMENT_MESSAGES.invoice;
	if (parseAmount(input.amount) === null) e.amount = PAYMENT_MESSAGES.amount;
	if (input.payment_date && input.payment_date > today) e.payment_date = PAYMENT_MESSAGES.dateFuture;
	if (!(input.method in PAYMENT_METHOD_LABEL)) e.method = PAYMENT_MESSAGES.method;
	if (input.bank_account.length > 100) e.bank_account = PAYMENT_MESSAGES.bank;
	if (input.reference_number.length > 60) e.reference_number = PAYMENT_MESSAGES.reference;
	if (input.note.length > 500) e.note = PAYMENT_MESSAGES.note;
	return e;
}

/** Badan permintaan: field kosong opsional dikirim sebagai null / dihilangkan (bawaan server). */
export function paymentBody(input: PaymentInput): Record<string, unknown> {
	const body: Record<string, unknown> = {
		invoice_id: input.invoice_id,
		amount: parseAmount(input.amount),
		method: input.method
	};
	if (input.payment_date) body.payment_date = input.payment_date;
	body.bank_account = input.bank_account.trim() || null;
	body.reference_number = input.reference_number.trim() || null;
	body.note = input.note.trim() || null;
	return body;
}
