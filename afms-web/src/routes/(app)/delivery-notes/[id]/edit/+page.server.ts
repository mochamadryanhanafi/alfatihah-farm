import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { deliveryPatchBody, hasDeliveryErrors, readDeliveryHeader, readDeliveryRows, rowsFromItems, splitApiFieldErrors, validateDelivery } from '#lib/dokumen/delivery';
import { parseVersion } from '#lib/penjualan/actions.server';
import { forbid, loadCustomerOptions, loadDetail } from '#lib/penjualan/load.server';
import type { DeliveryNoteDetail, DeliveryPrefill } from '#lib/penjualan/types';
import { api } from '#lib/server/api';

// Ubah Surat Jalan (PATCH /v1/delivery-notes/{id}, kontrak 07 §6.13.6).
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'sales.manage')) forbid();
	const id = event.params.id;
	const { data: note } = await loadDetail<DeliveryNoteDetail>(event, { permission: 'sales.view', path: `/v1/delivery-notes/${encodeURIComponent(id)}` });
	const editable = note.allowed_actions.includes('edit');
	const itemsLocked = note.shipment_status !== 'not_departed';
	const invoiceId = note.invoice?.id ?? '';

	// Item invoice yang pernah dihapus dari surat jalan ini ditawarkan lagi; gagal dimuat = tidak ditawarkan.
	const [prefill, customers] = await Promise.all([
		editable && !itemsLocked && invoiceId
			? api<DeliveryPrefill>(event, '/v1/delivery-notes/prefill', { query: { invoice_id: invoiceId, delivery_note_id: id } }).then((r) => (r.ok ? r.data : null))
			: null,
		editable && !itemsLocked && !note.invoice ? loadCustomerOptions(event, permissions) : []
	]);

	return {
		note,
		editable,
		itemsLocked,
		invoiceId,
		customers,
		rows: rowsFromItems(note.items),
		invoiceRows: rowsFromItems(prefill?.items ?? []),
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		// Izin dan status ditegakkan API (403/409 → banner).
		const fd = await event.request.formData();
		const itemsLocked = fd.get('locked') === '1';
		const values = readDeliveryHeader(fd);
		const rows = readDeliveryRows(fd);

		const v = validateDelivery(values, rows, { itemsLocked, dateRequired: true });
		if (hasDeliveryErrors(v)) {
			return fail(422, { values, rows, errors: v.fields as Record<string, string>, rowErrors: v.rows, itemsError: v.items ?? null, banner: 'Ada isian yang belum benar.', extra: [] as string[] });
		}

		const id = event.params.id;
		const r = await api<DeliveryNoteDetail>(event, `/v1/delivery-notes/${encodeURIComponent(id)}`, {
			method: 'PATCH',
			body: deliveryPatchBody(values, rows, parseVersion(fd.get('version')), itemsLocked)
		});
		if (r.ok) redirect(303, `/delivery-notes/${id}?diubah=1`);

		const s = splitApiFieldErrors(r.error.fields);
		const itemsError = r.error.fields.find((f) => f.field === 'items')?.message ?? null;
		return fail(r.error.status === 0 ? 503 : r.error.status || 500, {
			values,
			rows,
			errors: s.header,
			rowErrors: s.rows,
			itemsError,
			banner: r.error.message,
			code: r.error.code,
			extra: s.other.filter((m) => m !== itemsError)
		});
	}
};
