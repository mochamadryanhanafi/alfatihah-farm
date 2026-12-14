import { error } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { firstHref, isMissing, isNotImplemented, nextHref, pickQuery } from '#lib/server/list';
import { apiFailure, readForm, validationFailure, versionOf } from '#lib/keuangan/actions.server';
import { requireAny } from '#lib/keuangan/guard';
import { jakartaToday } from '#lib/keuangan/period';
import { buildClaim, buildContractCreate, buildContractUpdate, buildPay, buildSettlement, reasonError } from '#lib/keuangan/partner-actions';
import {
	samplePartner,
	samplePartnerClaims,
	samplePartnerContracts,
	samplePartnerLedger,
	samplePartnerLivestock,
	samplePartnerSettlements
} from '#lib/keuangan/sample';
import { PARTNER_TABS, type PartnerTab } from '#lib/keuangan/tabs';
import type {
	ClaimSummary,
	LedgerSummary,
	ListResult,
	Partner,
	PartnerClaim,
	PartnerContract,
	PartnerLedgerEntry,
	PartnerLivestock,
	Settlement,
	SettlementPreview,
	SettlementSummary
} from '#lib/keuangan/types';

interface Tab<T, S> {
	rows: T[];
	page: { next_cursor?: string | null; has_more?: boolean; total?: number };
	summary: S | null;
	sample: boolean;
	error: string | null;
}

export const load: PageServerLoad = async (event) => {
	const { params, url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'partner.view');

	const base = `/v1/partners/${encodeURIComponent(params.id)}`;
	const r = await api<Partner>(event, base);

	let partner: Partner;
	let sample = false;
	if (r.ok) partner = r.data;
	else if (isNotImplemented(r) || (isMissing(r) && samplePartner(params.id, permissions))) {
		const sp = samplePartner(params.id, permissions);
		if (!sp) error(404, 'Mitra tidak ditemukan.', { code: 'not_found' });
		partner = sp;
		sample = true;
	} else error(r.error.status || 503, r.error.message, { code: r.error.code });

	// Tab yang boleh dilihat: Ledger hanya bila server mengirim aksi `view_ledger`; Settlement butuh uang.
	const canLedger = partner.allowed_actions?.includes('view_ledger') ?? false;
	const canSettlement = can(permissions, 'finance.view') && can(permissions, 'settlement.view');
	const tabs = PARTNER_TABS.filter((t) => (t.key === 'ledger' ? canLedger : t.key === 'settlement' ? canSettlement : true));
	const wanted = url.searchParams.get('tab');
	const tab: PartnerTab = (tabs.find((t) => t.key === wanted)?.key ?? 'ringkasan') as PartnerTab;

	const cursor = pickQuery(url, ['cursor']);
	const links = (page: { next_cursor?: string | null; has_more?: boolean }) => ({
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	});

	/** Muat satu tab; 501 → contoh (dari fungsi sample), galat lain ditampilkan. */
	async function load_<T, S>(path: string, fallback: () => ListResult<T, S> | null): Promise<Tab<T, S>> {
		const t = await api<T[]>(event, `${base}${path}`, { query: cursor });
		if (t.ok) return { rows: t.data, page: (t.page ?? {}) as Tab<T, S>['page'], summary: (t.summary ?? null) as S | null, sample: false, error: null };
		if (isNotImplemented(t) || (sample && isMissing(t))) {
			const s = fallback();
			if (s) return { rows: s.data, page: s.page, summary: (s.summary ?? null) as S | null, sample: true, error: null };
		}
		return { rows: [], page: {}, summary: null, sample: false, error: t.error.message };
	}

	let contracts: Tab<PartnerContract, undefined> | null = null;
	let livestock: Tab<PartnerLivestock, undefined> | null = null;
	let ledger: Tab<PartnerLedgerEntry, LedgerSummary> | null = null;
	let claims: Tab<PartnerClaim, ClaimSummary> | null = null;
	let settlements: Tab<Settlement, SettlementSummary> | null = null;

	if (tab === 'kontrak' || tab === 'ringkasan') contracts = await load_('/contracts', () => samplePartnerContracts(params.id));
	else if (tab === 'ternak') livestock = await load_('/livestock', () => samplePartnerLivestock(params.id));
	else if (tab === 'ledger') ledger = await load_('/ledger', () => samplePartnerLedger(params.id));
	else if (tab === 'klaim') claims = await load_('/claims', () => samplePartnerClaims(params.id, permissions));
	else if (tab === 'settlement') settlements = await load_('/settlements', () => samplePartnerSettlements(params.id));

	// Pilihan untuk dialog aksi tulis (kontrak untuk klaim/settlement, ternak mitra untuk kontrak/klaim).
	const canManage = can(permissions, 'partner.manage');
	let contractOpts: PartnerContract[] = contracts?.rows ?? [];
	if (!contracts && (tab === 'klaim' || tab === 'settlement') && (canManage || can(permissions, 'settlement.manage'))) {
		const c = await api<PartnerContract[]>(event, `${base}/contracts`, { query: { limit: 100 } });
		if (c.ok) contractOpts = c.data;
	}
	let livestockOpts: PartnerLivestock[] = livestock?.rows ?? [];
	if (!livestock && canManage && (tab === 'kontrak' || tab === 'klaim')) {
		const l = await api<PartnerLivestock[]>(event, `${base}/livestock`, { query: { limit: 100 } });
		if (l.ok) livestockOpts = l.data;
	}

	const flash = url.searchParams.get('created') ? 'created' : url.searchParams.get('updated') ? 'updated' : null;
	const active = contracts ?? livestock ?? ledger ?? claims ?? settlements;
	return {
		flash,
		today: jakartaToday(),
		canManage,
		// Klaim: tulis butuh partner.manage + finance.view; putus klaim & settlement butuh settlement.manage + finance.view.
		canClaimWrite: canManage && can(permissions, 'finance.view'),
		canSettle: can(permissions, 'settlement.manage') && can(permissions, 'finance.view'),
		contractOpts,
		livestockOpts,
		partner,
		sample,
		tab,
		tabs,
		contracts,
		livestock,
		ledger,
		claims,
		settlements,
		tabSample: Boolean(active?.sample),
		...links(active?.page ?? {})
	};
};

// --- Aksi tulis (07 §6.14) -------------------------------------------------------------------
// Pola: baca isian → galat lokal bersama galat API (bila ada) → POST/PATCH lewat api() dengan Idempotency-Key
// dari isian `idem` → sukses: kembalikan `notice` (data halaman dimuat ulang oleh enhance/update).
// TODO(design): kalimat sukses di bawah belum ada di dokumen desain.
type Ev = import('./$types').RequestEvent;

async function write<T extends { number?: string }>(
	event: Ev,
	path: string,
	method: 'POST' | 'PATCH',
	body: Record<string, unknown>,
	idem: string | undefined,
	notice: (d: T) => string,
	localErrors: Record<string, string> = {},
	values: Record<string, string> = {}
) {
	if (Object.keys(localErrors).length) return validationFailure(localErrors, values);
	const r = await api<T>(event, `/v1/partners/${encodeURIComponent(event.params.id ?? '')}${path}`, { method, body, idempotencyKey: idem });
	if (!r.ok) return apiFailure(r.error, values);
	return { notice: notice(r.data) };
}

export const actions: Actions = {
	createContract: async (event) => {
		const f = await readForm(event);
		const b = buildContractCreate(f.str, f.all, f.str('scheme') === 'profit_sharing');
		return write<PartnerContract>(event, '/contracts', 'POST', b.body, f.idem, (d) => `Kontrak ${d.number} berhasil dibuat.`, b.errors);
	},
	updateContract: async (event) => {
		const f = await readForm(event);
		const b = buildContractUpdate(f.str, f.all, f.str('scheme') === 'profit_sharing');
		return write<PartnerContract>(event, `/contracts/${encodeURIComponent(f.str('contract_id'))}`, 'PATCH', { version: versionOf(f), ...b.body }, f.idem, (d) => `Kontrak ${d.number} berhasil diperbarui.`, b.errors);
	},
	completeContract: async (event) => {
		const f = await readForm(event);
		const note = f.str('note').trim();
		return write<PartnerContract>(event, `/contracts/${encodeURIComponent(f.str('contract_id'))}/complete`, 'POST', { version: versionOf(f), ...(note ? { note } : {}) }, f.idem, (d) => `Kontrak ${d.number} diselesaikan.`);
	},
	createClaim: async (event) => {
		const f = await readForm(event);
		const b = buildClaim(f.str);
		return write<PartnerClaim>(event, '/claims', 'POST', b.body, f.idem, (d) => `Klaim ${d.number} berhasil dibuat.`, b.errors);
	},
	updateClaim: async (event) => {
		const f = await readForm(event);
		const b = buildClaim(f.str);
		return write<PartnerClaim>(event, `/claims/${encodeURIComponent(f.str('claim_id'))}`, 'PATCH', { version: versionOf(f), ...b.body }, f.idem, (d) => `Klaim ${d.number} berhasil diperbarui.`, b.errors);
	},
	resolveClaim: async (event) => {
		const f = await readForm(event);
		const decision = f.str('decision');
		const errors: Record<string, string> = {};
		if (decision !== 'approve' && decision !== 'reject') errors.decision = 'Keputusan wajib dipilih.'; // TODO(design)
		const note = f.str('note').trim();
		return write<PartnerClaim>(
			event,
			`/claims/${encodeURIComponent(f.str('claim_id'))}/resolve`,
			'POST',
			{ decision, version: versionOf(f), ...(note ? { note } : {}) },
			f.idem,
			(d) => (d.status === 'approved' ? `Klaim ${d.number} disetujui.` : `Klaim ${d.number} ditolak.`),
			errors
		);
	},
	// Pratinjau tanpa efek tulis: hasil (lines, net_amount, warnings) apa adanya dari server — tidak dihitung di klien.
	previewSettlement: async (event) => {
		const f = await readForm(event);
		const b = buildSettlement(f.str, f.all, false);
		const r = await api<SettlementPreview>(event, `/v1/partners/${encodeURIComponent(event.params.id ?? '')}/settlements/preview`, { method: 'POST', body: b.body, idempotencyKey: f.idem });
		if (!r.ok) return apiFailure(r.error);
		return { preview: r.data };
	},
	createSettlement: async (event) => {
		const f = await readForm(event);
		const b = buildSettlement(f.str, f.all, true);
		return write<Settlement>(event, '/settlements', 'POST', b.body, f.idem, (d) => `Settlement ${d.number} dibuat sebagai draft.`);
	},
	approveSettlement: async (event) => {
		const f = await readForm(event);
		return write<Settlement>(event, `/settlements/${encodeURIComponent(f.str('settlement_id'))}/approve`, 'POST', { version: versionOf(f) }, f.idem, (d) => `Settlement ${d.number} disetujui.`);
	},
	paySettlement: async (event) => {
		const f = await readForm(event);
		const b = buildPay(f.str);
		return write<Settlement>(event, `/settlements/${encodeURIComponent(f.str('settlement_id'))}/pay`, 'POST', { ...b.body, version: versionOf(f) }, f.idem, (d) => `Pembayaran settlement ${d.number} dicatat.`, b.errors);
	},
	cancelSettlement: async (event) => {
		const f = await readForm(event);
		const errors = reasonError(f.str);
		return write<Settlement>(event, `/settlements/${encodeURIComponent(f.str('settlement_id'))}/cancel`, 'POST', { reason: f.str('reason').trim(), version: versionOf(f) }, f.idem, (d) => `Settlement ${d.number} dibatalkan.`, errors);
	}
};
