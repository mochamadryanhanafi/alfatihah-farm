import { senderBody, SENDER_FIELDS, type EmailSettings } from '#lib/pengaturan/email';
import { failApi, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { isOn, toValues } from '#lib/pengaturan/validate';
import { api } from '#lib/server/api';
import type { Actions, PageServerLoad } from './$types';

const PATH = '/v1/settings/email';

export const load: PageServerLoad = async (event) => {
	await requirePermission(event.parent, 'system.email');
	const r = await loadApi<EmailSettings>(event, PATH, undefined);
	return { email: r.data, loadError: r.loadError };
};

// Password tidak pernah dikembalikan ke browser, jadi `values` selalu kosong; isian lain tetap ada di form.
export const actions: Actions = {
	sender: async (event) => {
		const r = await api<EmailSettings>(event, PATH, { method: 'PUT', body: senderBody(toValues(await event.request.formData())) });
		if (!r.ok) return failApi(r.error, {}, SENDER_FIELDS);
		return { done: 'sender' as const };
	},
	policy: async (event) => {
		const v = toValues(await event.request.formData());
		const body = { require_first_login: isOn(v.require_first_login), require_change_code: isOn(v.require_change_code), current_password: v.current_password ?? '' };
		const r = await api<EmailSettings>(event, PATH, { method: 'PATCH', body });
		if (!r.ok) return failApi({ ...r.error, fields: r.error.fields.map((f) => ({ ...f, field: `policy_${f.field}` })) }, {}, ['policy_current_password']);
		return { done: 'policy' as const };
	},
	test: async (event) => {
		const v = toValues(await event.request.formData());
		const r = await api<EmailSettings>(event, `${PATH}/test`, { method: 'POST', body: { to: v.to ?? '' } });
		if (!r.ok) return failApi(r.error, {}, ['to']);
		return { done: 'test' as const };
	}
};
