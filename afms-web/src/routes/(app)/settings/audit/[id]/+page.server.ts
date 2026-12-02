import { error } from '@sveltejs/kit';
import { fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleAuditAll } from '#lib/pengaturan/sample';
import type { AuditLog } from '#lib/pengaturan/types';
import { api } from '#lib/server/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'audit.view');
	const id = event.params.id;
	const r = await api<AuditLog>(event, `/v1/audit-logs/${encodeURIComponent(id)}`);
	const l = fromResult(r, () => sampleAuditAll(permissions).find((a) => a.id === id) ?? null);
	if (l.sample && !l.data) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	return { log: l.data, sample: l.sample, loadError: l.loadError };
};
