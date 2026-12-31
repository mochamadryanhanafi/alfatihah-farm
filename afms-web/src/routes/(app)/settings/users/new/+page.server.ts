import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, FORBIDDEN_MESSAGE, requirePermission } from '#lib/pengaturan/guard.server';
import { manualLink } from '#lib/pengaturan/invitation';
import type { User } from '#lib/pengaturan/types';
import { loadUserFormData } from '#lib/pengaturan/users.server';
import { parseUser, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'user.view');
	if (!can(permissions, 'user.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	const { farms } = await event.parent();
	return loadUserFormData(event, farms);
};

export const actions: Actions = {
	default: async (event) => {
		const values = toValues(await event.request.formData());
		const farmIds = Object.keys(values).filter((k) => k.startsWith('role.')).map((k) => k.slice(5));
		const { errors, body } = parseUser(values, 'create', farmIds);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api<User>(event, '/v1/users', { method: 'POST', body });
		if (!r.ok) return failApi(r.error, values, ['name', 'email', 'phone', 'password', 'memberships']);
		const link = manualLink(r.extra?.invitation);
		if (link.setupUrl) return { created: r.data.id, ...link }; // hanya tampil sekali, jadi jangan dialihkan
		redirect(303, '/settings/users');
	}
};
