import { error, redirect } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { loadPermissionCatalog } from '#lib/pengaturan/roles.server';
import { sampleRoles } from '#lib/pengaturan/sample';
import type { Role } from '#lib/pengaturan/types';
import { parseRole, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'role.view');
	const { id } = event.params;
	const r = await api<Role>(event, `/v1/roles/${encodeURIComponent(id)}`);
	const l = fromResult(r, () => sampleRoles().find((x) => x.id === id) ?? null);
	if (l.sample && !l.data) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	const cat = await loadPermissionCatalog(event, permissions);
	return {
		role: l.data,
		catalog: cat.catalog,
		sample: l.sample || cat.sample,
		loadError: l.loadError ?? cat.loadError,
		canManage: can(permissions, 'role.manage') && Boolean(l.data?.allowed_actions.includes('edit'))
	};
};

export const actions: Actions = {
	default: async (event) => {
		const fd = await event.request.formData();
		const values = toValues(fd);
		const perms = fd.getAll('perm').filter((p): p is string => typeof p === 'string');
		const { errors, body } = parseRole(values, 'edit', perms);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api(event, `/v1/roles/${encodeURIComponent(event.params.id)}`, { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, ['name', 'description', 'home_variant']);
		redirect(303, '/settings/roles');
	}
};
