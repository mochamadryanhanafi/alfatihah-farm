import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { lookup, post, rawValues, requireManage, str, validationFail } from '#lib/gudang/actions.server';
import { jakartaToday, parseKgToGrams, parseQty, parseRupiah, validateManual } from '#lib/gudang/forms';
import type { ProductStockDetail } from '#lib/gudang/types';

// AFMS-410 Penerimaan Manual (kontrak 04 §5.13). Hanya pemegang inventory.manage.
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireManage(permissions, 'inventory.manage');
	const [productTypes, locations] = await Promise.all([lookup(event, '/v1/lookups/product-types'), lookup(event, '/v1/lookups/storage-locations')]);
	return { productTypes, locations, today: jakartaToday(), idem: crypto.randomUUID() };
};

const KEYS = ['product_type_id', 'qty', 'weight_kg', 'received_on', 'expires_on', 'location_id', 'cost_per_kg', 'note'] as const;

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, KEYS);
		const errors = validateManual(values as Record<(typeof KEYS)[number], string>, jakartaToday());
		if (Object.keys(errors).length) return validationFail(errors, values);

		const body: Record<string, unknown> = {
			product_type_id: values.product_type_id,
			qty: parseQty(values.qty),
			weight_g: parseKgToGrams(values.weight_kg),
			received_on: values.received_on,
			expires_on: values.expires_on.trim() || null,
			location_id: values.location_id.trim() || null
		};
		// 💰 HPP: hanya bila diisi (pemegang inventory.manage boleh mengirimnya).
		if (values.cost_per_kg.trim()) body.cost_per_kg_price = parseRupiah(values.cost_per_kg);
		if (values.note.trim()) body.note = values.note.trim();

		const r = await post<ProductStockDetail>(event, '/v1/cold-storage-receipts/manual', body, str(fd, 'idem'), values, [
			'product_type_id',
			'qty',
			'weight_g',
			'received_on',
			'expires_on',
			'location_id',
			'cost_per_kg_price',
			'note'
		]);
		if (!r.ok) return r.failure;
		const q = new URLSearchParams({ flash: 'received' });
		if (r.warnings[0]) q.set('warn', r.warnings[0]);
		redirect(303, `/lots/${encodeURIComponent(r.res.data.id)}?${q.toString()}`);
	}
};
