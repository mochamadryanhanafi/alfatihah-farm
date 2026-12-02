import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadCustomerOptions, loadList, requireView } from '#lib/sales-docs/load';
import { sampleInvoices } from '#lib/sales-docs/sample';
import type { InvoiceRow, InvoiceSummary } from '#lib/sales-docs/types';

// Query yang diteruskan ke GET /v1/invoices (05-penjualan.md §5.4).
const ALLOWED = ['cursor', 'q', 'from', 'to', 'status', 'customer_id', 'has_outstanding', 'sort'] as const;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'invoice.view');

	const list = await loadList<InvoiceRow, InvoiceSummary>(event, {
		path: '/v1/invoices',
		allowed: ALLOWED,
		sample: (q) => sampleInvoices(permissions, q)
	});
	const customers = await loadCustomerOptions(event, list.sample);
	return { ...list, customers, money: can(permissions, 'finance.view') };
};
