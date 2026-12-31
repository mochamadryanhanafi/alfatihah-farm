import type { BackupItem, BackupOverview } from '#lib/pengaturan/backup';
import { failApi, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { api } from '#lib/server/api';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await requirePermission(event.parent, 'system.backup');
	const r = await loadApi<BackupOverview>(event, '/v1/settings/backups', undefined);
	return { backup: r.data, loadError: r.loadError, now: Date.now() };
};

export const actions: Actions = {
	run: async (event) => {
		const r = await api<BackupItem>(event, '/v1/settings/backups', { method: 'POST' });
		if (!r.ok) return failApi(r.error, {}, []);
		return { started: true };
	}
};
