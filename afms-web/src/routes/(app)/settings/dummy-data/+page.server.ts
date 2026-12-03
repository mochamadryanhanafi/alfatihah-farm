import { requirePermission } from '#lib/pengaturan/guard.server';
import { listDummy } from '#lib/server/dummy';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await requirePermission(event.parent, 'system.view');
	return { listing: await listDummy(event) };
};
