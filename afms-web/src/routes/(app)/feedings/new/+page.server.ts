import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { feedingBody, isFeedingField, readFeeding, rowFieldRename, sentFeedingRows, validateFeeding, type FeedingValues } from '#lib/kandang/createforms';
import { failStatus, jakartaToday, mapApiFail } from '#lib/kandang/formkit';
import { FORBIDDEN_MSG, loadLookup, requirePermission } from '#lib/kandang/load.server';
import type { Feeding, FeedingFormData } from '#lib/kandang/types';
import { api } from '#lib/server/api';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'feed.manage');
	const [form, pens] = await Promise.all([api<FeedingFormData>(event, '/v1/feedings/form'), loadLookup(event, 'pens', {}, () => [])]);
	if (!form.ok) {
		if (form.error.status === 403) error(403, FORBIDDEN_MSG, { code: 'forbidden' });
		error(form.error.status || 503, form.error.message, { code: form.error.code });
	}
	const f = form.data;

	// "Catat lagi" (create_again): nilai awal dari catatan sebelumnya (kandang, blok, tujuan, waktu, jumlah). Tanggal tetap hari ini.
	let prefill: Feeding | null = null;
	const from = event.url.searchParams.get('from');
	if (from) {
		const r = await api<Feeding>(event, `/v1/feedings/${encodeURIComponent(from)}`);
		if (r.ok && !r.data.is_deleted) prefill = r.data;
	}
	const used = new Map((prefill?.items ?? []).map((i) => [i.item.id, i.qty]));
	const values: FeedingValues = {
		time_slot: prefill?.time_slot ?? f.default_time_slot,
		date: f.default_date,
		pen_id: prefill?.pen.id ?? f.default_pen?.id ?? '',
		block_id: prefill?.block?.id ?? '',
		purpose: prefill?.purpose ?? f.default_purpose,
		notes: '',
		rows: f.items.map((i) => ({ item_id: i.item_id, qty: used.get(i.item_id) ?? '', input_unit: 'base' }))
	};
	return { values, items: f.items, officer: f.officer, pens, today: jakartaToday(), idem: crypto.randomUUID(), prefilled: prefill !== null };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load sudah menolak akun tanpa feed.manage.
		const fd = await event.request.formData();
		const values = readFeeding(fd);

		// Validasi saat simpan: semua galat sekaligus (pesan persis kontrak 03 §5.6.3).
		const errors = validateFeeding(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		const r = await api<Feeding>(event, '/v1/feedings', { method: 'POST', body: feedingBody(values), idempotencyKey: String(fd.get('idem') ?? '') || undefined });
		if (!r.ok) {
			const m = mapApiFail(r.error, isFeedingField, rowFieldRename(sentFeedingRows(values.rows)));
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra });
		}
		redirect(303, `/feedings/${encodeURIComponent(r.data.id)}?saved=1`);
	}
};
