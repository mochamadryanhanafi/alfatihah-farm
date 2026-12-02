// Simpan Customer (POST/PATCH /v1/customers). Pesan galat API diteruskan apa adanya; sukses → alihkan ke Detail Customer.
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { forbid } from '../load.server';
import { CUSTOMER_FIELDS, customerBody, type CustomerErrors, type CustomerValues } from './customer-form';
import { permissionsOf } from './form.server';

export async function saveCustomer(event: RequestEvent, mode: 'create' | 'edit') {
	if (!can(await permissionsOf(event), 'customer.manage')) forbid();
	const fd = await event.request.formData();
	const str = (k: string) => String(fd.get(k) ?? '');
	const values = { ...Object.fromEntries(CUSTOMER_FIELDS.map((f) => [f, str(f)])), is_active: fd.get('is_active') === 'on' } as CustomerValues;
	const vRaw = str('version');
	const version = /^\d+$/.test(vRaw) ? Number(vRaw) : undefined;

	const r =
		mode === 'create'
			? await api<{ id: string }>(event, '/v1/customers', { method: 'POST', body: customerBody(values), idempotencyKey: str('idem') || undefined })
			: await api<{ id: string }>(event, `/v1/customers/${encodeURIComponent(event.params.id ?? '')}`, { method: 'PATCH', body: customerBody(values, version) });

	if (!r.ok) {
		const errors: CustomerErrors = {};
		for (const f of r.error.fields) if (!(f.field in errors)) (errors as Record<string, string>)[f.field] = f.message;
		// Pesan umum dari API apa adanya (mis. 409 stale_version); galat field tampil di bawah field terkait.
		return fail(r.error.status === 0 ? 503 : r.error.status || 500, { values, errors, banner: r.error.message, code: r.error.code });
	}
	redirect(303, `/customers/${encodeURIComponent(r.data.id)}?disimpan=1`);
}
