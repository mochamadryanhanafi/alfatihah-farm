import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { lookup, post, printLabelAction, rawValues, str, validationFail } from '#lib/gudang/actions.server';
import { jakartaToday, validateAdjust, validateMove } from '#lib/gudang/forms';
import { loadDetail, requirePermission } from '#lib/gudang/load.server';
import { sampleStockDetail } from '#lib/gudang/sample';
import type { ProductStockDetail } from '#lib/gudang/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent, url } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'inventory.view');

	const { item, sample } = await loadDetail<ProductStockDetail>(event, `/v1/product-stocks/${encodeURIComponent(params.id)}`, {}, () =>
		sampleStockDetail(permissions, params.id)
	);
	// Lokasi tujuan hanya dimuat bila aksi pindah/tempatkan diizinkan server; lokasi sekarang tidak ditampilkan (kontrak §5.20).
	const canMove = item.allowed_actions.includes('move') || item.allowed_actions.includes('place');
	const locations = canMove
		? await lookup(event, '/v1/lookups/storage-locations', { ...(item.location ? { exclude_location_id: item.location.id } : {}) })
		: [];
	return {
		stock: item,
		sample,
		locations,
		today: jakartaToday(),
		canLabel: can(permissions, 'label.print'),
		links: { carcass: can(permissions, 'carcass.view'), slaughter: can(permissions, 'slaughter.view') },
		flash: url.searchParams.get('flash') ?? '',
		warn: url.searchParams.get('warn') ?? '',
		proc: { input: url.searchParams.get('in') ?? '', output: url.searchParams.get('out') ?? '', yield: url.searchParams.get('y') ?? '' }
	};
};

const base = (id: string) => `/v1/product-stocks/${encodeURIComponent(id)}`;

export const actions: Actions = {
	/** Pindah Lokasi / Tempatkan (POST …/move): seluruh stok berpindah. */
	move: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, ['to_location_id', 'note', 'to_label']);
		const errors = validateMove(values as { to_location_id: string; note: string });
		if (Object.keys(errors).length) return validationFail(errors, values);
		const body: Record<string, unknown> = { to_location_id: values.to_location_id };
		if (values.note.trim()) body.note = values.note.trim();
		const r = await post<ProductStockDetail>(event, `${base(event.params.id)}/move`, body, str(fd, 'idem'), values, ['to_location_id', 'note']);
		if (!r.ok) return r.failure;
		const l = r.res.data.location;
		// TODO(design): teks sukses pindah lokasi belum ada di spesifikasi.
		return { flash: `Stok dipindahkan${l ? ` ke ${l.warehouse_name} · ${l.code}` : ''}.`, warnings: r.warnings };
	},

	/** Penyesuaian Stok (POST …/adjust): arah, selisih jumlah/berat, tanggal, alasan wajib. */
	adjust: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, ['direction', 'qty_delta', 'weight_kg', 'date', 'reason']);
		const { errors, qty, grams } = validateAdjust(values as never, jakartaToday());
		if (Object.keys(errors).length) return validationFail(errors, values);
		const r = await post<ProductStockDetail>(
			event,
			`${base(event.params.id)}/adjust`,
			{ direction: values.direction, qty_delta: qty, weight_delta_g: grams, date: values.date, reason: values.reason.trim() },
			str(fd, 'idem'),
			values,
			['direction', 'qty_delta', 'weight_delta_g', 'date', 'reason']
		);
		if (!r.ok) return r.failure;
		return { flash: 'Penyesuaian dicatat di kartu stok dan audit trail.', warnings: r.warnings };
	},

	/** Cetak Label QR LOT (POST /v1/labels, kind product_lot). */
	print: (event) => printLabelAction(event, 'product_lot')
};
