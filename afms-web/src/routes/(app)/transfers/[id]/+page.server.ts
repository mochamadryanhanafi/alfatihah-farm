import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { invalid, runAction } from '#lib/kandang/actions.server';
import { failStatus, jakartaToday, mapApiFail, type ActionResult } from '#lib/kandang/formkit';
import { loadDetail, requirePermission } from '#lib/kandang/load.server';
import { sampleTransfer } from '#lib/kandang/sample';
import { receiveBody, validateComplete, validateReceive, type ReceiveValues } from '#lib/kandang/transferforms';
import type { Transfer } from '#lib/kandang/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'transfer.view');
	const r = await loadDetail<Transfer>(event, `/v1/transfers/${encodeURIComponent(params.id)}`, () => sampleTransfer(permissions, params.id), 'Mutasi tidak ditemukan.');
	return { transfer: r.item, sample: r.sample, today: jakartaToday(), canManage: can(permissions, 'transfer.manage'), saved: event.url.searchParams.get('saved') === '1' };
};

const path = (id: string, tail: string) => `/v1/transfers/${encodeURIComponent(id)}/${tail}`;

export const actions: Actions = {
	/** Konfirmasi Penerimaan (tab Centang / Tempel). Penerimaan sebagian diperbolehkan; status mengikuti server. */
	receive: async (event) => {
		const fd = await event.request.formData();
		const v: ReceiveValues = {
			livestock_ids: fd.getAll('livestock_ids').map(String).filter(Boolean),
			eartags: String(fd.get('eartags') ?? ''),
			received_date: String(fd.get('received_date') ?? ''),
			note: String(fd.get('note') ?? '')
		};
		const values = { eartags: v.eartags, received_date: v.received_date, note: v.note, livestock_ids: v.livestock_ids.join(',') };
		const transferDate = String(fd.get('transfer_date') ?? '');
		const errors = validateReceive(v, transferDate);
		if (Object.keys(errors).length) return invalid('receive', values, errors);

		const r = await api<Transfer>(event, path(event.params.id, 'receive'), { method: 'POST', body: receiveBody(v), idempotencyKey: String(fd.get('idem') ?? '') || undefined });
		if (r.ok) {
			const t = r.data;
			const sisa = t.remaining_count;
			return {
				action: 'receive',
				ok: sisa !== undefined && sisa > 0 ? `${t.received_count ?? 0} ekor diterima, sisa ${sisa} ekor.` : 'Seluruh ternak sudah diterima.'
			} satisfies ActionResult;
		}
		// `eartags.N` banyak: gabungkan semua pesan agar tiap eartag bermasalah terbaca.
		const m = mapApiFail(r.error, (f) => ['livestock_ids', 'eartags', 'received_date', 'note'].includes(f), (f) => (f.startsWith('eartags') ? 'eartags' : f));
		const tagMsgs = r.error.fields.filter((f) => f.field.startsWith('eartags')).map((f) => f.message);
		if (tagMsgs.length) m.errors.eartags = tagMsgs.join(' ');
		return fail(failStatus(r.error), { action: 'receive', values, errors: m.errors, banner: m.banner, extra: m.extra, reload: r.error.status === 409 } satisfies ActionResult);
	},

	/** Selesaikan mutasi (hanya `received` → `completed`). Catatan opsional ≤ 500. */
	complete: async (event) => {
		const fd = await event.request.formData();
		const note = String(fd.get('note') ?? '');
		const errors = validateComplete(note);
		if (Object.keys(errors).length) return invalid('complete', { note }, errors);
		return runAction<Transfer>(event, {
			action: 'complete',
			path: path(event.params.id, 'complete'),
			body: note.trim() ? { note: note.trim() } : {},
			values: { note },
			idem: String(fd.get('idem') ?? ''),
			known: (f) => f === 'note',
			ok: () => 'Mutasi diselesaikan.' // TODO(design): teks sukses selesaikan mutasi
		});
	}
};
