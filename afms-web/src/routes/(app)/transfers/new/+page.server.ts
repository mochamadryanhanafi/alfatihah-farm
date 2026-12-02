import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { isTransferField, readTransfer, transferBody, transferFieldRename, validateTransfer, type TransferValues } from '#lib/kandang/createforms';
import { failStatus, jakartaToday, mapApiFail } from '#lib/kandang/formkit';
import { loadLookup, requirePermission } from '#lib/kandang/load.server';
import type { Transfer } from '#lib/kandang/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'transfer.manage');
	const pens = await loadLookup(event, 'pens', {}, () => []);
	const today = jakartaToday();
	const values: TransferValues = {
		type: 'pen',
		date: today,
		source_pen_id: '',
		source_block_id: '',
		dest_pen_id: '',
		dest_block_id: '',
		reason: '',
		quarantine_reason: '',
		reason_note: '',
		notes: '',
		livestock_ids: []
	};
	return { values, pens, today, idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load sudah menolak akun tanpa transfer.manage.
		const fd = await event.request.formData();
		const values = readTransfer(fd);

		// Validasi saat simpan: semua galat sekaligus (pesan persis kontrak 03 §5.2.3).
		const errors = validateTransfer(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[], reload: false });

		const r = await api<Transfer>(event, '/v1/transfers', { method: 'POST', body: transferBody(values), idempotencyKey: String(fd.get('idem') ?? '') || undefined });
		if (!r.ok) {
			// 409 (ternak sudah pindah / terkunci Sales Order / dll.): pesan API apa adanya + tawaran muat ulang daftar ternak.
			const m = mapApiFail(r.error, isTransferField, transferFieldRename);
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra, reload: r.error.status === 409 });
		}
		redirect(303, `/transfers/${encodeURIComponent(r.data.id)}?saved=1`);
	}
};
