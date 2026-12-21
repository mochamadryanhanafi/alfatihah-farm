import { error, fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { closedPeriods } from '#lib/keuangan/closed.server';
import { requireAny } from '#lib/keuangan/guard';
import type { Expense } from '#lib/keuangan/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent, url } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'finance.view');

	const r = await api<Expense>(event, `/v1/expenses/${encodeURIComponent(params.id)}`);
	if (!r.ok) error(r.error.status || 503, r.error.message, { code: r.error.code });

	const flash = url.searchParams.get('posted') ? 'posted' : url.searchParams.get('updated') ? 'updated' : url.searchParams.get('voided') ? 'voided' : null;
	const closed = await closedPeriods(event, permissions);
	const adjustable = r.data.status === 'posted' && (r.data.allowed_actions.includes('adjust') || closed.includes(r.data.date.slice(0, 7)));
	return { expense: r.data, flash, adjustable };
};

const REASON_REQUIRED = 'Alasan wajib diisi (minimal 5 karakter).';
const REASON_TOO_LONG = 'Alasan maksimal 500 karakter.';

export const actions: Actions = {
	/** Void biaya manual (kontrak 07 §6.15). Tombolnya hanya muncul bila `allowed_actions` memuat `void`. */
	void: async (event) => {
		const fd = await event.request.formData();
		const reason = String(fd.get('reason') ?? '').trim();
		const version = Number(fd.get('version'));
		if (reason.length < 5) return fail(422, { reason, error: REASON_REQUIRED, banner: null as string | null });
		if (reason.length > 500) return fail(422, { reason, error: REASON_TOO_LONG, banner: null as string | null });

		const r = await api<Expense>(event, `/v1/expenses/${encodeURIComponent(event.params.id)}/void`, {
			method: 'POST',
			body: { reason, version },
			idempotencyKey: String(fd.get('idem') ?? '') || undefined
		});
		if (!r.ok) {
			const msg = r.error.status === 501 ? 'Pembatalan biaya belum tersedia di server. Data belum diubah.' : r.error.message;
			const fieldMsg = r.error.fields.find((f) => f.field === 'reason')?.message ?? null;
			return fail(r.error.status === 0 ? 503 : r.error.status || 500, { reason, error: fieldMsg, banner: msg });
		}
		redirect(303, `/costs/${event.params.id}?voided=1`);
	}
};
