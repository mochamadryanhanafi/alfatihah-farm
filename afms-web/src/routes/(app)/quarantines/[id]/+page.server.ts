import { error } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { jakartaDate } from '#lib/dashboard/period';
import { api } from '#lib/server/api';
import { isMissing, isNotImplemented } from '#lib/server/list';
import { apiFail, requirePermission, str, validationFail } from '#lib/kesehatan/actions';
import { sampleQuarantineDetail } from '#lib/kesehatan/sample';
import type { Quarantine } from '#lib/kesehatan/types';

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'health.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}
	const r = await api<Quarantine>(event, `/v1/quarantines/${encodeURIComponent(params.id)}`);

	let q: Quarantine | null = null;
	let sample = false;
	if (r.ok) q = r.data;
	else if (isNotImplemented(r) || (isMissing(r) && sampleQuarantineDetail(params.id))) {
		sample = true;
		q = sampleQuarantineDetail(params.id);
		if (!q) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	} else if (r.error.status === 404) error(404, r.error.message, { code: 'not_found' });
	else if (r.error.status === 403) error(403, r.error.message, { code: 'forbidden' });
	else error(r.error.status || 503, r.error.message, { code: r.error.code });

	const canManage = can(permissions, 'health.manage');
	return {
		q: { ...q, allowed_actions: canManage ? (q.allowed_actions ?? []) : [] },
		sample,
		today: jakartaDate(new Date())
	};
};

export const actions: Actions = {
	/** POST /v1/quarantines/{id}/end — akhiri karantina (tujuan: blok asal / tetap; "pindah ke kandang lain" belum). */
	end: async (event) => {
		await requirePermission(event, 'health.manage');
		const fd = await event.request.formData();
		const v = {
			end_date: str(fd, 'end_date'),
			is_health_cleared: str(fd, 'is_health_cleared'),
			destination: str(fd, 'destination'),
			destination_pen_id: str(fd, 'destination_pen_id'),
			destination_block_id: str(fd, 'destination_block_id'),
			notes: str(fd, 'notes')
		};
		const f: Record<string, string> = {};
		if (v.end_date && !ISO.test(v.end_date)) f.end_date = 'Tanggal selesai tidak valid.'; // TODO(design)
		if (v.is_health_cleared !== 'true' && v.is_health_cleared !== 'false') f.is_health_cleared = 'Health clearance wajib dipilih.';
		if (!['origin_block', 'other_pen', 'stay'].includes(v.destination)) f.destination = 'Pilihan setelah karantina wajib dipilih.';
		if (v.destination === 'other_pen') {
			if (!v.destination_pen_id) f.destination_pen_id = 'Kandang tujuan wajib dipilih.';
			if (!v.destination_block_id) f.destination_block_id = 'Blok tujuan wajib dipilih.';
		}
		if (v.notes.length > 255) f.notes = 'Catatan terlalu panjang.';
		if (Object.keys(f).length) return validationFail('end', f, v);

		const r = await api<Quarantine>(event, `/v1/quarantines/${encodeURIComponent(event.params.id)}/end`, {
			method: 'POST',
			body: {
				...(v.end_date ? { end_date: v.end_date } : {}),
				is_health_cleared: v.is_health_cleared === 'true',
				destination: v.destination,
				...(v.destination === 'other_pen' ? { destination_pen_id: v.destination_pen_id, destination_block_id: v.destination_block_id } : {}),
				...(v.notes ? { notes: v.notes } : {})
			}
		});
		if (!r.ok) return apiFail('end', r, v);
		return { form: 'end', success: true as const, message: 'Karantina diakhiri.' }; // TODO(design): teks sukses belum ada
	}
};
