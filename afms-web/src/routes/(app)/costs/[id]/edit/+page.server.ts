import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { COST_FIELDS, costBody, mapCostError, validateCost, type CostValues } from '#lib/keuangan/form';
import { requireAny } from '#lib/keuangan/guard';
import { loadCostLookups } from '#lib/keuangan/lookups.server';
import type { Expense } from '#lib/keuangan/types';

function toValues(e: Expense): CostValues {
	return {
		date: e.date,
		category_id: e.category.id,
		amount: String(e.amount),
		description: e.description ?? '',
		eartag: e.allocation.livestock?.eartag ?? '',
		partner_id: e.allocation.partner?.id ?? ''
	};
}

/** Alasan biaya tidak dapat diubah (kalimat dari kontrak 06 §5.1 `PATCH`), atau `null` bila boleh. */
function blockedReason(e: Expense): string | null {
	if (e.allowed_actions.includes('edit')) return null;
	if (e.source === 'system') return `Biaya ini dibuat otomatis oleh sistem (${e.source_ref ?? '—'}) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.`;
	if (e.status === 'void') return 'Biaya yang sudah dibatalkan tidak dapat diubah.';
	return 'Anda tidak dapat mengubah biaya ini.';
}

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'finance.manage');

	const r = await api<Expense>(event, `/v1/expenses/${encodeURIComponent(params.id)}`);
	if (!r.ok) error(r.error.status || 503, r.error.message, { code: r.error.code });

	const lookups = await loadCostLookups(event, can(permissions, 'partner.view'));
	const values = toValues(r.data);
	return { expense: r.data, values, orig: JSON.stringify(values), blocked: blockedReason(r.data), ...lookups };
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const str = (k: string) => String(fd.get(k) ?? '');
		const values = Object.fromEntries(COST_FIELDS.map((f) => [f, str(f)])) as CostValues;
		const id = event.params.id;

		const errors = validateCost(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		// PATCH parsial: kirim hanya field yang berubah (kontrak 06 §5.1); `version` wajib.
		let orig: Partial<CostValues> = {};
		try {
			orig = JSON.parse(str('orig')) as Partial<CostValues>;
		} catch {
			/* tanpa pembanding: kirim semua */
		}
		const full = costBody(values);
		const origBody = Object.keys(orig).length ? costBody({ ...values, ...orig } as CostValues) : {};
		const changed = Object.fromEntries(Object.entries(full).filter(([k, v]) => !(k in origBody) || origBody[k] !== v));
		if (Object.keys(changed).length === 0) redirect(303, `/costs/${id}`);

		const r = await api<Expense>(event, `/v1/expenses/${encodeURIComponent(id)}`, {
			method: 'PATCH',
			body: { version: Number(str('version')), ...changed }
		});
		if (!r.ok) {
			const m = mapCostError(r.error);
			return fail(r.error.status === 0 ? 503 : r.error.status || 500, { values, errors: m.fields, banner: m.banner, extra: m.extra });
		}
		redirect(303, `/costs/${id}?updated=1`);
	}
};
