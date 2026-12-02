import { loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleSystem } from '#lib/pengaturan/sample';
import type { SystemInfo } from '#lib/pengaturan/types';
import pkg from '../../../../../package.json';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await requirePermission(event.parent, 'system.view');
	const r = await loadApi<SystemInfo>(event, '/v1/settings/system', sampleSystem);
	// `web_version` selalu null dari API: web mengisi versinya sendiri (kontrak §6.1.5).
	return { info: r.data, sample: r.sample, loadError: r.loadError, webVersion: pkg.version as string };
};
