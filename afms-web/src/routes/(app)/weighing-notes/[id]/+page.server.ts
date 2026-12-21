import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runDelete, runPlainPost, runPut, runReasonPost } from '#lib/penjualan/actions.server';
import { loadDetail } from '#lib/penjualan/load.server';
import { sampleWeighNote } from '#lib/penjualan/sample';
import type { WeighNoteDetail } from '#lib/penjualan/types';
import { buildLines } from '#lib/penjualan/weighnote';

// Nota timbang lahir saat SO di-submit. Aksi tulis hanya untuk data lama (07 §6.13.2): ubah rincian + selesaikan nota
// `draft`, void nota `completed`, hapus nota `draft`. PDF (`view_pdf`) lewat rute web ./pdf → GET /v1/documents/weighing-note/{id}.
export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const d = await loadDetail<WeighNoteDetail>(event, {
		permission: 'sales.view',
		path: `/v1/weigh-notes/${encodeURIComponent(id)}`,
		sample: (perms) => sampleWeighNote(id, perms)
	});
	return {
		note: d.data,
		sample: d.sample,
		// GET detail belum memuat edit_lines/complete/void/delete di allowed_actions → digate izin + status dokumen (halaman).
		canManage: can(d.permissions, 'sales.manage'),
		canVoid: can(d.permissions, 'sales.void')
	};
};

const base = (id: string) => `/v1/weigh-notes/${encodeURIComponent(id)}`;

export const actions: Actions = {
	saveLines: async (e) => {
		const fd = await e.request.formData();
		const lines = buildLines(fd.getAll('eartag').map(String), fd.getAll('weight_kg').map(String));
		if (lines.length === 0) return fail(422, { ok: false, message: 'Tambahkan minimal satu baris penimbangan.', fields: [] }); // TODO(design): teks belum ada; kontrak mensyaratkan 1–200 baris.
		return runPut(e, `${base(e.params.id)}/lines`, { lines }, 'Rincian penimbangan disimpan.');
	},
	complete: (e) => runPlainPost(e, `${base(e.params.id)}/complete`, 'Nota timbang diselesaikan.'),
	void: (e) => runReasonPost(e, `${base(e.params.id)}/void`, 'Nota timbang dibatalkan.'),
	delete: (e) => runDelete(e, base(e.params.id), '/weighing-notes')
};
