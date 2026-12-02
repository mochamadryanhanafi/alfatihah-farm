import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadDetail, requireView } from '#lib/sales-docs/load';
import { sampleReceipt } from '#lib/sales-docs/sample';
import type { ReceiptDetail } from '#lib/sales-docs/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'payment.view');
	const { item, sample } = await loadDetail<ReceiptDetail>(event, {
		path: `/v1/receipts/${encodeURIComponent(event.params.id)}`,
		noun: 'Kwitansi',
		sample: () => sampleReceipt(permissions, event.params.id)
	});
	return { receipt: item, sample, money: can(permissions, 'finance.view') };
};
