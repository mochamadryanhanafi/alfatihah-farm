import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import {
	deliveryBody,
	hasDeliveryErrors,
	readDeliveryHeader,
	readDeliveryRows,
	splitApiFieldErrors,
	rowsFromItems,
	validateDelivery
} from '#lib/dokumen/delivery';
import { FORBIDDEN_MESSAGE, loadCustomerOptions } from '#lib/penjualan/load.server';
import { jakartaToday } from '#lib/penjualan/period';
import type { DeliveryNoteDetail, DeliveryPrefill } from '#lib/penjualan/types';
import type { OpenInvoiceOption } from '#lib/sales-docs/types';
import { api } from '#lib/server/api';

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'sales.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });

	const invoiceParam = event.url.searchParams.get('invoice_id') ?? '';
	let prefill: DeliveryPrefill | null = null;
	let prefillError: string | null = null;
	if (invoiceParam) {
		if (!UUID.test(invoiceParam)) prefillError = 'Invoice tidak ditemukan.';
		else {
			const r = await api<DeliveryPrefill>(event, '/v1/delivery-notes/prefill', { query: { invoice_id: invoiceParam } });
			if (r.ok) prefill = r.data;
			else prefillError = r.error.message;
		}
	}

	const [customers, invoices] = await Promise.all([
		loadCustomerOptions(event, permissions),
		can(permissions, 'invoice.view')
			? // `deliverable`: belum punya surat jalan, termasuk yang sudah lunas (05 §5.8).
				api<OpenInvoiceOption[]>(event, '/v1/lookups/open-invoices', { query: { scope: 'deliverable', limit: 100 } }).then((r) => (r.ok ? r.data : []))
			: Promise.resolve([] as OpenInvoiceOption[])
	]);

	const rows = rowsFromItems(prefill?.items ?? []);

	return {
		invoiceParam: prefill ? invoiceParam : '',
		prefill,
		prefillError,
		// Tanpa invoice hanya bila diminta: surat jalan mandiri tidak menggerakkan Sales Order maupun ternak.
		standalone: !prefill && event.url.searchParams.get('mode') === 'mandiri',
		customers,
		invoices,
		rows,
		today: jakartaToday(),
		// Satu kunci per pemuatan form: kirim ulang/ketukan ganda tidak membuat surat jalan ganda.
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		// Izin sales.manage ditegakkan API (403 → banner); form hanya terbuka bagi yang punya izin (load).
		const fd = await event.request.formData();
		const values = readDeliveryHeader(fd);
		const rows = readDeliveryRows(fd);

		// Validasi saat simpan: semua galat sekaligus, tanpa memanggil API.
		const v = validateDelivery(values, rows);
		if (hasDeliveryErrors(v)) {
			return fail(422, { values, rows, errors: v.fields as Record<string, string>, rowErrors: v.rows, itemsError: v.items ?? null, banner: 'Ada isian yang belum benar.', extra: [] as string[] });
		}

		const idem = String(fd.get('idem') ?? '') || undefined;
		const r = await api<DeliveryNoteDetail>(event, '/v1/delivery-notes', { method: 'POST', body: deliveryBody(values, rows), idempotencyKey: idem });
		if (r.ok) redirect(303, `/delivery-notes/${r.data.id}?dibuat=1`);

		const s = splitApiFieldErrors(r.error.fields);
		const itemsError = r.error.fields.find((f) => f.field === 'items')?.message ?? null;
		const status = r.error.status === 0 ? 503 : r.error.status || 500;
		return fail(status, {
			values,
			rows,
			errors: s.header,
			rowErrors: s.rows,
			itemsError,
			// Pesan API apa adanya (409 state_conflict: "Invoice ini sudah memiliki surat jalan." dst.).
			banner: r.error.message,
			code: r.error.code,
			extra: s.other.filter((m) => m !== itemsError)
		});
	}
};
