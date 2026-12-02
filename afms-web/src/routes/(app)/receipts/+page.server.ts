import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadList, requireView } from '#lib/sales-docs/load';
import { sampleReceipts } from '#lib/sales-docs/sample';
import type { ReceiptRow, ReceiptSummary } from '#lib/sales-docs/types';

// Query yang diteruskan ke GET /v1/receipts (05-penjualan.md §5.5).
const ALLOWED = ['cursor', 'q', 'from', 'to', 'status', 'sort'] as const;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'payment.view');

	const list = await loadList<ReceiptRow, ReceiptSummary>(event, {
		path: '/v1/receipts',
		allowed: ALLOWED,
		sample: (q) => sampleReceipts(permissions, q)
	});
	return { ...list, money: can(permissions, 'finance.view') };
};
