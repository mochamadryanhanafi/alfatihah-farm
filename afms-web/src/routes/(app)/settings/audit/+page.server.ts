import { can } from '#lib/auth/can';
import { parseListFormat, startExport } from '#lib/impor/export.server';
import { api } from '#lib/server/api';
import { activeFilterCount, pickQuery } from '#lib/server/list';
import { fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import type { AuditLog, User } from '#lib/pengaturan/types';
import { fail } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';

const QUERY = ['q', 'from', 'to', 'actor_id', 'module', 'action', 'cursor'] as const;

export const load: PageServerLoad = async (event) => {
	const { url } = event;
	const permissions = await requirePermission(event.parent, 'audit.view');
	const query = pickQuery(url, QUERY);

	const r = await api<AuditLog[]>(event, '/v1/audit-logs', { query });
	let rows: AuditLog[] = [];
	let page: { next_cursor?: string | null; has_more?: boolean; total?: number } = {};
	const sample = false;
	let loadError: string | null = null;
	if (r.ok) {
		rows = r.data ?? [];
		page = (r.page ?? {}) as typeof page;
	} else {
		// 403/404 → halaman galat; galat lain (termasuk 501) → loadError (tidak disamarkan).
		loadError = fromResult(r).loadError;
	}

	// Pilihan User untuk saringan: hanya bila boleh melihat daftar user; kegagalan tidak menjatuhkan halaman.
	let actors: { id: string; name: string }[] = [];
	if (can(permissions, 'user.view')) {
		const u = await api<User[]>(event, '/v1/users', { query: { limit: 100 } });
		if (u.ok) actors = u.data.map((x) => ({ id: x.id, name: x.name }));
	}

	return { rows, page, sample, loadError, query, filtered: Object.keys(query).filter((k) => k !== 'cursor').length > 0, filterCount: activeFilterCount(query), actors, canExport: can(permissions, 'export.run') };
};

export const actions: Actions = {
	/** Export Excel/CSV: POST /v1/exports resource=audit_logs (07 §6.9). Izin export.run + audit.view ditegakkan API; setiap ekspor dicatat audit. */
	export: async (event) => {
		const format = parseListFormat((await event.request.formData()).get('format'));
		if (!format) return fail(422, { exportError: 'Format tidak didukung untuk data ini.' });
		const filters = pickQuery(event.url, ['q', 'from', 'to', 'actor_id', 'module', 'action']);
		return startExport(event, '/v1/exports', { resource: 'audit_logs', format, ...(Object.keys(filters).length ? { filters } : {}) });
	}
};
