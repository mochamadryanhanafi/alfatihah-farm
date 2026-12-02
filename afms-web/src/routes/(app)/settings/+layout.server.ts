import { error } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import { FORBIDDEN_MESSAGE } from '#lib/pengaturan/guard.server';
import { settingsTabs } from '#lib/pengaturan/tabs';

/** Baris tab Pengaturan: hanya tab yang diizinkan. Tanpa satu pun tab → 403. */
export const load: LayoutServerLoad = async ({ parent }) => {
	const { permissions } = await parent();
	const tabs = settingsTabs(permissions);
	if (tabs.length === 0) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return { tabs };
};
