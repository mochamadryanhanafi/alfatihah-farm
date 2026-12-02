import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { customerFromDetail } from '#lib/penjualan/so/customer-form';
import { saveCustomer } from '#lib/penjualan/so/customer.server';
import { forbid, loadDetail } from '#lib/penjualan/load.server';
import type { CustomerDetail } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'customer.manage')) forbid();
	const d = await loadDetail<CustomerDetail>(event, { permission: 'customer.view', path: `/v1/customers/${encodeURIComponent(event.params.id)}`, sample: () => null });
	return { id: event.params.id, name: d.data.name, values: customerFromDetail(d.data), version: d.data.version };
};

export const actions: Actions = {
	default: (event) => saveCustomer(event, 'edit')
};
