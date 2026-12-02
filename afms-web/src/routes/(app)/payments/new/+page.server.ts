import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { jakartaDate } from '#lib/dashboard/period';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { FORBIDDEN_MESSAGE } from '#lib/sales-docs/load';
import { paymentBody, validatePayment, type PaymentErrors, type PaymentInput } from '#lib/sales-docs/payment-form';
import { sampleOpenInvoices } from '#lib/sales-docs/sample';
import type { OpenInvoiceOption, PaymentDetail } from '#lib/sales-docs/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'payment.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });

	const r = await api<OpenInvoiceOption[]>(event, '/v1/lookups/open-invoices', { query: { limit: 100 } });
	let invoices: OpenInvoiceOption[] = [];
	let sample = false;
	let loadError: string | null = null;
	if (r.ok) invoices = r.data;
	else if (isNotImplemented(r)) {
		invoices = sampleOpenInvoices(permissions);
		sample = true;
	} else loadError = r.error.message;

	return {
		invoices,
		sample,
		loadError,
		// Satu kunci per pemuatan form: kirim ulang/ketukan ganda tidak membuat pembayaran ganda.
		idempotencyKey: crypto.randomUUID(),
		invoiceId: event.url.searchParams.get('invoice_id') ?? '',
		today: jakartaDate(new Date()),
		money: can(permissions, 'finance.view')
	};
};

const str = (f: FormData, k: string) => String(f.get(k) ?? '').trim();

export const actions: Actions = {
	default: async (event) => {
		// Izin payment.manage ditegakkan API (403 → banner); form hanya terbuka bagi yang punya izin (load).
		const f = await event.request.formData();
		const values: PaymentInput = {
			invoice_id: str(f, 'invoice_id'),
			amount: str(f, 'amount'),
			payment_date: str(f, 'payment_date'),
			method: str(f, 'method') || 'transfer',
			bank_account: str(f, 'bank_account'),
			reference_number: str(f, 'reference_number'),
			note: str(f, 'note')
		};

		// Validasi saat simpan: semua galat sekaligus, tanpa memanggil API.
		const errors = validatePayment(values, jakartaDate(new Date()));
		if (Object.keys(errors).length > 0) return fail(422, { values, errors, banner: null as string | null });

		// Kunci idempoten per pengiriman form (dibawa field tersembunyi) agar kirim ulang aman.
		const key = str(f, 'idempotency_key') || undefined;
		const res = await api<PaymentDetail>(event, '/v1/payments', { method: 'POST', body: paymentBody(values), idempotencyKey: key });

		if (res.ok) redirect(303, `/payments/${res.data.id}?saved=1`);

		const apiErrors: PaymentErrors = {};
		for (const fe of res.error.fields) {
			if (fe.field in values) (apiErrors as Record<string, string>)[fe.field] ??= fe.message;
			else if (fe.field === 'proof_upload_id') apiErrors.note ??= fe.message;
		}
		// 501 = endpoint tulis belum ada: katakan terus terang, jangan pura-pura berhasil.
		const banner =
			res.error.status === 501
				? 'Pencatatan pembayaran belum tersedia di API (501). Pembayaran ini belum tersimpan.'
				: res.error.fields.length > 0
					? null
					: res.error.message;
		return fail(res.error.status && res.error.status >= 400 ? res.error.status : 503, { values, errors: apiErrors, banner });
	}
};
