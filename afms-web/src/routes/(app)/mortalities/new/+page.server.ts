import { redirect, type RequestEvent } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { jakartaToday } from '#lib/kandang/formkit';
import { requirePermission } from '#lib/ternak/load.server';
import { apiInvalid, farmAccess, idemOf, invalid, uploadOptional } from '#lib/ternakform/action.server';
import { emptyMortality, MORTALITY_ERROR_KEYS, MORTALITY_FIELDS, mortalityBody, readValues, validateMortality } from '#lib/ternakform/forms';

/** 💰 harga/kg bawaan hanya bila API mengirimnya (finance.view atau mortality.approve); selain itu field tidak dirender & tidak dikirim. */
async function defaultPrice(event: RequestEvent): Promise<number | null> {
	const r = await api<{ price_per_kg_amount?: number }>(event, '/v1/mortalities/defaults');
	return r.ok && typeof r.data?.price_per_kg_amount === 'number' ? r.data.price_per_kg_amount : null;
}

/** Catat Kematian (AFMS-118, POST /v1/mortalities). Aksi tidak dapat dibatalkan dari aplikasi; ternak langsung `dead` + catatan keluar otomatis. */
export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions, farm } = await parent();
	requirePermission(permissions, 'mortality.manage');
	const today = jakartaToday();
	const values = emptyMortality(today);
	if (farm.employee) {
		values.officer_id = farm.employee.id;
		values.officer_id__label = farm.employee.name;
	}
	values.eartag = (url.searchParams.get('eartag') ?? '').trim().toUpperCase();
	return { values, idem: crypto.randomUUID(), today, defaultPrice: await defaultPrice(event) };
};

export const actions: Actions = {
	default: async (event) => {
		await farmAccess(event, 'mortality.manage');
		const showPrice = (await defaultPrice(event)) !== null;
		const fd = await event.request.formData();
		const values = readValues(fd, MORTALITY_FIELDS);
		values.eartag = values.eartag.toUpperCase();
		if (!showPrice) values.price_per_kg = '';

		const errors = validateMortality(values, { today: jakartaToday(), showPrice });
		if (Object.keys(errors).length) return invalid(values, errors);

		const up = await uploadOptional(event, fd, 'mortality_proof');
		if (up.error) return invalid(values, { photo_upload_id: up.error });

		const r = await api<{ id: string }>(event, '/v1/mortalities', { method: 'POST', body: mortalityBody(values, { showPrice }, up.id), idempotencyKey: idemOf(fd) });
		if (!r.ok) return apiInvalid(r, values, MORTALITY_ERROR_KEYS);
		redirect(303, `/mortalities/${r.data.id}?ok=mortality`);
	}
};
