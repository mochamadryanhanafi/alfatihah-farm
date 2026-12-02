import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { checkReason, nullIfBlank, parseSignedAmount } from '#lib/keuangan/act';
import { apiFailure, readForm, validationFailure } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import { jakartaToday } from '#lib/keuangan/period';
import type { Adjustment } from '#lib/keuangan/types';

const KINDS = ['expense_correction', 'revenue_correction'];
const FIELDS = ['kind', 'source_id', 'effective_date', 'amount_delta', 'description', 'reason'] as const;

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireAny(permissions, 'period.adjust');
	const q = event.url.searchParams;
	const kind = KINDS.includes(q.get('kind') ?? '') ? (q.get('kind') as string) : '';
	return {
		today: jakartaToday(),
		// Titik masuk: tombol "Ajukan Adjustment" di Biaya (allowed_actions memuat `adjust`) mengisi dokumen sumber.
		values: { kind, source_id: q.get('source_id') ?? '', effective_date: '', amount_delta: '', description: '', reason: '' },
		sourceNumber: q.get('source_number') ?? '',
		idem: crypto.randomUUID()
	};
};

export const actions: Actions = {
	default: async (event) => {
		const f = await readForm(event);
		const values = f.values(FIELDS);
		const errors: Record<string, string> = {};
		const delta = parseSignedAmount(values.amount_delta);
		// Pesan dari kontrak 07 §6.6.
		if (!KINDS.includes(values.kind)) errors.kind = 'Jenis adjustment wajib dipilih.';
		if (!values.source_id.trim()) errors.source_id = 'Dokumen sumber wajib dipilih.';
		if (delta === null || delta === 0) errors.amount_delta = 'Nominal koreksi tidak boleh 0.';
		const reason = checkReason(values.reason);
		if (reason) errors.reason = reason;
		if (Object.keys(errors).length) return validationFailure(errors, values);

		const r = await api<Adjustment>(event, '/v1/adjustments', {
			method: 'POST',
			body: {
				kind: values.kind,
				source_id: values.source_id.trim(),
				...(values.effective_date.trim() ? { effective_date: values.effective_date.trim() } : {}),
				amount_delta: delta,
				description: nullIfBlank(values.description),
				reason: values.reason.trim()
			},
			idempotencyKey: f.idem
		});
		if (!r.ok) return apiFailure(r.error, values);
		redirect(303, '/period-locks/adjustments?adjusted=1');
	}
};
