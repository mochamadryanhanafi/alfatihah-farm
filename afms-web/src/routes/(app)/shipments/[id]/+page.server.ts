import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runPostWarn } from '#lib/dokumen/actions.server';
import { runReasonPost } from '#lib/penjualan/actions.server';
import { loadDetail, runPost } from '#lib/penjualan/load.server';
import { buildReceiveBody } from '#lib/penjualan/receive';
import { sampleShipment } from '#lib/penjualan/sample';
import type { ShipmentDetail } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const d = await loadDetail<ShipmentDetail>(event, {
		permission: 'shipment.view',
		path: `/v1/shipments/${encodeURIComponent(id)}`,
		sample: (perms) => sampleShipment(id, perms)
	});
	return {
		shipment: d.data,
		sample: d.sample,
		canManage: can(d.permissions, 'shipment.manage'),
		// GET detail belum memuat `cancel` di allowed_actions → digate izin shipment.void + status dokumen (halaman).
		canCancel: can(d.permissions, 'shipment.void'),
		// Header dan item milik surat jalan; diubah dari halaman surat jalannya (07 §6.13.6).
		canEditNote: can(d.permissions, 'sales.manage') && can(d.permissions, 'sales.view') && ['not_departed', 'in_transit', 'received'].includes(d.data.status),
		openReceive: event.url.searchParams.get('terima') === '1'
	};
};

const base = (id: string) => `/v1/shipments/${encodeURIComponent(id)}`;

// Aksi pengiriman di kontrak: depart · receive · complete (hasil selalu dimuat ulang dari server).
// Batalkan Pengiriman: 07 §6.13.6 (alasan wajib; pemulihan stok/ternak oleh server).
export const actions: Actions = {
	depart: (e) => runPostWarn(e, `${base(e.params.id)}/depart`, {}, 'Pengiriman ditandai berangkat.'),
	cancel: (e) => runReasonPost(e, `${base(e.params.id)}/cancel`, 'Pengiriman dibatalkan.'),
	complete: (e) => runPost(e, `${base(e.params.id)}/complete`, {}, 'Pengiriman diselesaikan.'),
	receive: async (e) => {
		const fd = await e.request.formData();
		const f: Record<string, string> = {};
		for (const [k, v] of fd.entries()) if (typeof v === 'string' && !(k in f)) f[k] = v;
		const built = buildReceiveBody(f, fd.getAll('item_id').map(String));
		if (!built.ok) return fail(422, { ok: false, message: 'Periksa kembali isian yang ditandai.', fields: built.errors });
		// Selisih tidak memblokir: server membuat dokumen SELISIH + notifikasi dan mengirim peringatan `shipment_variance` (05 §5.8).
		return runPostWarn(e, `${base(e.params.id)}/receive`, built.body, 'Penerimaan dicatat. Pengiriman berstatus Diterima Customer.');
	}
};
