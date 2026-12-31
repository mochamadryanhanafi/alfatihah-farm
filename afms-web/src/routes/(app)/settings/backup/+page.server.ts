import type { BackupItem, BackupOverview } from '#lib/pengaturan/backup';
import { failApi, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { toValues } from '#lib/pengaturan/validate';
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
	},
	drive: async (event) => {
		const v = toValues(await event.request.formData());
		const body = { url: v.url ?? '', secret: v.secret ?? '', current_password: v.current_password ?? '' };
		const r = await api<BackupOverview>(event, '/v1/settings/backups/drive', { method: 'PUT', body });
		// Kunci dan password tidak dikembalikan ke browser.
		if (!r.ok) return failApi(r.error, {}, ['url', 'secret', 'current_password']);
		return { driveSaved: true };
	}
};
