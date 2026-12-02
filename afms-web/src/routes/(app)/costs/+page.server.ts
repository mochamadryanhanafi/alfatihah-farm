import type { Actions, PageServerLoad } from './$types';
import { exportAction } from '#lib/dokumen/export.server';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { activeFilterCount, firstHref, isNotImplemented, nextHref, pickQuery } from '#lib/server/list';
import { requireAny } from '#lib/keuangan/guard';
import { EXPENSE_GROUP_LABEL } from '#lib/keuangan/labels';
import { resolvePeriod } from '#lib/keuangan/period';
import { sampleExpenseCategories } from '#lib/keuangan/sample';
import type { Expense, ExpenseSummary, LookupItem } from '#lib/keuangan/types';

const STATUSES = ['posted', 'void'];
type Page = { next_cursor?: string | null; has_more?: boolean; total?: number };

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requireAny(permissions, 'finance.view');

	const p = resolvePeriod(url);
	const q = pickQuery(url, ['q', 'cursor', 'status', 'group', 'category_id']);
	// Nilai tak dikenal tidak diteruskan (server akan 400); abaikan saja.
	if (q.status && !STATUSES.includes(q.status)) delete q.status;
	if (q.group && !(q.group in EXPENSE_GROUP_LABEL)) delete q.group;

	const query = { ...q, ...p.query };
	const [list, cats] = await Promise.all([
		api<Expense[]>(event, '/v1/expenses', { query }),
		api<LookupItem[]>(event, '/v1/lookups/expense-categories')
	]);

	let categories: LookupItem[] = [];
	if (cats.ok) categories = cats.data;
	else if (isNotImplemented(cats)) categories = sampleExpenseCategories(); // TODO(api): lookup belum ada di API; daftar contoh hanya untuk saringan.

	const filtered = Boolean(q.q || q.status || q.group || q.category_id || p.period !== 'this_month');

	const links = (page: { next_cursor?: string | null; has_more?: boolean }) => ({
		nextUrl: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : undefined,
		firstUrl: url.searchParams.has('cursor') ? firstHref(url) : undefined
	});
	const common = {
		sample: false,
		filtered,
		categories,
		period: p,
		q,
		activeCount: activeFilterCount(q) + (p.period !== 'this_month' ? 1 : 0),
		canManage: can(permissions, 'finance.manage'),
		canExport: can(permissions, 'export.run')
	};

	if (!list.ok) {
		return { ...common, rows: [] as Expense[], page: {} as Page, summary: null as ExpenseSummary | null, loadError: list.error.message, nextUrl: undefined, firstUrl: undefined };
	}
	const page = (list.page ?? {}) as Page;
	return { ...common, rows: list.data, page, summary: (list.summary ?? null) as ExpenseSummary | null, loadError: null as string | null, ...links(page) };
};

// Excel · CSV: POST /v1/exports resource=expenses; saringan = query GET /v1/expenses (07 §6.9).
export const actions: Actions = {
	export: exportAction('expenses', ['q', 'status', 'group', 'category_id'], ['xlsx', 'csv'], (f) => {
		if (f.status && !STATUSES.includes(f.status)) delete f.status;
		if (f.group && !(f.group in EXPENSE_GROUP_LABEL)) delete f.group;
	})
};
