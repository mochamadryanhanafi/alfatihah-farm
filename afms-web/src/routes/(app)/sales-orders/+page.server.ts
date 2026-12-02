import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadCustomerOptions, loadList } from '#lib/penjualan/load.server';
import { sampleSalesOrders } from '#lib/penjualan/sample';
import type { SalesOrder, SalesOrderSummary } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const result = await loadList<SalesOrder, SalesOrderSummary>(event, {
		permission: 'sales.view',
		path: '/v1/sales-orders',
		allowed: ['cursor', 'q', 'period', 'from', 'to', 'status', 'customer_id', 'sale_type'],
		sample: (perms, q, today) => sampleSalesOrders(perms, q, today)
	});
	const customers = await loadCustomerOptions(event, result.permissions);
	return { ...result, customers, canSeeMoney: can(result.permissions, 'finance.view'), canManage: can(result.permissions, 'sales.manage') && !result.sample };
};
