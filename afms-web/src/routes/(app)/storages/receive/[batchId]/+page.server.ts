import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { lookup, post, rawValues, requireManage, str, validationFail } from '#lib/gudang/actions.server';
import { jakartaToday, validateReceive } from '#lib/gudang/forms';
import { loadDetail } from '#lib/gudang/load.server';
import type { ReceiptResult, ReceivableCarcasses } from '#lib/gudang/types';

// AFMS-409 Terima ke Cold Storage. Hanya pemegang inventory.manage; kontrak 04 §5.7/§5.12.
export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requireManage(permissions, 'inventory.manage');

	const { item } = await loadDetail<ReceivableCarcasses>(event, `/v1/slaughter-batches/${encodeURIComponent(params.batchId)}/receivable-carcasses`, {}, () => null);
	const [productTypes, locations] = await Promise.all([lookup(event, '/v1/lookups/product-types'), lookup(event, '/v1/lookups/storage-locations')]);
	return { rc: item, productTypes, locations, today: jakartaToday(), idem: crypto.randomUUID() };
};

const KEYS = ['product_type_id', 'location_id', 'received_on', 'recording_mode', 'note', 'slaughter_date'] as const;

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const batchId = event.params.batchId;
		const values = rawValues(fd, KEYS);
		const carcassIds = fd.getAll('carcass_ids').map(String).filter(Boolean);
		const echo = { ...values, carcass_ids: carcassIds.join(',') };
		const today = jakartaToday();

		const errors = validateReceive(
			{ product_type_id: values.product_type_id, received_on: values.received_on, recording_mode: values.recording_mode, note: values.note, carcass_ids: carcassIds },
			/^\d{4}-\d{2}-\d{2}$/.test(values.slaughter_date) ? values.slaughter_date : '0000-00-00',
			today
		);
		if (Object.keys(errors).length) return validationFail(errors, echo);

		const r = await post<ReceiptResult>(
			event,
			'/v1/cold-storage-receipts',
			{
				slaughter_batch_id: batchId,
				product_type_id: values.product_type_id,
				location_id: values.location_id.trim() || null,
				received_on: values.received_on,
				recording_mode: values.recording_mode,
				...(values.note.trim() ? { note: values.note.trim() } : {}),
				carcass_ids: carcassIds
			},
			str(fd, 'idem'),
			echo,
			['slaughter_batch_id', 'product_type_id', 'location_id', 'received_on', 'recording_mode', 'note', 'carcass_ids']
		);
		if (!r.ok) return r.failure;
		const d = r.res.data;
		const q = new URLSearchParams({ received: String(d.carcass_count), w: String(d.total_weight_g) });
		if (d.location) q.set('loc', `${d.location.warehouse_name} · ${d.location.code}`);
		if (r.warnings[0]) q.set('warn', r.warnings[0]);
		redirect(303, `/slaughter/${encodeURIComponent(batchId)}?${q.toString()}`);
	}
};

