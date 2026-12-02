import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { firstHref, nextHref, pickQuery } from '#lib/server/list';
import { loadList, requirePermission } from '#lib/gudang/load.server';
import { sampleStocks } from '#lib/gudang/sample';
import type { ProductStock, ProductStockSummary } from '#lib/gudang/types';

const CONDITIONS = ['in_stock', 'near_expiry', 'expired', 'out_of_stock', 'all'];
const SORTS = ['fefo', 'fifo', 'newest'];

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'inventory.view');

	// Kontrak 04 §5.14: condition (bawaan in_stock), sort (bawaan fefo), q, cursor. Nilai asing dibuang (daftar putih).
	const picked = pickQuery(url, ['condition', 'sort', 'q', 'cursor']);
	const condition = CONDITIONS.includes(picked.condition) ? picked.condition : 'in_stock';
	const sort = SORTS.includes(picked.sort) ? picked.sort : 'fefo';
	const query: Record<string, string> = { condition, sort };
	if (picked.q) query.q = picked.q;
	if (picked.cursor) query.cursor = picked.cursor;

	const list = await loadList<ProductStock, ProductStockSummary>(event, '/v1/product-stocks', query, () =>
		sampleStocks({ condition, sort, q: query.q, cursor: query.cursor })
	);

	return {
		...list,
		// Penerimaan Manual: hanya pemegang inventory.manage (kontrak 04 §5.13).
		canManage: can(permissions, 'inventory.manage'),
		condition,
		sort,
		q: query.q ?? '',
		// "Belum ada data" = kondisi bawaan tanpa pencarian; selain itu kosong karena saringan (kontrak §5.14).
		filtered: Boolean(query.q) || condition !== 'in_stock',
		nextHref: list.page.next_cursor ? nextHref(url, list.page.next_cursor) : undefined,
		firstHref: query.cursor ? firstHref(url) : undefined
	};
};
