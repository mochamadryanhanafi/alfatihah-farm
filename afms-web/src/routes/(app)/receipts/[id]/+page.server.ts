import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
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
	// Tombol Buat Surat Jalan: server yang menentukan lewat prefill (invoice batal / sudah punya surat jalan → galat; jasa saja → tanpa item).
	let canDeliver = false;
	if (!sample && item.invoice.id && item.status !== 'cancelled' && can(permissions, 'sales.manage')) {
		const r = await api<{ items: unknown[] }>(event, '/v1/delivery-notes/prefill', { query: { invoice_id: item.invoice.id } });
		canDeliver = r.ok && r.data.items.length > 0;
	}
	return { receipt: item, sample, canDeliver, money: can(permissions, 'finance.view') };
};
