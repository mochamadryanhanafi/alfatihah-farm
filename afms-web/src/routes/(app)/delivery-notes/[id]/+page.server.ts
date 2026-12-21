import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runPostWarn } from '#lib/dokumen/actions.server';
import { runReasonPost } from '#lib/penjualan/actions.server';
import { loadDetail } from '#lib/penjualan/load.server';
import { sampleDeliveryNote } from '#lib/penjualan/sample';
import type { DeliveryNoteDetail } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const d = await loadDetail<DeliveryNoteDetail>(event, {
		permission: 'sales.view',
		path: `/v1/delivery-notes/${encodeURIComponent(id)}`,
		sample: (perms) => sampleDeliveryNote(id, perms)
	});
	// GET detail belum memuat `void` di allowed_actions → digate izin sales.void + status dokumen (halaman).
	return { note: d.data, sample: d.sample, canShip: can(d.permissions, 'shipment.manage'), canVoid: can(d.permissions, 'sales.void') };
};

// Aksi tulis di kontrak: dialog `Tandai berangkat?` (05 §5.6) dan Void Surat Jalan (07 §6.13.6).
export const actions: Actions = {
	depart: (e) => runPostWarn(e, `/v1/delivery-notes/${encodeURIComponent(e.params.id)}/depart`, {}, 'Pengiriman ditandai berangkat.'),
	void: (e) => runReasonPost(e, `/v1/delivery-notes/${encodeURIComponent(e.params.id)}/void`, 'Surat jalan dibatalkan.')
};
