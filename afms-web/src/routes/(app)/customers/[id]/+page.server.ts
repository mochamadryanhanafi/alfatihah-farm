import type { Actions, PageServerLoad } from './$types';
import { runDelete } from '#lib/penjualan/actions.server';
import { forbid, loadDetail } from '#lib/penjualan/load.server';
import { sampleCustomer, sampleCustomerTab } from '#lib/penjualan/sample';
import type { CustomerDetail, CustomerHistoryRow, CustomerTab } from '#lib/penjualan/types';
import { api } from '#lib/server/api';
import { isNotImplemented, type PageInfo } from '#lib/server/list';
import { can } from '#lib/auth/can';

const TABS: CustomerTab[] = ['invoices', 'sales-orders', 'payments', 'shipments'];

export const load: PageServerLoad = async (event) => {
	const { id } = event.params;
	const detail = await loadDetail<CustomerDetail>(event, {
		permission: 'customer.view',
		path: `/v1/customers/${encodeURIComponent(id)}`,
		sample: (perms) => sampleCustomer(id, perms)
	});

	const raw = event.url.searchParams.get('tab');
	const tab: CustomerTab = TABS.includes(raw as CustomerTab) ? (raw as CustomerTab) : 'invoices';
	const cursor = event.url.searchParams.get('cursor') ?? undefined;

	let rows: CustomerHistoryRow[] = [];
	let page: PageInfo = {};
	let tabError: string | null = null;
	let tabSample = false;
	const r = await api<CustomerHistoryRow[]>(event, `/v1/customers/${encodeURIComponent(id)}/${tab}`, { query: { cursor } });
	if (r.ok) {
		rows = r.data;
		page = (r.page as PageInfo) ?? {};
	} else if (isNotImplemented(r)) {
		const s = sampleCustomerTab(id, tab, detail.permissions, cursor);
		rows = s.rows as CustomerHistoryRow[];
		page = s.page;
		tabSample = true;
	} else if (r.error.status === 403) forbid();
	else tabError = r.error.message;

	return {
		customer: detail.data,
		sample: detail.sample,
		permissions: detail.permissions,
		canSeeMoney: can(detail.permissions, 'finance.view'),
		// `delete` belum ada di allowed_actions GET detail → digate izin customer.manage; server menolak (409 in_use) bila sudah punya transaksi.
		canDelete: can(detail.permissions, 'customer.manage') && !detail.sample,
		tab,
		rows,
		page,
		tabError,
		tabSample,
		cursor: cursor ?? null
	};
};

// Hapus customer (07 §6.13.7): hanya yang belum pernah punya transaksi; selain itu API menjawab 409 in_use (nonaktifkan, jangan dihapus).
export const actions: Actions = {
	delete: (e) => runDelete(e, `/v1/customers/${encodeURIComponent(e.params.id)}`, '/customers')
};
