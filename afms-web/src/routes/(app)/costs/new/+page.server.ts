import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { COST_FIELDS, costBody, emptyCost, mapCostError, validateCost, type CostValues } from '#lib/keuangan/form';
import { requireAny } from '#lib/keuangan/guard';
import { loadCostLookups } from '#lib/keuangan/lookups.server';
import { jakartaToday } from '#lib/keuangan/period';
import type { Expense } from '#lib/keuangan/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireAny(permissions, 'finance.manage');
	const lookups = await loadCostLookups(event, can(permissions, 'partner.view'));
	// Satu kunci per percobaan form; dibuat ulang di klien saat isian berubah (KONV §7).
	return { values: emptyCost(jakartaToday()), idem: crypto.randomUUID(), ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load sudah menolak akun tanpa finance.manage.
		const fd = await event.request.formData();
		const str = (k: string) => String(fd.get(k) ?? '');
		const values = Object.fromEntries(COST_FIELDS.map((f) => [f, str(f)])) as CostValues;

		// Validasi saat simpan: semua galat sekaligus, pesan persis dari kontrak.
		const errors = validateCost(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		const r = await api<Expense>(event, '/v1/expenses', {
			method: 'POST',
			body: costBody(values),
			idempotencyKey: str('idem') || undefined
		});
		if (!r.ok) {
			const m = mapCostError(r.error);
			return fail(r.error.status === 0 ? 503 : r.error.status || 500, { values, errors: m.fields, banner: m.banner, extra: m.extra });
		}
		redirect(303, `/costs/${r.data.id}?posted=1`);
	}
};
