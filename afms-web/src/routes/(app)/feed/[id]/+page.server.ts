import type { Actions, PageServerLoad } from './$types';
import { currentUserId, invalid, runAction } from '#lib/kandang/actions.server';
import { jakartaToday, pick, validateReason } from '#lib/kandang/formkit';
import { readPeriod } from '#lib/kandang/helpers';
import { loadDetail, loadList, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { sampleStockDaily, sampleStockItem, sampleStockMovements } from '#lib/kandang/sample';
import { ADJUST_FIELDS, USAGE_FIELDS, adjustBody, usageBody, validateAdjust, validateUsage } from '#lib/kandang/stockforms';
import type { StockDailyRow, StockDailySummary, StockItem, StockMovement } from '#lib/kandang/types';
import { qty } from '#lib/kandang/helpers';

export const load: PageServerLoad = async (event) => {
	const { params, url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'feed.view');

	const id = encodeURIComponent(params.id);
	const period = readPeriod(url, 'this_week');
	const dcursor = url.searchParams.get('dcursor') ?? '';
	const mcursor = url.searchParams.get('mcursor') ?? '';

	const item = await loadDetail<StockItem>(event, `/v1/stock-items/${id}`, () => sampleStockItem(permissions, params.id), 'Item tidak ditemukan.');

	const dq = { ...period.query, limit: '31', ...(dcursor ? { cursor: dcursor } : {}) };
	const mq = { ...period.query, limit: '20', ...(mcursor ? { cursor: mcursor } : {}) };
	const canUsage = Boolean(item.item.allowed_actions?.includes('record_usage'));
	const [daily, movements, pens] = await Promise.all([
		loadList<StockDailyRow, StockDailySummary>(event, `/v1/stock-items/${id}/daily`, dq, () => sampleStockDaily(permissions, params.id)),
		loadList<StockMovement, never>(event, `/v1/stock-items/${id}/movements`, mq, () => sampleStockMovements(permissions, params.id, mq)),
		canUsage ? loadLookup(event, 'pens', {}, () => []) : Promise.resolve([])
	]);

	return {
		item: item.item,
		daily: { rows: daily.rows, page: daily.page, summary: daily.summary, error: daily.loadError },
		movements: { rows: movements.rows, page: movements.page, error: movements.loadError },
		period: { key: period.key, from: period.from, to: period.to, invalid: period.invalid },
		sample: item.sample || daily.sample || movements.sample,
		pens,
		saved: ['created', 'updated'].includes(url.searchParams.get('saved') ?? '') ? url.searchParams.get('saved') : null,
		today: jakartaToday()
	};
};

const itemPath = (id: string, tail: string) => `/v1/stock-items/${encodeURIComponent(id)}/${tail}`;

export const actions: Actions = {
	/** Penyesuaian stok (AFMS-306): sistem vs fisik. `system_qty` = stok sistem yang dilihat pengguna (penjaga konkurensi, 409 bila berubah). */
	adjust: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, ADJUST_FIELDS);
		const errors = validateAdjust(v);
		if (Object.keys(errors).length) return invalid('adjust', v, errors);
		const systemQty = String(fd.get('system_qty') ?? '');
		return runAction<{ item: { name: string; unit: string }; before_qty: string; after_qty: string }>(event, {
			action: 'adjust',
			path: itemPath(event.params.id, 'adjustments'),
			body: adjustBody(v, systemQty),
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known: (f) => (ADJUST_FIELDS as readonly string[]).includes(f),
			// TODO(design): teks sukses penyesuaian belum ada di DESIGN.md/kontrak.
			ok: (d) => `Stok ${d.item.name} disesuaikan: ${qty(d.before_qty)} → ${qty(d.after_qty)} ${d.item.unit}.`
		});
	},

	/** Catat pemakaian item non-pakan (AFMS-307). Petugas = pengguna yang masuk. */
	usage: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, USAGE_FIELDS);
		const errors = validateUsage(v);
		if (Object.keys(errors).length) return invalid('usage', v, errors);
		const uid = await currentUserId(event);
		if (!uid) return invalid('usage', v, {});
		return runAction<{ item: { name: string; unit: string }; qty: string }>(event, {
			action: 'usage',
			path: itemPath(event.params.id, 'usages'),
			body: usageBody(v, uid),
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known: (f) => (USAGE_FIELDS as readonly string[]).includes(f),
			ok: (d) => `Pemakaian ${d.item.name} ${qty(d.qty)} ${d.item.unit} dicatat.` // TODO(design): teks sukses
		});
	},

	/** Hapus transaksi stok (AFMS-302) dengan alasan wajib. Pembelian butuh master.manage (server menegakkan). */
	deleteMovement: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, ['movement_id', 'reason']);
		const e = validateReason(v.reason);
		if (e) return invalid('deleteMovement', v, { reason: e });
		if (!v.movement_id) return invalid('deleteMovement', v, { movement_id: 'Transaksi tidak ditemukan.' });
		return runAction<{ item_state: unknown }>(event, {
			action: 'deleteMovement',
			path: itemPath(event.params.id, 'delete-movement'),
			body: { movement_id: v.movement_id, reason: v.reason.trim() },
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known: (f) => f === 'reason' || f === 'movement_id',
			ok: () => 'Transaksi dihapus.' // TODO(design): teks sukses hapus transaksi
		});
	}
};

