import type { PageServerLoad } from './$types';
import { loadCustomerOptions, loadList } from '#lib/penjualan/load.server';
import { sampleWeighNotes } from '#lib/penjualan/sample';
import type { WeighNote, WeighNoteSummary } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const result = await loadList<WeighNote, WeighNoteSummary>(event, {
		permission: 'sales.view',
		path: '/v1/weigh-notes',
		allowed: ['cursor', 'q', 'period', 'from', 'to', 'status', 'customer_id'],
		sample: (perms, q, today) => sampleWeighNotes(perms, q, today)
	});
	const customers = await loadCustomerOptions(event, result.permissions);
	return { ...result, customers };
};
