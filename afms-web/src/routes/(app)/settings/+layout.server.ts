import { error } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import { FORBIDDEN_MESSAGE } from '#lib/pengaturan/guard.server';
import { settingsTabs } from '#lib/pengaturan/tabs';

/** Halaman Pengaturan yang diizinkan (dipakai pengalihan /settings). Tanpa satu pun → 403. */
export const load: LayoutServerLoad = async ({ parent }) => {
	const { permissions } = await parent();
	const tabs = settingsTabs(permissions);
	if (tabs.length === 0) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return { tabs };
};
