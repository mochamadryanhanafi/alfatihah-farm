import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadCustomerOptions, loadList, requireView } from '#lib/sales-docs/load';
import { samplePayments } from '#lib/sales-docs/sample';
import type { PaymentRow, PaymentSummary } from '#lib/sales-docs/types';

// Query yang diteruskan ke GET /v1/payments (05-penjualan.md §5.7).
const ALLOWED = ['cursor', 'q', 'from', 'to', 'method', 'status', 'customer_id', 'sort'] as const;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'payment.view');

	const list = await loadList<PaymentRow, PaymentSummary>(event, {
		path: '/v1/payments',
		allowed: ALLOWED,
		sample: (q) => samplePayments(permissions, q)
	});
	const customers = await loadCustomerOptions(event, list.sample);
	return { ...list, customers, money: can(permissions, 'finance.view'), canCreate: can(permissions, 'payment.manage') };
};
