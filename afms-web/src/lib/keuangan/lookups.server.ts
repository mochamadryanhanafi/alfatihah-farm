import type { RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { sampleExpenseCategories, samplePartnerLookup } from './sample';
import type { LookupItem } from './types';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export interface CostLookups {
	categories: LookupItem[];
	partners: LookupItem[];
	/** Salah satu daftar berasal dari data contoh (lookup 501) — tampilkan catatan di formulir. */
	sample: boolean;
}

/** Daftar pilihan formulir Biaya: kategori (finance.view) dan mitra (partner.view). 501 → contoh. */
export async function loadCostLookups(event: Ev, canPartners: boolean): Promise<CostLookups> {
	const [cats, parts] = await Promise.all([
		api<LookupItem[]>(event, '/v1/lookups/expense-categories'),
		canPartners ? api<LookupItem[]>(event, '/v1/lookups/partners') : Promise.resolve(null)
	]);
	let sample = false;
	let categories: LookupItem[] = [];
	if (cats.ok) categories = cats.data;
	else if (isNotImplemented(cats)) {
		categories = sampleExpenseCategories();
		sample = true;
	}
	let partners: LookupItem[] = [];
	if (parts) {
		if (parts.ok) partners = parts.data;
		else if (isNotImplemented(parts)) {
			partners = samplePartnerLookup();
			sample = true;
		}
	}
	return { categories, partners, sample };
}
