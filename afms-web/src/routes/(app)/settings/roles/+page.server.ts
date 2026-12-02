import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery } from '#lib/server/list';
import { failApi, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleRoles } from '#lib/pengaturan/sample';
import type { Role } from '#lib/pengaturan/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'role.view');
	const query = pickQuery(event.url, ['q']);
	const r = await api<Role[]>(event, '/v1/roles', { query });
	let roles: Role[] = [];
	let sample = false;
	let loadError: string | null = null;
	if (r.ok) roles = r.data;
	else if (isNotImplemented(r)) {
		sample = true;
		const q = query.q?.trim().toLowerCase();
		roles = sampleRoles().filter((x) => !q || x.name.toLowerCase().includes(q));
	} else loadError = fromResult(r, () => [] as Role[]).loadError;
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
