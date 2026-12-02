import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { currentUserId } from '#lib/kandang/actions.server';
import { failStatus, jakartaToday, mapApiFail } from '#lib/kandang/formkit';
import { loadLookup, requirePermission } from '#lib/kandang/load.server';
import { emptyPurchase, isPurchaseField, purchaseBody, purchaseFieldRename, readPurchase, sentRowIndexes, validatePurchase } from '#lib/kandang/stockforms';
import type { StockPurchase } from '#lib/kandang/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'master.manage');
	const [items, suppliers, pens] = await Promise.all([
		loadLookup(event, 'stock-items', {}, () => []),
		loadLookup(event, 'suppliers', {}, () => []),
		loadLookup(event, 'pens', {}, () => [])
	]);
	return { values: emptyPurchase(jakartaToday()), items, suppliers, pens, today: jakartaToday(), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = readPurchase(fd);

		// Validasi saat simpan: semua galat sekaligus (pesan persis kontrak 03 §5.5.2).
		const errors = validatePurchase(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		const uid = await currentUserId(event);
		if (!uid) return fail(401, { values, errors: {}, banner: 'Sesi tidak dapat dipastikan. Muat ulang halaman lalu coba lagi.', extra: [] as string[] }); // TODO(design)

		const r = await api<StockPurchase>(event, '/v1/stock-purchases', {
			method: 'POST',
			body: purchaseBody(values, uid),
			idempotencyKey: String(fd.get('idem') ?? '') || undefined
		});
		if (!r.ok) {
			const m = mapApiFail(r.error, isPurchaseField, purchaseFieldRename(sentRowIndexes(values.rows)));
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra });
		}
		const first = r.data.items[0];
		const q = new URLSearchParams({ posted: first?.item.name ?? '', ...(first ? { qty: `${first.qty} ${first.unit}` } : {}), ...(r.data.cost ? { cost: r.data.cost.number, ...(r.data.cost.amount !== undefined ? { amt: String(r.data.cost.amount) } : {}) } : {}) });
		redirect(303, `/feed/purchases?${q}`);
	}
};
