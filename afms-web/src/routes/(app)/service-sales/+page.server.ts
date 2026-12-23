import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadList } from '#lib/penjualan/load.server';
import { sampleServices } from '#lib/penjualan/sample';
import type { LegacyServiceNote, ServiceRow, ServiceSummary } from '#lib/penjualan/types';
import { api } from '#lib/server/api';
import type { PageInfo } from '#lib/server/list';

export const load: PageServerLoad = async (event) => {
	const raw = event.url.searchParams.get('kind');
	const kind = raw === 'fertilizer' ? 'fertilizer' : 'aqiqah';
	const result = await loadList<ServiceRow, ServiceSummary>(event, {
		permission: 'sales.view',
		path: '/v1/services',
		allowed: ['cursor', 'q'],
		fixed: { kind },
		sample: (perms, q) => sampleServices(perms, kind, q)
	});

	// Kartu bersyarat "Riwayat Sebelum Digabung ke Sales Order" (DESIGN.md §9.3): GET /v1/legacy-service-notes (hanya baca).
	// Kegagalan memuat tidak menjatuhkan halaman utama; tanpa catatan lama kartu tidak tampil.
	let legacy: { rows: LegacyServiceNote[]; page: PageInfo; error: string | null } = { rows: [], page: {}, error: null };
	if (!result.sample) {
		const q = result.query.q;
		const cursor = event.url.searchParams.get('lc') ?? undefined;
		const r = await api<LegacyServiceNote[]>(event, '/v1/legacy-service-notes', { query: { kind, q, cursor } });
		if (r.ok) legacy = { rows: r.data, page: (r.page as PageInfo) ?? {}, error: null };
		else if (r.error.status !== 501) legacy = { rows: [], page: {}, error: r.error.message };
	}
	// Nama, satuan, dan harga jasa diatur di Master Data `sales-services`.
	const canSetServices = can(result.permissions, 'master.view') && can(result.permissions, 'master.manage');
	return { ...result, kind, canSetServices, canSeeMoney: can(result.permissions, 'finance.view'), legacy, legacyCursor: event.url.searchParams.get('lc') };
};
