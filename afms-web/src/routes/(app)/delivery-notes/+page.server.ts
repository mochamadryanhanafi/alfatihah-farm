import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadCustomerOptions, loadList } from '#lib/penjualan/load.server';
import { sampleDeliveryNotes } from '#lib/penjualan/sample';
import type { DeliveryNote } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const result = await loadList<DeliveryNote, never>(event, {
		permission: 'sales.view',
		path: '/v1/delivery-notes',
		allowed: ['cursor', 'q', 'period', 'from', 'to', 'type', 'status', 'customer_id'],
		sample: (perms, q, today) => sampleDeliveryNotes(perms, q, today)
	});
	const customers = await loadCustomerOptions(event, result.permissions);
	return { ...result, customers, canCreate: can(result.permissions, 'sales.manage') };
};
