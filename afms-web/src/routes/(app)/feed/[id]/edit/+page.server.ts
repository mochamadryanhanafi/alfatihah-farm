import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { isItemField, itemPatchBody, readItem, validateItem, type ItemValues } from '#lib/kandang/createforms';
import { failStatus, mapApiFail } from '#lib/kandang/formkit';
import { FORBIDDEN_MSG, loadLookup, requirePermission } from '#lib/kandang/load.server';
import type { StockItem } from '#lib/kandang/types';
import { api } from '#lib/server/api';

const toValues = (it: StockItem): ItemValues => ({
	name: it.name,
	category_id: it.category.id,
	unit: it.unit,
	package_unit: it.package_unit ?? '',
	package_size_qty: it.package_size_qty ?? '',
	default_supplier_id: it.default_supplier?.id ?? '',
	min_qty: it.min_qty,
	last_price: '',
	status: it.status
});

const path = (id: string) => `/v1/stock-items/${encodeURIComponent(id)}`;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'master.manage');
	const r = await api<StockItem>(event, path(event.params.id));
	if (!r.ok) {
		if (r.error.status === 404) error(404, 'Item tidak ditemukan.', { code: 'not_found' });
		if (r.error.status === 403) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
		error(r.error.status || 503, r.error.message, { code: r.error.code });
	}
	// Rute Ubah hanya bila server mengizinkan (`allowed_actions` memuat `edit`).
	if (!r.data.allowed_actions?.includes('edit')) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
	const [categories, suppliers] = await Promise.all([loadLookup(event, 'stock-categories', {}, () => []), loadLookup(event, 'suppliers', {}, () => [])]);
	return {
		item: r.data,
		values: toValues(r.data),
		categories,
		suppliers,
		lockedPrice: r.data.last_price === undefined ? undefined : r.data.last_price === null ? '—' : String(r.data.last_price),
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = readItem(fd);
		const version = Number(fd.get('version'));
		const errors = validateItem(values, 'edit');
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });
		if (!Number.isInteger(version)) return fail(422, { values, errors: {}, banner: 'Versi item tidak dikenali. Muat ulang halaman lalu coba lagi.', extra: [] as string[], reload: true }); // TODO(design)

		// Hanya field yang berubah yang dikirim (kontrak §5.4.4). Pembanding = keadaan item saat ini di server.
		const cur = await api<StockItem>(event, path(event.params.id));
		if (!cur.ok) return fail(failStatus(cur.error), { values, errors: {}, banner: cur.error.message, extra: [] as string[] });
		const body = itemPatchBody(values, toValues(cur.data), version);

		const r = await api<StockItem>(event, path(event.params.id), { method: 'PATCH', body });
		if (!r.ok) {
			const m = mapApiFail(r.error, isItemField);
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra, reload: r.error.status === 409 && r.error.code === 'stale_version' });
		}
		redirect(303, `/feed/${encodeURIComponent(event.params.id)}?saved=updated`);
	}
};
