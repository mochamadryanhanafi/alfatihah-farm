import { redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { apiFailure, readForm } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import { emptyPartner, PARTNER_FIELDS, partnerBody, type PartnerValues } from '#lib/keuangan/partner-form';
import type { Partner } from '#lib/keuangan/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireAny(permissions, 'partner.manage');
	return { values: emptyPartner(), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load menolak akun tanpa partner.manage.
		const f = await readForm(event);
		const values = f.values(PARTNER_FIELDS) as PartnerValues;
		// Validasi (nama, skema, telepon, email, rekening …) ditegakkan API; semua galat field kembali sekaligus.
		const r = await api<Partner>(event, '/v1/partners', { method: 'POST', body: partnerBody(values, { includeScheme: true }), idempotencyKey: f.idem });
		if (!r.ok) return apiFailure(r.error, values);
		redirect(303, `/partners/${r.data.id}?created=1`);
	}
};
