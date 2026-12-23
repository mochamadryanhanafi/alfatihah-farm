import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runReasonPost } from '#lib/penjualan/actions.server';
import { loadDetail, requireView } from '#lib/sales-docs/load';
import { samplePayment } from '#lib/sales-docs/sample';
import type { PaymentDetail } from '#lib/sales-docs/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'payment.view');
	const { item, sample } = await loadDetail<PaymentDetail>(event, {
		path: `/v1/payments/${encodeURIComponent(event.params.id)}`,
		noun: 'Pembayaran',
		sample: () => samplePayment(permissions, event.params.id)
	});
	return {
		payment: item,
		sample,
		money: can(permissions, 'finance.view'),
		justSaved: event.url.searchParams.get('saved') === '1',
		// GET detail belum memuat `void` di allowed_actions → digate izin payment.void + status dokumen (halaman).
		canVoid: can(permissions, 'payment.void')
	};
};

// Void pembayaran (07 §6.13.5): invoice/kwitansi dihitung ulang server; detail pembayaran tak punya `version`.
export const actions: Actions = {
	void: (e) => runReasonPost(e, `/v1/payments/${encodeURIComponent(e.params.id)}/void`, 'Pembayaran dibatalkan. Status invoice dihitung ulang dan kwitansi pembayaran ini ikut dibatalkan.')
};
