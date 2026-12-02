import { can } from '#lib/auth/can';
import { DATASET_GROUP_LABEL, DATASET_GROUP_ORDER } from '#lib/pengaturan/labels';
import { loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleDatasets } from '#lib/pengaturan/sample';
import type { Dataset } from '#lib/pengaturan/types';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'master.view');
	const r = await loadApi<Dataset[]>(event, '/v1/master-data', () => sampleDatasets(permissions));
	const all = r.data ?? [];
	const groups = DATASET_GROUP_ORDER.map((g) => ({
		key: g,
		title: DATASET_GROUP_LABEL[g] ?? g,
		items: all.filter((d) => d.group === g).map((d) => ({ key: d.key, label: d.label, count: d.count }))
	})).filter((g) => g.items.length > 0);
	// Grup di luar urutan yang dikenal ditampilkan apa adanya (enum tak dikenal).
	for (const g of [...new Set(all.map((d) => d.group))].filter((g) => !DATASET_GROUP_ORDER.includes(g))) {
		groups.push({ key: g, title: g, items: all.filter((d) => d.group === g).map((d) => ({ key: d.key, label: d.label, count: d.count })) });
	}
	// "Diatur di Menu Lain" (DESIGN.md §12.2): tautan ke modul pemilik; hanya yang boleh diakses.
	const elsewhere = [
		{ label: 'Customer', href: '/customers', permission: 'customer.view' },
		{ label: 'Mitra', href: '/partners', permission: 'partner.view' },
		{ label: 'Stok & Persediaan', href: '/feed', permission: 'feed.view' }
	].filter((e) => can(permissions, e.permission));
	return { groups, elsewhere, sample: r.sample, loadError: r.loadError };
};
