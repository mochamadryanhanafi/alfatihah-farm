import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';
import { fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import type { Role, User } from '#lib/pengaturan/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'user.view');
	const query = pickQuery(event.url, ['q', 'role_id', 'status', 'sort', 'cursor']);

	const r = await api<User[]>(event, '/v1/users', { query });
	let rows: User[] = [];
	let page: { next_cursor?: string | null; has_more?: boolean; total?: number } = {};
	let summary: { active_count?: number; invited_count?: number; inactive_count?: number } = {};
	const sample = false;
	let loadError: string | null = null;
	if (r.ok) {
		rows = r.data ?? [];
		page = (r.page ?? {}) as typeof page;
		summary = (r.summary ?? {}) as typeof summary;
	} else loadError = fromResult(r).loadError;

	// Pilihan role untuk saringan: hanya bila boleh melihat role; kegagalan tidak menjatuhkan halaman.
	let roles: { id: string; name: string }[] = [];
	if (can(permissions, 'role.view')) {
		const rr = await api<Role[]>(event, '/v1/roles');
		if (rr.ok) roles = rr.data.map((x) => ({ id: x.id, name: x.name }));
	}

	return {
		rows,
		page,
		summary,
		sample,
		loadError,
		query,
		roles,
		filtered: Object.keys(query).some((k) => k !== 'cursor' && k !== 'sort'),
		canManage: can(permissions, 'user.manage'),
		canSeeRoles: can(permissions, 'role.view')
	};
};
