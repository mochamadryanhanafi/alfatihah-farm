import { error, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { apiFailure, readForm, versionOf } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import { PARTNER_FIELDS, partnerBody, partnerValues, type PartnerValues } from '#lib/keuangan/partner-form';
import type { Partner } from '#lib/keuangan/types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'partner.manage');

	const r = await api<Partner>(event, `/v1/partners/${encodeURIComponent(params.id)}`);
	if (!r.ok) error(r.error.status || 503, r.error.message, { code: r.error.code });
	const values = partnerValues(r.data);
	return { partner: r.data, values, orig: JSON.stringify(values), version: r.data.version };
};

export const actions: Actions = {
	default: async (event) => {
		const f = await readForm(event);
		const values = f.values(PARTNER_FIELDS) as PartnerValues;
		const id = event.params.id;

		// PATCH parsial: hanya field yang berubah (kontrak 07 §6.14.1; skema ditolak bila ada kontrak aktif).
		let orig: Partial<PartnerValues> = {};
		try {
			orig = JSON.parse(f.str('orig')) as Partial<PartnerValues>;
		} catch {
			/* tanpa pembanding: kirim semua */
		}
		const full = partnerBody(values, { includeScheme: true });
		const hasOrig = Object.keys(orig).length > 0;
		const origBody = hasOrig ? partnerBody({ ...values, ...orig }, { includeScheme: true }) : {};
		const changed = Object.fromEntries(Object.entries(full).filter(([k, v]) => !(k in origBody) || JSON.stringify(origBody[k]) !== JSON.stringify(v)));
		if (hasOrig && Object.keys(changed).length === 0) redirect(303, `/partners/${id}`);

		const r = await api<Partner>(event, `/v1/partners/${encodeURIComponent(id)}`, {
			method: 'PATCH',
			body: { version: versionOf(f), ...changed }
		});
		if (!r.ok) return apiFailure(r.error, values);
		redirect(303, `/partners/${id}?updated=1`);
	}
};
