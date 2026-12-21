import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';
import { failApi, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import type { Role } from '#lib/pengaturan/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'role.view');
	const query = pickQuery(event.url, ['q']);
	const r = await api<Role[]>(event, '/v1/roles', { query });
	let roles: Role[] = [];
	const sample = false;
	let loadError: string | null = null;
	if (r.ok) roles = r.data ?? [];
	else loadError = fromResult(r).loadError;
	return { roles, sample, loadError, query, canManage: can(permissions, 'role.manage') };
};

export const actions: Actions = {
	delete: async (event) => {
		const fd = await event.request.formData();
		const r = await api(event, `/v1/roles/${encodeURIComponent(String(fd.get('id') ?? ''))}`, { method: 'DELETE' });
		if (!r.ok) return failApi(r.error, {}, []);
		return { deleted: true };
	}
};
