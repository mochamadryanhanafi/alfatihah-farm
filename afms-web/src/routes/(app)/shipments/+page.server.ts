import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { loadCustomerOptions, loadList, runPost } from '#lib/penjualan/load.server';
import { sampleShipments } from '#lib/penjualan/sample';
import type { Shipment, ShipmentSummary } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const result = await loadList<Shipment, ShipmentSummary>(event, {
		permission: 'shipment.view',
		path: '/v1/shipments',
		allowed: ['cursor', 'q', 'period', 'from', 'to', 'status', 'customer_id'],
		sample: (perms, q, today) => sampleShipments(perms, q, today)
	});
	const customers = await loadCustomerOptions(event, result.permissions);
	return { ...result, customers };
};

async function idOf(e: Parameters<NonNullable<Actions['depart']>>[0]): Promise<string | null> {
	const id = String((await e.request.formData()).get('id') ?? '');
	return /^[0-9a-zA-Z-]{8,64}$/.test(id) ? id : null;
}

// Aksi di baris: Berangkat dan Selesai (body kosong). Konfirmasi Diterima dilakukan di halaman detail (butuh isian).
export const actions: Actions = {
	depart: async (e) => {
		const id = await idOf(e);
		if (!id) return fail(400, { ok: false, message: 'Pengiriman tidak dikenali.' });
		return runPost(e, `/v1/shipments/${id}/depart`, {}, 'Pengiriman ditandai berangkat.');
	},
	complete: async (e) => {
		const id = await idOf(e);
		if (!id) return fail(400, { ok: false, message: 'Pengiriman tidak dikenali.' });
		return runPost(e, `/v1/shipments/${id}/complete`, {}, 'Pengiriman diselesaikan.');
	}
};
