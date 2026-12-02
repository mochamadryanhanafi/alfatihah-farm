import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { failStatus, jakartaToday, mapApiFail } from '#lib/kandang/formkit';
import { BULK_LABEL, BULK_ORDER, BULK_PERMISSION, bulkBody, bulkFieldName, bulkHash, bulkSummary, readBulk, validateBulk, type BulkAction, type BulkResult } from '#lib/ternak/bulk';
import { api } from '#lib/server/api';
import { loadList, loadLookup, requirePermission } from '#lib/ternak/load.server';
import { pickQuery } from '#lib/server/list';
import { canExport, importKeys, listExport } from '#lib/ternakform/list.server';
import { sampleLivestockFacets, sampleLivestockList } from '#lib/ternak/sample';
import type { Livestock, LivestockSummary } from '#lib/ternak/types';

/** Chip status (DESIGN.md §5.1) → nilai `status` API. `all` = parameter tidak dikirim. Bawaan: Aktif. */
const CHIPS = ['all', 'active', 'sold_alive', 'slaughtered', 'dead'] as const;
type Chip = (typeof CHIPS)[number];

/** Saringan daftar aktif (chip + query) → objek `filter` Selection (nama sama dengan query GET /v1/livestock). */
function activeFilter(url: URL): Record<string, string> {
	const rawChip = url.searchParams.get('status');
	const chip: Chip = (CHIPS as readonly string[]).includes(rawChip ?? '') ? (rawChip as Chip) : 'active';
	const f = pickQuery(url, ['q', 'pen_id', 'sex', 'breed_id', 'condition', 'is_quarantined']);
	return chip === 'all' ? f : { ...f, status: chip };
}

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'livestock.view');

	const rawChip = url.searchParams.get('status');
	const chip: Chip = (CHIPS as readonly string[]).includes(rawChip ?? '') ? (rawChip as Chip) : 'active';

	const filters = pickQuery(url, ['q', 'pen_id', 'sex', 'breed_id', 'condition', 'is_quarantined']);
	const cursor = url.searchParams.get('cursor');
	const query: Record<string, string> = { ...filters };
	if (chip !== 'all') query.status = chip;
	if (cursor) query.cursor = cursor;

	const res = await loadList<Livestock, LivestockSummary>(event, '/v1/livestock', query, () =>
		sampleLivestockList({
			status: chip === 'all' ? undefined : chip,
			q: filters.q,
			pen_id: filters.pen_id,
			sex: filters.sex,
			breed: filters.breed_id,
			condition: filters.condition,
			is_quarantined: filters.is_quarantined,
			cursor
		})
	);

	// Pilihan saringan: lookup API; saat contoh, diturunkan dari baris contoh. Gagal/izin tak ada → kontrol tidak dirender.
	let pens: { id: string; label: string }[] | null;
	let breeds: { id: string; label: string }[] | null;
	if (res.sample) {
		const f = sampleLivestockFacets();
		pens = f.pens;
		breeds = f.breeds.map((b) => ({ id: b, label: b }));
	} else {
		[pens, breeds] = await Promise.all([loadLookup(event, 'pens'), loadLookup(event, 'breeds')]);
	}

	// Aksi massal: hanya aksi yang izin tambahannya dimiliki (elemen terlarang dihilangkan, bukan dinonaktifkan).
	const canBulk = can(permissions, 'livestock.manage');
	const bulkActions: BulkAction[] = canBulk ? BULK_ORDER.filter((a) => !BULK_PERMISSION[a] || can(permissions, BULK_PERMISSION[a] as string)) : [];
	let blocks: { id: string; pen_id: string; label: string; remaining: number; quarantine: boolean }[] = [];
	let partners: { id: string; label: string }[] = [];
	if (bulkActions.length && !res.sample) {
		if (bulkActions.includes('move_pen')) {
			const b = await api<{ id: string; name: string; code: string; pen: { id: string }; remaining: number; is_quarantine: boolean }[]>(event, '/v1/blocks', { query: { limit: 100 } });
			if (b.ok) blocks = b.data.map((x) => ({ id: x.id, pen_id: x.pen.id, label: x.code, remaining: x.remaining, quarantine: x.is_quarantine }));
		}
		if (bulkActions.includes('assign_partner')) partners = (await loadLookup(event, 'partners')) ?? [];
	}

	const advanced = Object.keys(filters).filter((k) => k !== 'q').length;
	const imports = await importKeys(event, permissions);
	return {
		...res,
		// Aksi header (DESIGN §5.1): Export, Import Massal (= template Ternak Masuk, 07 WA-11), Catat Ternak Masuk. Tanpa izin → dihilangkan.
		canExport: canExport(permissions),
		canIntake: can(permissions, 'livestock.manage'),
		importHref: imports.includes('livestock-intakes') ? '/imports?template=livestock-intakes' : null,
		chip,
		filters,
		pens,
		breeds,
		advanced,
		// "Kosong karena saringan" bila ada pencarian/saringan atau chip selain Semua.
		filtered: Boolean(filters.q) || advanced > 0 || chip !== 'all',
		canManage: can(permissions, 'livestock.manage'),
		bulkActions,
		blocks,
		partners,
		today: jakartaToday()
	};
};

const PARAM_ERR_FIELDS = ['action', 'selection', 'to_pen_id', 'to_block_id', 'reason', 'note', 'date', 'partner_id', 'condition', 'exit_category', 'exit_date', 'destination', 'exit_note'];

export const actions: Actions = {
	/** Export Excel/CSV daftar (POST /v1/exports resource=livestock) dengan chip & saringan yang sedang aktif. */
	export: listExport('livestock', activeFilter),

	/**
	 * Aksi massal (POST /v1/livestock/bulk-actions). Fase `preview` (bawaan) = dry_run tanpa menulis; fase `commit` hanya sah bila
	 * isian sama dengan pratinjau (`pv`). Ternak terkunci SO/batch potong ditolak server per ekor (pesan ditampilkan apa adanya).
	 */
	bulk: async (event) => {
		const fd = await event.request.formData();
		const v = readBulk(fd);
		const phase = String(fd.get("phase") ?? "preview") === "commit" ? "commit" : "preview";
		const filter = activeFilter(event.url);
		const values: Record<string, string> = { action: v.action, to_pen_id: v.to_pen_id, to_block_id: v.to_block_id, reason: v.reason, note: v.note, date: v.date, partner_id: v.partner_id, condition: v.condition, exit_category: v.exit_category, exit_date: v.exit_date, destination: v.destination, exit_note: v.exit_note };

		// Validasi saat simpan: semua galat sekaligus.
		const errors = validateBulk(v, jakartaToday());
		if (Object.keys(errors).length) return fail(422, { action: "bulk", phase, values, errors, banner: "Ada isian yang belum benar." });

		// Komit hanya untuk isian yang sudah dipratinjau.
		if (phase === "commit" && String(fd.get("pv") ?? "") !== bulkHash(v, filter)) {
			return fail(422, { action: "bulk", phase, values, errors: {}, banner: "Isian berubah sejak pratinjau. Jalankan pratinjau lagi sebelum menjalankan aksi." }); // TODO(design)
		}

		const r = await api<BulkResult>(event, "/v1/livestock/bulk-actions", {
			method: "POST",
			body: bulkBody(v, filter, phase === "preview"),
			// Kunci per percobaan komit (hidden idem); pratinjau tidak menulis sehingga kunci otomatis cukup.
			idempotencyKey: phase === "commit" ? String(fd.get("idem") ?? "") || undefined : undefined
		});
		if (!r.ok) {
			const m = mapApiFail(r.error, (f) => PARAM_ERR_FIELDS.includes(f), (f) => bulkFieldName(v.action, f));
			return fail(failStatus(r.error), { action: "bulk", phase, values, errors: m.errors, banner: m.banner, extra: m.extra });
		}
		const out = r.data;
		return {
			action: "bulk",
			phase,
			values,
			result: out,
			summary: bulkSummary(out),
			pv: phase === "preview" ? bulkHash(v, filter) : "",
			ok: phase === "commit" ? `${BULK_LABEL[v.action as BulkAction]}: ${bulkSummary(out)}` : undefined
		};
	}
};
