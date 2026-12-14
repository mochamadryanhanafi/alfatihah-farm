import { error } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { jakartaDate } from '#lib/dashboard/period';
import { api } from '#lib/server/api';
import { canExport, importKeys, listExport } from '#lib/ternakform/list.server';
import { isNotImplemented, pickQuery, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { apiFail, requirePermission, str, validationFail } from '#lib/kesehatan/actions';
import { kgToGrams, label, WEIGHING_TYPE_LABEL } from '#lib/kesehatan/labels';
import { SAMPLE_DATE, sampleOverdue, sampleWeighings } from '#lib/kesehatan/sample';
import type { OverdueLivestock, Weighing, WeighingSummary } from '#lib/kesehatan/types';
import { weight } from '#lib/format/index';

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'weighing.view')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}
	const canManage = can(permissions, 'weighing.manage');
	const today = jakartaDate(new Date());

	const rawDate = url.searchParams.get('date');
	const dateParam = rawDate && ISO.test(rawDate) && rawDate <= today ? rawDate : null;
	const dateInvalid = Boolean(rawDate) && !dateParam;

	const query = pickQuery(url, ['q', 'cursor', 'include_superseded']);
	if (query.include_superseded && query.include_superseded !== 'true') delete query.include_superseded;
	const filtered = Boolean(query.q || query.include_superseded);

	const [list, od] = await Promise.all([
		api<Weighing[]>(event, '/v1/weighings', { query: { ...query, date: dateParam ?? undefined } }),
		api<OverdueLivestock[]>(event, '/v1/weighings/overdue', { query: { limit: 100 } })
	]);

	let sample = false;
	let loadError: string | null = null;
	let date = dateParam ?? today;
	let rows: Weighing[] = [];
	let page: PageInfo = {};
	let summary: WeighingSummary | null = null;

	const dummy = !dateParam && (await showDummy(event, list, query, '/v1/weighings'));
	if (list.ok && !dummy) {
		rows = list.data;
		page = (list.page ?? {}) as PageInfo;
		summary = (list.summary ?? null) as WeighingSummary | null;
	} else if (list.ok || isNotImplemented(list)) {
		sample = true;
		date = dateParam ?? SAMPLE_DATE;
		const s = sampleWeighings({ date, q: query.q, includeSuperseded: query.include_superseded === 'true', cursor: query.cursor });
		rows = s.items;
		page = s.page;
		summary = s.summary;
	} else loadError = list.error.message;

	let overdue: OverdueLivestock[] = [];
	if (od.ok) overdue = od.data;
	else if (isNotImplemented(od)) {
		sample = true;
		overdue = sampleOverdue().items;
	}

	// Aksi terlarang dihilangkan: koreksi hanya bila izin ada DAN server mengizinkan baris ini.
	rows = rows.map((r) => ({ ...r, allowed_actions: canManage ? r.allowed_actions : [] }));

	const imports = await importKeys(event, permissions);
	return {
		canExport: canExport(permissions),
		importHref: imports.includes('weighings') ? '/imports?template=weighings' : null,
		rows,
		page,
		summary,
		never: overdue.filter((o) => o.last_weighed_on === null),
		late: overdue.filter((o) => o.last_weighed_on !== null),
		sample,
		loadError,
		filtered,
		date,
		today,
		dateInvalid,
		canManage,
		includeSuperseded: query.include_superseded === 'true',
		q: query.q ?? ''
	};
};

export const actions: Actions = {
	/** Export Excel/CSV hasil timbang (POST /v1/exports resource=weighings), tanggal & saringan sama dengan halaman. */
	export: listExport('weighings', (url) => pickQuery(url, ['date', 'q', 'include_superseded'])),

	/** POST /v1/weighings — input timbang (satu ekor). */
	create: async (event) => {
		await requirePermission(event, 'weighing.manage');
		const fd = await event.request.formData();
		const v = { date: str(fd, 'date'), eartag: str(fd, 'eartag'), weight_kg: str(fd, 'weight_kg'), notes: str(fd, 'notes') };
		const f: Record<string, string> = {};
		// TODO(design): pesan eartag kosong tidak ada di kontrak/DESIGN.md
		if (!v.eartag) f.eartag = 'Eartag wajib diisi.';
		const g = kgToGrams(v.weight_kg);
		if (g === null || g <= 0) f.weight_g = 'Bobot wajib diisi dan harus lebih dari 0.';
		if (v.notes.length > 255) f.notes = 'Catatan terlalu panjang.';
		if (v.date && !ISO.test(v.date)) f.date = 'Tanggal timbang tidak valid.'; // TODO(design)
		if (Object.keys(f).length) return validationFail('create', f, v);

		const r = await api<Weighing>(event, '/v1/weighings', {
			method: 'POST',
			body: { eartag: v.eartag, weight_g: g, ...(v.date ? { date: v.date } : {}), ...(v.notes ? { notes: v.notes } : {}) }
		});
		if (!r.ok) return apiFail('create', r, v);
		return {
			form: 'create',
			success: true as const,
			// Kontrak: toast `Bobot tersimpan.` + `{eartag} · {bobot} kg`; peringatan bila tidak wajar.
			message: 'Bobot tersimpan.',
			detail: `${r.data.livestock.eartag} · ${weight(r.data.weight_g)}`,
			warning: r.data.is_unusual ? 'Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi.' : null
		};
	},

	/** POST /v1/weighings/{id}/correct — koreksi bobot. */
	correct: async (event) => {
		await requirePermission(event, 'weighing.manage');
		const fd = await event.request.formData();
		const id = str(fd, 'id');
		const v = { id, eartag: str(fd, 'eartag'), new_weight_kg: str(fd, 'new_weight_kg'), reason: str(fd, 'reason') };
		const f: Record<string, string> = {};
		const g = kgToGrams(v.new_weight_kg);
		if (g === null || g <= 0) f.new_weight_g = 'Bobot baru wajib diisi dan harus lebih dari 0.';
		if (!v.reason) f.reason = 'Alasan koreksi wajib diisi.';
		else if (v.reason.length > 255) f.reason = 'Alasan terlalu panjang.'; // TODO(design)
		if (!id) return validationFail('correct', { ...f, _: 'Catatan tidak dikenali.' }, v);
		if (Object.keys(f).length) return validationFail('correct', f, v);

		const r = await api<Weighing>(event, `/v1/weighings/${encodeURIComponent(id)}/correct`, {
			method: 'POST',
			body: { new_weight_g: g, reason: v.reason }
		});
		if (!r.ok) return apiFail('correct', r, v);
		return {
			form: 'correct',
			success: true as const,
			message: 'Bobot dikoreksi.', // TODO(design): teks sukses koreksi belum ada
			detail: `${r.data.livestock.eartag} · ${weight(r.data.weight_g)} (${label(WEIGHING_TYPE_LABEL, r.data.type)})`,
			warning: r.data.is_unusual ? 'Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi.' : null
		};
	}
};
