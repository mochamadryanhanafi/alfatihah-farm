// DATA CONTOH (fiktif) — dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan).
// Berkas JSON di ./sample disalin dari dummy-data/06-keuangan-tim-laporan (badan respons API persis); yang
// tanpa padanan di sana (periode, klaim, settlement) dibuat kecil dari bentuk di kontrak 06/07.
// Meniru server: field 💰 dihilangkan untuk akun tanpa `finance.view` (pruneByPermissions).
import { can } from '#lib/auth/can';
import { paginateSample } from '#lib/server/sample';
import { inPeriod, type FinancePeriod } from './period';
import type {
	AccountingPeriod,
	ClaimSummary,
	ListResult,
	LedgerSummary,
	LookupItem,
	Partner,
	PartnerClaim,
	PartnerContract,
	PartnerLedgerEntry,
	PartnerLivestock,
	PartnerSummary,
	PeriodSummary,
	ProfitabilityRow,
	ProfitabilitySummary,
	Revenue,
	RevenueSummary,
	Settlement,
	SettlementSummary
} from './types';

import categories from './sample/lookups.expense-categories.json';
import partnerLookup from './sample/lookups.partners.json';
import partnersList from './sample/partners.list.json';
import hasanGet from './sample/partners.get.pak-hasan.json';
import yusufGet from './sample/partners.get.pak-yusuf.json';
import ratnaGet from './sample/partners.get.ibu-ratna.json';
import hasanContracts from './sample/partners.contracts.pak-hasan.json';
import yusufContracts from './sample/partners.contracts.pak-yusuf.json';
import ratnaContracts from './sample/partners.contracts.ibu-ratna.json';
import hasanLedger from './sample/partners.ledger.pak-hasan.json';
import yusufLedger from './sample/partners.ledger.pak-yusuf.json';
import ratnaLedger from './sample/partners.ledger.ibu-ratna.json';
import hasanLivestock from './sample/partners.livestock.pak-hasan.json';
import yusufLivestock from './sample/partners.livestock.pak-yusuf.json';
import ratnaLivestock from './sample/partners.livestock.ibu-ratna.json';
import claims from './sample/partners.claims.sample.json';
import settlements from './sample/partners.settlements.sample.json';
import revenuesAll from './sample/revenues.list.all.json';
import profitPen from './sample/profitability.get.pen.json';
import profitProduct from './sample/profitability.get.product.json';
import profitEmpty from './sample/profitability.get.empty.json';
import periodLocks from './sample/period-locks.list.json';

const clone = <T>(v: T): T => structuredClone(v);
const money = (permissions: readonly string[]) => can(permissions, 'finance.view');

export function sampleExpenseCategories(): LookupItem[] {
	return clone(categories.data) as LookupItem[];
}

export function samplePartnerLookup(): LookupItem[] {
	return clone(partnerLookup.data) as LookupItem[];
}

// --- Mitra -------------------------------------------------------------------------------------

const PARTNER_FILES = {
	'01930000-0000-7000-8000-000000004001': { get: yusufGet, contracts: yusufContracts, ledger: yusufLedger, livestock: yusufLivestock },
	'01930000-0000-7000-8000-000000004002': { get: hasanGet, contracts: hasanContracts, ledger: hasanLedger, livestock: hasanLivestock },
	'01930000-0000-7000-8000-000000050301': { get: ratnaGet, contracts: ratnaContracts, ledger: ratnaLedger, livestock: ratnaLivestock }
} as const;

function prunePartner(p: Partner, permissions: readonly string[]): Partner {
	if (money(permissions)) return p;
	delete p.liability_amount;
	if (p.position) delete p.position.liability_amount;
	if (p.allowed_actions) p.allowed_actions = p.allowed_actions.filter((a) => a !== 'view_ledger');
	return p;
}

export function samplePartners(
	permissions: readonly string[],
	opts: { q?: string; status?: string; cursor?: string }
): { items: Partner[]; page: ListResult<Partner>['page']; summary: PartnerSummary; filteredTotal: number } {
	const all = clone(partnersList.data) as Partner[];
	const r = paginateSample(all, {
		q: opts.q,
		haystack: (p) => `${p.name} ${p.pic_name ?? ''}`,
		filter: (p) => !opts.status || p.status === opts.status,
		cursor: opts.cursor
	});
	const summary = clone(partnersList.summary) as PartnerSummary;
	if (!money(permissions)) delete summary.liability_amount;
	return { items: r.items.map((p) => prunePartner(p, permissions)), page: r.page, summary, filteredTotal: r.filteredTotal };
}

export function samplePartner(id: string, permissions: readonly string[]): Partner | null {
	const f = PARTNER_FILES[id as keyof typeof PARTNER_FILES];
	return f ? prunePartner(clone(f.get.data) as Partner, permissions) : null;
}

export function samplePartnerContracts(id: string): ListResult<PartnerContract> | null {
	const f = PARTNER_FILES[id as keyof typeof PARTNER_FILES];
	return f ? (clone({ data: f.contracts.data, page: f.contracts.page, summary: undefined }) as ListResult<PartnerContract>) : null;
}

export function samplePartnerLivestock(id: string): ListResult<PartnerLivestock> | null {
	const f = PARTNER_FILES[id as keyof typeof PARTNER_FILES];
	return f ? (clone({ data: f.livestock.data, page: f.livestock.page, summary: undefined }) as ListResult<PartnerLivestock>) : null;
}

export function samplePartnerLedger(id: string): ListResult<PartnerLedgerEntry, LedgerSummary> | null {
	const f = PARTNER_FILES[id as keyof typeof PARTNER_FILES];
	return f ? (clone(f.ledger) as ListResult<PartnerLedgerEntry, LedgerSummary>) : null;
}

const HASAN = '01930000-0000-7000-8000-000000004002';

/** Contoh klaim hanya untuk satu mitra contoh (Pak Hasan); mitra lain kosong. */
export function samplePartnerClaims(id: string, permissions: readonly string[]): ListResult<PartnerClaim, ClaimSummary> {
	const r = clone(claims) as ListResult<PartnerClaim, ClaimSummary>;
	if (id !== HASAN) return { data: [], page: { next_cursor: null, has_more: false, total: 0 }, summary: { open_count: 0, open_amount: 0 } };
	if (!money(permissions)) {
		for (const c of r.data) delete c.amount;
		delete r.summary.open_amount;
	}
	return r;
}

export function samplePartnerSettlements(id: string): ListResult<Settlement, SettlementSummary> {
	if (id !== HASAN) return { data: [], page: { next_cursor: null, has_more: false, total: 0 }, summary: { outstanding_amount: 0 } };
	return clone(settlements) as ListResult<Settlement, SettlementSummary>;
}

// --- Pendapatan --------------------------------------------------------------------------------

/** Meniru server: `summary` mengikuti `period` dan `q`, TIDAK mengikuti `status` (kontrak 06 §5.2). */
export function sampleRevenues(opts: {
	q?: string;
	status?: string;
	period: FinancePeriod;
	from?: string;
	to?: string;
	today: string;
	cursor?: string;
}): { items: Revenue[]; page: ListResult<Revenue>['page']; summary: RevenueSummary; filteredTotal: number } {
	const all = clone(revenuesAll.data) as Revenue[];
	const hay = (r: Revenue) => `${r.number} ${r.party_name} ${r.description ?? ''} ${r.invoice?.number ?? ''}`;
	const scoped = paginateSample(all, {
		q: opts.q,
		haystack: hay,
		filter: (r) => inPeriod(r.date, opts.period, opts.today, opts.from, opts.to),
		size: 1000
	}).items;
	const posted = scoped.filter((r) => r.status === 'posted');
	const summary: RevenueSummary = { total_amount: posted.reduce((a, r) => a + r.total_amount, 0), posted_count: posted.length };
	const r = paginateSample(scoped, { filter: (x) => !opts.status || x.status === opts.status, cursor: opts.cursor });
	return { items: r.items, page: r.page, summary, filteredTotal: r.filteredTotal };
}

// --- Profitabilitas ----------------------------------------------------------------------------

export function sampleProfitability(view: 'pen' | 'product', empty = false): ListResult<ProfitabilityRow, ProfitabilitySummary> {
	const src = empty ? profitEmpty : view === 'product' ? profitProduct : profitPen;
	return clone(src) as ListResult<ProfitabilityRow, ProfitabilitySummary>;
}

// --- Periode -----------------------------------------------------------------------------------

export function samplePeriods(opts: {
	q?: string;
	status?: string;
	year?: string;
	cursor?: string;
}): { items: AccountingPeriod[]; page: ListResult<AccountingPeriod>['page']; summary: PeriodSummary; filteredTotal: number } {
	const all = clone(periodLocks.data) as AccountingPeriod[];
	const r = paginateSample(all, {
		q: opts.q,
		haystack: (p) => `${p.period} ${p.note ?? ''}`,
		filter: (p) => (!opts.status || p.status === opts.status) && (!opts.year || p.period.startsWith(`${opts.year}-`)),
		cursor: opts.cursor
	});
	return { items: r.items, page: r.page, summary: clone(periodLocks.summary) as PeriodSummary, filteredTotal: r.filteredTotal };
}
