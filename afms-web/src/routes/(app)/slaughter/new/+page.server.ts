import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { lookup, post, rawValues, requireManage, str, validationFail } from '#lib/gudang/actions.server';
import { isIsoDate, jakartaToday, MSG } from '#lib/gudang/forms';

// AFMS-402 Jadwalkan Potong (kontrak 04 §5.2). POST /v1/slaughter-batches tidak ada di daftar WRITE-GAP
// (pencocokan jalur meleset), tetapi tombol "Jadwalkan Potong" belum ada di web — dibangun di sini.
export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireManage(permissions, 'slaughter.manage');
	const reason = event.url.searchParams.get('reason') === 'sick' ? 'sick' : 'sale';
	const [candidates, pens] = await Promise.all([lookup(event, '/v1/lookups/slaughter-candidates', { reason }), lookup(event, '/v1/lookups/pens')]);
	return { reason, candidates, pens, today: jakartaToday(), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = rawValues(fd, ['slaughter_date', 'reason', 'note']);
		const ids = fd.getAll('livestock_ids').map(String).filter(Boolean);
		const echo = { ...values, livestock_ids: ids.join(',') };

		const errors: Record<string, string> = {};
		if (!isIsoDate(values.slaughter_date)) errors.slaughter_date = 'Tanggal potong wajib diisi.';
		if (values.reason !== 'sale' && values.reason !== 'sick') errors.reason = 'Alasan potong tidak dikenal.';
		if (values.note.trim().length > 500) errors.note = MSG.note500;
		if (ids.length === 0) errors.livestock_ids = 'Pilih minimal satu ternak untuk dijadwalkan potong.';
		else if (ids.length > 200) errors.livestock_ids = 'Maksimal 200 ternak per batch.'; // TODO(design): teks batas 200 butir
		if (Object.keys(errors).length) return validationFail(errors, echo);

		const body: Record<string, unknown> = { slaughter_date: values.slaughter_date, reason: values.reason, livestock_ids: ids };
		if (values.note.trim()) body.note = values.note.trim();
		const r = await post<{ id: string; number: string; head_count: number }>(event, '/v1/slaughter-batches', body, str(fd, 'idem'), echo, [
			'slaughter_date',
			'reason',
			'note',
			'livestock_ids'
		]);
		if (!r.ok) return r.failure;
		const q = new URLSearchParams({ scheduled: String(r.res.data.head_count) });
		redirect(303, `/slaughter/${encodeURIComponent(r.res.data.id)}?${q.toString()}`);
	}
};
