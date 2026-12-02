import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import { apiInvalid, farmAccess, idemOf, invalid } from '#lib/ternakform/action.server';
import { emptyHealth, HEALTH_ERROR_KEYS, HEALTH_FIELDS, healthBody, readValues, uniqueEartags, validateHealth } from '#lib/ternakform/forms';

/** Catat Kesehatan (AFMS-110, POST /v1/health-records): satu atau beberapa ternak; server membuat satu catatan per ternak secara atomik. */
export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions, farm } = await parent();
	requirePermission(permissions, 'health.manage');
	const values = emptyHealth(jakartaToday());
	if (farm.employee) {
		values.officer_id = farm.employee.id;
		values.officer_id__label = farm.employee.name;
	}
	const eartag = (url.searchParams.get('eartag') ?? '').trim().toUpperCase();
	return { values, eartags: eartag ? [eartag] : [], idem: crypto.randomUUID(), today: jakartaToday() };
};

export const actions: Actions = {
	default: async (event) => {
		await farmAccess(event, 'health.manage');
		const fd = await event.request.formData();
		const values = readValues(fd, HEALTH_FIELDS);
		const eartags = uniqueEartags(fd.getAll('eartags').map(String));
		values.eartags_json = JSON.stringify(eartags);

		const errors = validateHealth(values, eartags, jakartaToday());
		if (Object.keys(errors).length) return invalid(values, errors);

		const r = await api<{ created_count: number; records: { id: string }[]; transfer: { number: string } | null }>(event, '/v1/health-records', {
			method: 'POST',
			body: healthBody(values, eartags),
			idempotencyKey: idemOf(fd)
		});
		if (!r.ok) return apiInvalid(r, values, HEALTH_ERROR_KEYS);
		const q = new URLSearchParams({ ok: 'health' });
		if (r.data.transfer) q.set('note', `Mutasi otomatis ${r.data.transfer.number} dibuat.`); // TODO(design)
		redirect(303, r.data.records.length === 1 ? `/health/${r.data.records[0].id}?${q}` : `/health?${q}`);
	}
};
