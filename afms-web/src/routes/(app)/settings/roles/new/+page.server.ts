import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, FORBIDDEN_MESSAGE, requirePermission } from '#lib/pengaturan/guard.server';
import { loadPermissionCatalog } from '#lib/pengaturan/roles.server';
import { parseRole } from '#lib/pengaturan/validate';
import { toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'role.view');
	if (!can(permissions, 'role.manage')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return loadPermissionCatalog(event, permissions);
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = toValues(fd);
		const perms = fd.getAll('perm').filter((p): p is string => typeof p === 'string');
		const { errors, body } = parseRole(values, 'create', perms);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, '/v1/roles', { method: 'POST', body });
		if (!r.ok) return failApi(r.error, values, ['name', 'code', 'description', 'home_variant']);
		redirect(303, '/settings/roles');
	}
};
