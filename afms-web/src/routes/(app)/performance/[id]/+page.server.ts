import { error } from '@sveltejs/kit';
import { noteBody, pick, validateNote } from '#lib/tim/forms';
import { loadOne, requireView } from '#lib/tim/load';
import { samplePerformanceDetail } from '#lib/tim/sample';
import { UUID, invalid, write } from '#lib/tim/write.server';
import type { Actions, PageServerLoad } from './$types';
import type { PerformanceDetail } from '#lib/tim/types';

export const load: PageServerLoad = async (event) => {
	const { viewer } = await requireView(event.parent, 'performance.view');
	const id = event.params.id;
	const month = event.url.searchParams.get('month') ?? undefined;
	const r = await loadOne<PerformanceDetail>(event, `/v1/performance/${id}`, month ? { month } : {}, () => samplePerformanceDetail(id, month, viewer));
	return { detail: r.item, sample: r.sample, loadError: r.loadError, month, canNote: Boolean(r.item?.allowed_actions?.includes('add_note')) };
};

const FIELDS = ['month', 'note', 'bonus_score'] as const;

export const actions: Actions = {
	// Catatan Manager (kontrak 06 §5.8): tidak bisa diubah/dihapus; cara bonus_score memengaruhi skor diputuskan server.
	note: async (event) => {
		const id = event.params.id;
		if (!UUID.test(id)) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		const fd = await event.request.formData();
		const values = pick(fd, FIELDS);
		const errors = validateNote(values);
		if (Object.keys(errors).length) return invalid(values, errors, 'note');
		const r = await write<PerformanceDetail>(event, {
			path: `/v1/performance/${id}/notes`,
			method: 'POST',
			body: noteBody(values),
			known: FIELDS,
			values,
			action: 'note',
			idem: String(fd.get('idem') ?? '')
		});
		if (!r.ok) return r.failure;
		return { ok: true, action: 'note', message: 'Catatan disimpan.' };
	}
};
