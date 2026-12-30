import type { Actions, PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { runPatch, runReasonPost, toFailure } from '#lib/penjualan/actions.server';
import { api } from '#lib/server/api';
import { loadDetail, requireView } from '#lib/sales-docs/load';
import { buildReviseBody } from '#lib/sales-docs/revise';
import { sampleInvoice } from '#lib/sales-docs/sample';
import type { InvoiceDetail } from '#lib/sales-docs/types';

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requireView(permissions, 'invoice.view');
	const { item, sample } = await loadDetail<InvoiceDetail>(event, {
		path: `/v1/invoices/${encodeURIComponent(event.params.id)}`,
		noun: 'Invoice',
		sample: () => sampleInvoice(permissions, event.params.id)
	});
	return {
		invoice: item,
		sample,
		money: can(permissions, 'finance.view'),
		// GET detail belum memuat `revise`/`void` di allowed_actions → digate izin + status dokumen (halaman); server tetap memvalidasi.
		canRevise: can(permissions, 'invoice.manage') && can(permissions, 'finance.view'),
		canVoid: can(permissions, 'invoice.void'),
		canDeliver: can(permissions, 'sales.manage')
	};
};

const path = (id: string) => `/v1/invoices/${encodeURIComponent(id)}`;

// Void & revisi invoice: 07 §6.13.3. `version` dikirim bila detail memuatnya (opsional untuk invoice).
export const actions: Actions = {
	void: (e) => runReasonPost(e, `${path(e.params.id)}/void`, 'Invoice dibatalkan. Kwitansi ikut dibatalkan dan pendapatan sumber dibalik oleh server.'),
	revise: async (e) => {
		const fd = await e.request.formData();
		const get = (n: string) => String(fd.get(n) ?? '');
		// Dasar perbandingan = invoice terkini dari server (hanya field yang berubah dikirim).
		const cur = await api<InvoiceDetail>(e, path(e.params.id));
		if (!cur.ok) return toFailure(cur.error);
		const inv: InvoiceDetail = { ...cur.data, items: cur.data.items.map((it, i) => ({ ...it, id: it.id ?? (get(`item_${i}_id`) || undefined) })) };
		const withItems = inv.items.length > 0 && inv.items.every((i) => Boolean(i.id)) && fd.has('item_0_price');
		const body = buildReviseBody(inv, get, withItems, true);
		return runPatch(e, path(e.params.id), body, 'Invoice direvisi. Total dan pendapatan dihitung ulang oleh server.');
	}
};
