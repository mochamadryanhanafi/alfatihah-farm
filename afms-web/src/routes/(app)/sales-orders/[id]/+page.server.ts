import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runDelete, runPut, runReasonPost, parseVersion } from '#lib/penjualan/actions.server';
import { buildChillerBody, type ChillerDetails } from '#lib/penjualan/chiller';
import { loadDetail, runPost } from '#lib/penjualan/load.server';
import { sampleSalesOrder } from '#lib/penjualan/sample';
import type { SalesOrderDetail } from '#lib/penjualan/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const d = await loadDetail<SalesOrderDetail>(event, {
		permission: 'sales.view',
		path: `/v1/sales-orders/${encodeURIComponent(id)}`,
		sample: (perms) => sampleSalesOrder(id, perms)
	});

	// Lampiran Chiller (GET …/chiller-details): kegagalan memuat tidak menjatuhkan halaman. api() hanya membuka `data`
	// (bukan `allowed_actions` di badan respons), jadi tombol ubah digate dengan aturan yang sama dengan server:
	// izin sales.manage dan status SO draft/proposed/processing (07 §6.13.4).
	let chiller: ChillerDetails | null = null;
	let chillerError: string | null = null;
	if (!d.sample) {
		const r = await api<ChillerDetails | null>(event, `/v1/sales-orders/${encodeURIComponent(id)}/chiller-details`);
		if (r.ok) chiller = r.data;
		else chillerError = r.error.message;
	}

	return {
		order: d.data,
		sample: d.sample,
		// Tombol aksi hanya bila izin tulis DAN allowed_actions server memuatnya (diperiksa di halaman).
		canManage: can(d.permissions, 'sales.manage'),
		// GET detail SO belum memuat `cancel`/`delete` di allowed_actions → digate dengan izin + status dokumen.
		canVoid: can(d.permissions, 'sales.void'),
		canSeeMoney: can(d.permissions, 'finance.view'),
		chiller,
		canEditChiller: !d.sample && can(d.permissions, 'sales.manage') && ['draft', 'proposed', 'processing'].includes(d.data.status),
		chillerError
	};
};

const base = (id: string) => `/v1/sales-orders/${encodeURIComponent(id)}`;

// Aksi di kontrak: 05-penjualan.md §5.2 (propose/submit/complete) dan 07-web-admin.md §6.13.1/§6.13.4 (cancel/delete/chiller).
export const actions: Actions = {
	propose: (e) => runPost(e, `${base(e.params.id)}/propose`, {}, 'Sales order diajukan.'),
	submit: (e) => runPost(e, `${base(e.params.id)}/submit`, {}, 'Sales order di-submit. Nota Timbang, Invoice, dan Kwitansi dibuat otomatis.'),
	complete: (e) => runPost(e, `${base(e.params.id)}/complete`, {}, 'Sales order diselesaikan.'),
	cancel: (e) => runReasonPost(e, `${base(e.params.id)}/cancel`, 'Sales order dibatalkan.'),
	delete: (e) => runDelete(e, base(e.params.id), '/sales-orders'),
	chillerSave: async (e) => {
		const fd = await e.request.formData();
		const body = buildChillerBody({
			route: String(fd.get('route') ?? ''),
			distance_km: String(fd.get('distance_km') ?? ''),
			depart_at: String(fd.get('depart_at') ?? ''),
			return_at: String(fd.get('return_at') ?? ''),
			reason: String(fd.get('reason') ?? ''),
			version: parseVersion(fd.get('version')),
			clear: false
		});
		return runPut(e, `${base(e.params.id)}/chiller-details`, body, 'Lampiran chiller disimpan.');
	},
	chillerClear: async (e) => {
		const fd = await e.request.formData();
		const body = buildChillerBody({ route: '', distance_km: '', depart_at: '', return_at: '', reason: String(fd.get('reason') ?? ''), version: parseVersion(fd.get('version')), clear: true });
		return runPut(e, `${base(e.params.id)}/chiller-details`, body, 'Lampiran chiller dihapus.');
	}
};
