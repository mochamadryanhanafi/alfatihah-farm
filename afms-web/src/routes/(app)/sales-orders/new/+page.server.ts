import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { forbid } from '#lib/penjualan/load.server';
import { jakartaToday } from '#lib/penjualan/period';
import { saveSalesOrder } from '#lib/penjualan/so/form.server';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	if (!can(permissions, 'sales.manage')) forbid();

	// Dari tombol "Buat Sales Order" di Detail Customer: customer terpilih lebih dulu (GET /v1/customers/{id}).
	let customer: { id: string; label: string } | null = null;
	const cid = event.url.searchParams.get('customer_id');
	if (cid && /^[0-9a-f-]{36}$/i.test(cid)) {
		const r = await api<{ id: string; name: string; is_active: boolean }>(event, `/v1/customers/${encodeURIComponent(cid)}`);
		if (r.ok && r.data.is_active) customer = { id: r.data.id, label: r.data.name };
	}
	return { mode: 'create' as const, today: jakartaToday(), canMoney: can(permissions, 'finance.view'), customer, idem: crypto.randomUUID() };
};

export const actions: Actions = {
	save: (event) => saveSalesOrder(event, 'create')
};
