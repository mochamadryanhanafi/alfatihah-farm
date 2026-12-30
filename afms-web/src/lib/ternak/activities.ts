// "Status Sekarang" di Detail Ternak: dokumen & tempat yang sedang memakai ternak, tiap butir membuka halamannya.
// Sumber: 02-ternak.md §4.3 `current_activities` (server sudah menyaring izin), `active_quarantine_id`, `condition`, `location`.

import { BATCH_STATUS_LABEL } from '#lib/gudang/labels';
import { TRANSFER_STATUS_LABEL } from '#lib/kandang/labels';
import { SALES_ORDER_STATUS, SHIPMENT_STATUS, entry } from '#lib/penjualan/labels';
import { CONDITION_LABEL, label, locationText, type Tone } from './labels';
import type { CurrentActivity, LivestockDetail } from './types';

export interface StatusItem {
	key: string;
	/** Nama menu tujuan, sama dengan di sidebar. */
	title: string;
	value: string;
	badge?: { label: string; tone: Tone };
	/** Kosong = pemanggil tidak berizin membuka halamannya; butir tetap tampil sebagai teks. */
	href?: string;
}

function fromActivity(a: CurrentActivity): StatusItem | null {
	const id = encodeURIComponent(a.id);
	const base = { key: `${a.kind}-${a.id}`, value: a.number };
	switch (a.kind) {
		case 'sales_order':
			return { ...base, title: 'Sales Order', badge: entry(SALES_ORDER_STATUS, a.status), href: `/sales-orders/${id}` };
		case 'shipment':
			return { ...base, title: 'Pengiriman', badge: entry(SHIPMENT_STATUS, a.status), href: `/shipments/${id}` };
		case 'slaughter_batch':
			return { ...base, title: 'Pemotongan', badge: { label: label(BATCH_STATUS_LABEL, a.status), tone: 'warning' }, href: `/slaughter/${id}` };
		case 'transfer':
			return { ...base, title: 'Mutasi', badge: { label: label(TRANSFER_STATUS_LABEL, a.status), tone: 'info' }, href: `/transfers/${id}` };
		default:
			return null; // jenis baru dari server: belum ada halaman tujuannya
	}
}

export function statusItems(a: LivestockDetail, can: { farm: boolean; health: boolean }): StatusItem[] {
	const items = (a.current_activities ?? []).map(fromActivity).filter((x): x is StatusItem => x !== null);
	// Ternak keluar: karantina, kondisi, dan kandang bukan lagi keadaan sekarang (catatan keluarnya ada di banner).
	if (a.status !== 'active') return items;
	if (a.is_quarantined)
		items.push({
			key: 'quarantine',
			title: 'Karantina',
			value: 'Sedang dikarantina',
			href: can.health ? (a.active_quarantine_id ? `/quarantines/${encodeURIComponent(a.active_quarantine_id)}` : '/quarantines') : undefined
		});
	if (a.condition !== 'healthy')
		items.push({ key: 'condition', title: 'Kesehatan', value: label(CONDITION_LABEL, a.condition), href: '?tab=kesehatan' });
	if (a.location)
		items.push({
			key: 'location',
			title: 'Kandang',
			value: locationText(a.location),
			href: can.farm ? (a.location.block_id ? `/barns/blocks/${encodeURIComponent(a.location.block_id)}` : `/barns/${encodeURIComponent(a.location.pen_id)}`) : undefined
		});
	return items;
}
