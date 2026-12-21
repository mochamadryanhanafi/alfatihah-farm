import type { RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { LookupItem } from './types';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export interface CostLookups {
	categories: LookupItem[];
	partners: LookupItem[];
	/** Selalu false: data contoh tidak lagi dipakai (sisa kompatibilitas UI). */
	sample: boolean;
}

/** Daftar pilihan formulir Biaya: kategori (finance.view) dan mitra (partner.view). Gagal → daftar kosong. */
export async function loadCostLookups(event: Ev, canPartners: boolean): Promise<CostLookups> {
	const [cats, parts] = await Promise.all([
		api<LookupItem[]>(event, '/v1/lookups/expense-categories'),
		canPartners ? api<LookupItem[]>(event, '/v1/lookups/partners') : Promise.resolve(null)
	]);
	const categories: LookupItem[] = cats.ok ? cats.data : [];
	const partners: LookupItem[] = parts?.ok ? parts.data : [];
	return { categories, partners, sample: false };
}
