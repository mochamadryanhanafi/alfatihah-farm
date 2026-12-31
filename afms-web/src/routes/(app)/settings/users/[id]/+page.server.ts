import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleUsers } from '#lib/pengaturan/sample';
import { manualLink } from '#lib/pengaturan/invitation';
import type { User } from '#lib/pengaturan/types';
import { loadUserFormData } from '#lib/pengaturan/users.server';
import { parsePasswordReset, parseUser, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'user.view');
	const { id } = event.params;
	const r = await api<User>(event, `/v1/users/${encodeURIComponent(id)}`);
	const l = fromResult(r, () => sampleUsers().find((u) => u.id === id) ?? null);
	if (l.sample && !l.data) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	const { farms } = await event.parent();
	const fd = await loadUserFormData(event, farms);
	return { ...fd, user: l.data, sample: l.sample || fd.sample, loadError: l.loadError, canManage: can(permissions, 'user.manage') };
};

export const actions: Actions = {
	save: async (event) => {
		const values = toValues(await event.request.formData());
		const farmIds = Object.keys(values).filter((k) => k.startsWith('role.')).map((k) => k.slice(5));
		const { errors, body } = parseUser(values, 'edit', farmIds);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, `/v1/users/${encodeURIComponent(event.params.id)}`, { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, ['name', 'email', 'phone', 'memberships']);
		redirect(303, '/settings/users');
	},
	/** Atur ulang kata sandi: kirim tautan atur ulang (disarankan) atau admin menentukan kata sandi. */
	reset: async (event) => {
		const values = toValues(await event.request.formData());
		const { errors, body } = parsePasswordReset(values);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, `/v1/users/${encodeURIComponent(event.params.id)}/reset-password`, { method: 'POST', body });
		if (!r.ok) return failApi(r.error, values, ['password']);
		// `setup_url` adalah rahasia: tidak di-log.
		return { resetDone: true, ...manualLink((r.data as { invitation?: unknown } | undefined)?.invitation) };
	},
	invite: async (event) => {
		const r = await api<{ invitation?: unknown }>(event, `/v1/users/${encodeURIComponent(event.params.id)}/invitation`, { method: 'POST' });
		if (!r.ok) return failApi(r.error, {}, []);
		return { inviteSent: true, ...manualLink(r.data?.invitation) };
	},
	requireChange: async (event) => {
		const r = await api(event, `/v1/users/${encodeURIComponent(event.params.id)}/reset-password`, { method: 'POST', body: { mode: 'require_change' } });
		if (!r.ok) return failApi(r.error, {}, []);
		return { changeRequired: true };
	}
};
