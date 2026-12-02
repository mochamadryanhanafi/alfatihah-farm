import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery } from '#lib/server/list';
import { paginateSample } from '#lib/server/sample';
import { fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleRoles, sampleUsers } from '#lib/pengaturan/sample';
import type { Role, User } from '#lib/pengaturan/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'user.view');
	const query = pickQuery(event.url, ['q', 'role_id', 'status', 'sort', 'cursor']);

	const r = await api<User[]>(event, '/v1/users', { query });
	let rows: User[] = [];
	let page: { next_cursor?: string | null; has_more?: boolean; total?: number } = {};
	let summary: { active_count?: number; invited_count?: number; inactive_count?: number } = {};
	let sample = false;
	let loadError: string | null = null;
	if (r.ok) {
		rows = r.data;
		page = (r.page ?? {}) as typeof page;
		summary = (r.summary ?? {}) as typeof summary;
	} else if (isNotImplemented(r)) {
		sample = true;
		const all = sampleUsers();
		const statuses = query.status ? query.status.split(',') : null;
		const sorted = query.sort === '-last_login_at' ? [...all].sort((a, b) => String(b.last_login_at ?? '').localeCompare(String(a.last_login_at ?? ''))) : [...all].sort((a, b) => a.name.localeCompare(b.name, 'id'));
		const p = paginateSample(sorted, {
			q: query.q,
			haystack: (u) => `${u.name} ${u.email}`,
			filter: (u) => (!statuses || statuses.includes(u.status)) && (!query.role_id || u.memberships.some((m) => m.role.id === query.role_id)),
			cursor: query.cursor
		});
		rows = p.items;
		page = p.page;
		summary = {
			active_count: all.filter((u) => u.status === 'active').length,
			invited_count: all.filter((u) => u.status === 'invited').length,
			inactive_count: all.filter((u) => u.status === 'inactive').length
		};
	} else loadError = fromResult(r, () => [] as User[]).loadError;

	// Pilihan role untuk saringan: hanya bila boleh melihat role; kegagalan tidak menjatuhkan halaman.
	let roles: { id: string; name: string }[] = [];
	if (can(permissions, 'role.view')) {
		const rr = await api<Role[]>(event, '/v1/roles');
		if (rr.ok) roles = rr.data.map((x) => ({ id: x.id, name: x.name }));
		else if (isNotImplemented(rr)) roles = sampleRoles().map((x) => ({ id: x.id, name: x.name }));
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
