import { error } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { invalid, runAction } from '#lib/kandang/actions.server';
import { jakartaToday, pick, validateReason } from '#lib/kandang/formkit';
import { readPeriod } from '#lib/kandang/helpers';
import { FORBIDDEN_MSG, loadLookup, requirePermission } from '#lib/kandang/load.server';
import { validateMarkPaid } from '#lib/kandang/stockforms';
import type { PurchasesSummary, StockPurchase } from '#lib/kandang/types';
import { api } from '#lib/server/api';
import { activeFilterCount, pickQuery } from '#lib/server/list';

// Daftar Pembelian (AFMS-304): seluruh sumber daya pembelian hanya untuk pemegang master.view (ABK = 403).
export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'master.view');

	const period = readPeriod(url, 'this_month');
	const filterOnly = pickQuery(url, ['status', 'supplier_id', 'item_id', 'pen_id']);
	const query = { ...pickQuery(url, ['cursor']), ...filterOnly, ...period.query };

	const [list, suppliers] = await Promise.all([api<StockPurchase[]>(event, '/v1/stock-purchases', { query }), loadLookup(event, 'suppliers', {}, () => [])]);
	if (!list.ok && list.error.status === 403) error(403, FORBIDDEN_MSG, { code: 'forbidden' });

	return {
		rows: list.ok ? list.data : [],
		page: list.ok ? ((list.page ?? {}) as { next_cursor?: string | null; has_more?: boolean; total?: number }) : {},
		summary: list.ok ? ((list.summary ?? null) as PurchasesSummary | null) : null,
		loadError: list.ok ? null : list.error.message,
		suppliers,
		period: { key: period.key, from: period.from, to: period.to, invalid: period.invalid },
		filters: filterOnly,
		filtered: Object.keys(filterOnly).length > 0,
		activeCount: activeFilterCount(filterOnly),
		canManage: can(permissions, 'master.manage'),
		// Banner sukses setelah Simpan Pembelian (disusun dari parameter redirect; data saja, bukan HTML).
		posted: url.searchParams.has('posted')
			? { item: url.searchParams.get('posted') ?? '', qty: url.searchParams.get('qty') ?? '', cost: url.searchParams.get('cost') ?? '', amount: Number(url.searchParams.get('amt')) || null }
			: null,
		today: jakartaToday()
	};
};

const known = (f: string) => f === 'reason' || f === 'paid_date';

export const actions: Actions = {
	/** Tandai sudah dibayar (dialog "Tandai sudah dibayar?"). `paid_date` kosong = hari ini (server). */
	markPaid: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, ['purchase_id', 'paid_date', 'label']);
		const errors = validateMarkPaid(v.paid_date);
		if (!v.purchase_id) errors.purchase_id = 'Pembelian tidak ditemukan.'; // TODO(design)
		if (Object.keys(errors).length) return invalid('markPaid', v, errors);
		return runAction<StockPurchase>(event, {
			action: 'markPaid',
			path: `/v1/stock-purchases/${encodeURIComponent(v.purchase_id)}/mark-paid`,
			body: v.paid_date.trim() ? { paid_date: v.paid_date.trim() } : {},
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known,
			ok: () => `Pembelian ${v.label || ''} ditandai sudah dibayar.`.replace('  ', ' ')
		});
	},

	/** Hapus pembelian (soft delete; stok dikurangi, Pengeluaran sistem dibatalkan). Alasan wajib. */
	remove: async (event) => {
		const fd = await event.request.formData();
		const v = pick(fd, ['purchase_id', 'reason', 'label']);
		const errors: Record<string, string> = {};
		const re = validateReason(v.reason);
		if (re) errors.reason = re;
		if (!v.purchase_id) errors.purchase_id = 'Pembelian tidak ditemukan.'; // TODO(design)
		if (Object.keys(errors).length) return invalid('remove', v, errors);
		return runAction<undefined>(event, {
			action: 'remove',
			path: `/v1/stock-purchases/${encodeURIComponent(v.purchase_id)}/delete`,
			body: { reason: v.reason.trim() },
			values: v,
			idem: String(fd.get('idem') ?? ''),
			known,
			ok: () => `Pembelian ${v.label || ''} dihapus.`.replace('  ', ' ') // TODO(design): teks sukses hapus pembelian
		});
	}
};
