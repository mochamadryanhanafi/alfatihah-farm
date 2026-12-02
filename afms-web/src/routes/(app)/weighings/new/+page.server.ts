import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import { farmAccess, idemOf, invalid, type FormFail } from '#lib/ternakform/action.server';
import { kgToGrams, normField, rowKey, trim, validateBatch, weightField, type BatchRow } from '#lib/ternakform/forms';

interface Row {
	id: string;
	eartag: string;
	last_weight_g: number | null;
	location: { pen_name: string; block_code: string | null } | null;
}

const ISO = /^\d{4}-\d{2}-\d{2}$/;
const MAX_ROWS = 300;

/**
 * Timbang per kandang/blok (DESIGN.md §5.3, tab "Per kandang / blok"). Kontrak 02 TIDAK punya endpoint timbang massal:
 * form ini mengirim satu `POST /v1/weighings` per ternak (berurutan, kunci idempotensi per baris) — tidak atomik; hasil dilaporkan per baris.
 */
export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions, farm } = await parent();
	requirePermission(permissions, 'weighing.manage');

	const today = jakartaToday();
	const rawDate = url.searchParams.get('date') ?? '';
	const date = ISO.test(rawDate) && rawDate <= today ? rawDate : today;
	const penId = url.searchParams.get('pen_id') ?? '';
	const blockId = url.searchParams.get('block_id') ?? '';

	let rows: Row[] = [];
	let loadError: string | null = null;
	let truncated = false;
	if (penId) {
		let cursor: string | undefined;
		do {
			const r = await api<Row[]>(event, '/v1/livestock', { query: { pen_id: penId, block_id: blockId || undefined, status: 'active', limit: 100, cursor } });
			if (!r.ok) {
				loadError = r.error.message;
				break;
			}
			rows.push(...r.data);
			const p = (r.page ?? {}) as { next_cursor?: string | null; has_more?: boolean };
			cursor = p.has_more && p.next_cursor ? p.next_cursor : undefined;
			if (rows.length >= MAX_ROWS) {
				truncated = Boolean(cursor);
				rows = rows.slice(0, MAX_ROWS);
				break;
			}
		} while (cursor);
	}

	return {
		today,
		date,
		penId,
		blockId,
		penText: url.searchParams.get('pen_id__label') ?? '',
		blockText: url.searchParams.get('block_id__label') ?? '',
		rows,
		loadError,
		truncated,
		officer: farm.employee ?? null,
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		await farmAccess(event, 'weighing.manage');
		const today = jakartaToday();
		const fd = await event.request.formData();
		const date = trim(fd.get('date'));
		const officerId = trim(fd.get('officer_id'));
		const done = new Set(fd.getAll('done').map(String));
		const all: BatchRow[] = fd.getAll('row').map((x) => {
			const id = String(x);
			return { id, eartag: trim(fd.get(`e_${id}`)), kg: trim(fd.get(weightField(id))) };
		});
		const values: Record<string, string> = { date, officer_id: officerId, officer_id__label: trim(fd.get('officer_id__label')) };
		for (const r of all) values[weightField(r.id)] = r.kg;

		const pending = all.filter((r) => !done.has(r.id));
		const { errors, filled } = validateBatch(pending, date, today);
		if (Object.keys(errors).length) return invalid(values, errors);

		const attempt = idemOf(fd) ?? crypto.randomUUID();
		const saved: string[] = [];
		const rowErrors: Record<string, string> = {};
		const unusual: string[] = [];
		let network = false;
		for (const r of filled) {
			const res = await api<{ is_unusual?: boolean }>(event, '/v1/weighings', {
				method: 'POST',
				body: { eartag: r.eartag, weight_g: kgToGrams(r.kg), ...(date ? { date } : {}), ...(officerId ? { officer_id: officerId } : {}) },
				idempotencyKey: rowKey(attempt, r.id)
			});
			if (res.ok) {
				saved.push(r.id);
				if (res.data.is_unusual) unusual.push(r.eartag);
			} else {
				// Pesan API apa adanya (mis. bobot di luar batas, ternak sudah keluar); galat `date`/`officer_id` berlaku untuk semua baris.
				const f = res.error.fields[0];
				const key = f && ['date', 'officer_id'].includes(normField(f.field)) ? normField(f.field) : weightField(r.id);
				rowErrors[key] = f?.message ?? res.error.message;
				if (res.error.status === 0 || res.error.status >= 500) network = true;
			}
		}

		const doneNow = [...done, ...saved];
		if (Object.keys(rowErrors).length === 0) {
			const q = new URLSearchParams({ ok: 'batch', e: String(saved.length), ...(date ? { date } : {}) });
			if (unusual.length) q.set('note', `Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar untuk ${unusual.join(', ')}. Mohon verifikasi.`);
			redirect(303, `/weighings?${q}`);
		}
		// Sebagian tersimpan: sertakan baris yang sudah tersimpan agar tidak terkirim ulang, dan galat per baris.
		const banner = `${saved.length} dari ${filled.length} bobot tersimpan. Perbaiki baris yang bertanda galat, lalu simpan lagi.`; // TODO(design)
		return fail(network ? 503 : 422, { values, errors: rowErrors, banner, extra: [], reload: false, keep: network, done: doneNow } satisfies FormFail & { done: string[] });
	}
};
