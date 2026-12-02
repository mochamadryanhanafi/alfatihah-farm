import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { forbid, loadDetail } from '#lib/penjualan/load.server';
import { saveSalesOrder } from '#lib/penjualan/so/form.server';
import type { SalesOrderDetail } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const { permissions } = await event.parent();
	if (!can(permissions, 'sales.manage')) forbid();
	const d = await loadDetail<SalesOrderDetail>(event, { permission: 'sales.view', path: `/v1/sales-orders/${encodeURIComponent(id)}`, sample: () => null });
	const o = d.data;
	return {
		mode: 'edit' as const,
		order: o,
		// Hanya draft yang dapat diubah (kontrak §5.2 PATCH); selain itu halaman menampilkan pesan, bukan formulir.
		editable: o.status === 'draft' && (o.allowed_actions.length === 0 || o.allowed_actions.includes('edit')),
		canMoney: can(permissions, 'finance.view'),
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	save: (event) => saveSalesOrder(event, 'edit')
};
