import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

/** /settings membuka tab pertama yang boleh diakses (DESIGN.md §12). */
export const load: PageServerLoad = async ({ parent }) => {
	const { tabs } = await parent();
	redirect(303, tabs[0].href);
};
