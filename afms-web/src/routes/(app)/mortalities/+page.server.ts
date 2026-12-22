import { fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { loadList, loadLookup, requirePermission } from '#lib/ternak/load.server';
import { pickQuery } from '#lib/server/list';
import { APPROVE_MAX, approveSummary, isFatalStatus, readApproveIds, validateApproveIds, type ApproveOutcome } from '#lib/ternak/approveBulk';
import { MORTALITY_PERIODS, jakartaToday, resolvePeriod } from '#lib/ternak/period';
import { sampleMortalities, sampleMortalityFacets } from '#lib/ternak/sample';
import type { Mortality, MortalitySummary } from '#lib/ternak/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'mortality.view');

	const today = jakartaToday();
	const period = resolvePeriod(url, MORTALITY_PERIODS, today);
	const filters = pickQuery(url, ['q', 'status', 'pen_id']);
	const cursor = url.searchParams.get('cursor');
	const canApprove = can(permissions, 'mortality.approve');
	const query: Record<string, string> = { ...period.query, ...filters };
	if (cursor) query.cursor = cursor;
	// Saringan "Dilaporkan" untuk penyetuju: satu halaman memuat sebanyak batas proses massal (bawaan API 20).
	if (canApprove && filters.status === 'reported') query.limit = String(APPROVE_MAX);

	const res = await loadList<Mortality, MortalitySummary>(event, '/v1/mortalities', query, () =>
		sampleMortalities({ range: period.range, q: filters.q, status: filters.status, pen_id: filters.pen_id, cursor }, permissions)
	);

	const pens = res.sample ? sampleMortalityFacets().pens : await loadLookup(event, 'pens');

	const advanced = Object.keys(filters).filter((k) => k !== 'q').length;
	return {
		...res,
		canCreate: can(permissions, 'mortality.manage'),
		canApprove,
		period: { key: period.key, range: period.range, customInvalid: period.customInvalid },
		today,
		filters,
		pens,
		advanced,
		filtered: Boolean(filters.q) || advanced > 0
	};
};

export const actions: Actions = {
	/**
	 * Setujui yang dipilih: tidak ada endpoint bulk, jadi `POST /v1/mortalities/{id}/approve` dipanggil berurutan.
	 * Izin, status, dan audit ditegakkan server per catatan. 409 (sudah disetujui) dihitung terpisah, bukan galat;
	 * galat menyeluruh (401/403/429/5xx/jaringan) menghentikan proses agar sisanya tidak dikirim percuma.
	 */
	approve: async (event) => {
		const ids = readApproveIds(await event.request.formData());
		const invalid = validateApproveIds(ids);
		if (invalid) return fail(400, { bulk: true, message: invalid });

		const o: ApproveOutcome = { requested: ids.length, approved: 0, already: 0, failed: [], stopped: null };
		let stopStatus = 503;
		for (const id of ids) {
			const r = await api<Mortality>(event, `/v1/mortalities/${encodeURIComponent(id)}/approve`, { method: 'POST', body: {} });
			if (r.ok) o.approved++;
			else if (r.error.status === 409) o.already++;
			else if (isFatalStatus(r.error.status)) {
				stopStatus = r.error.status >= 400 ? r.error.status : 503;
				o.stopped = r.error.status === 501 ? 'Persetujuan belum dapat diproses: fitur ini belum tersedia di server.' : r.error.message;
				break;
			} else o.failed.push({ id, message: r.error.message });
		}
		const result = { bulk: true, ...o, summary: approveSummary(o) };
		return o.stopped && o.approved === 0 ? fail(stopStatus, result) : result;
	}
};
