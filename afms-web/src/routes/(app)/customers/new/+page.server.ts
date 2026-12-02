import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { emptyCustomer } from '#lib/penjualan/so/customer-form';
import { saveCustomer } from '#lib/penjualan/so/customer.server';
import { forbid } from '#lib/penjualan/load.server';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'customer.manage')) forbid();
	return { values: emptyCustomer(), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: (event) => saveCustomer(event, 'create')
};
