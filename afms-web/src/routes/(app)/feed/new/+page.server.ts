import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { isItemField, itemCreateBody, readItem, validateItem, type ItemValues } from '#lib/kandang/createforms';
import { failStatus, mapApiFail } from '#lib/kandang/formkit';
import { loadLookup, requirePermission } from '#lib/kandang/load.server';
import type { StockItem } from '#lib/kandang/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'master.manage');
	const [categories, suppliers] = await Promise.all([loadLookup(event, 'stock-categories', {}, () => []), loadLookup(event, 'suppliers', {}, () => [])]);
	const values: ItemValues = { name: '', category_id: '', unit: 'kg', package_unit: '', package_size_qty: '', default_supplier_id: '', min_qty: '0', last_price: '', status: 'active' };
	// 💰 Harga terakhir hanya untuk peran yang menerima field uang modul ini (kontrak 03 §5.4.1: finance.view atau master.view).
	return { values, categories, suppliers, showPrice: can(permissions, 'finance.view') || can(permissions, 'master.view'), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load sudah menolak akun tanpa master.manage.
		const fd = await event.request.formData();
		const values = readItem(fd);
		const errors = validateItem(values, 'create');
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		const r = await api<StockItem>(event, '/v1/stock-items', { method: 'POST', body: itemCreateBody(values), idempotencyKey: String(fd.get('idem') ?? '') || undefined });
		if (!r.ok) {
			const m = mapApiFail(r.error, isItemField);
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra });
		}
		redirect(303, `/feed/${encodeURIComponent(r.data.id)}?saved=created`);
	}
};
