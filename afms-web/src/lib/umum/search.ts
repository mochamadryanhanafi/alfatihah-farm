// Penyajian butir hasil pencarian (01 §4.11). Uang hanya bila field `total_amount` dikirim (finance.view).
import { rupiah, weight } from '#lib/format/index';
import { CUSTOMER_TYPE_LABEL, LIVESTOCK_STATUS_LABEL, SEX_LABEL, label } from './labels';
import type { SearchItem } from './types';

export interface ItemView {
	title: string;
	description: string;
	badge: string | null;
}

const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const join = (parts: (string | null | undefined | false)[]): string => parts.filter(Boolean).join(' · ');

export function describeItem(i: SearchItem): ItemView {
	switch (i.type) {
		case 'livestock':
			return {
				title: str(i.eartag),
				description: join([str(i.code), label(SEX_LABEL, str(i.sex)), str(i.breed_name)]),
				badge: str(i.status) ? label(LIVESTOCK_STATUS_LABEL, str(i.status)) : null
			};
		case 'customer':
			return { title: str(i.name), description: label(CUSTOMER_TYPE_LABEL, str(i.customer_type)), badge: null };
		case 'invoice':
			return {
				title: str(i.number),
				description: join([str(i.customer_name), typeof i.total_amount === 'number' && rupiah(i.total_amount)]),
				badge: null
			};
		case 'partner':
			return { title: str(i.name), description: 'Mitra', badge: null };
		case 'meat_product':
			return {
				title: str(i.product_name),
				description: join([i.stock_number ? `No. ${str(i.stock_number)}` : '', str(i.warehouse_name), typeof i.weight_g === 'number' && weight(i.weight_g)]),
				badge: null
			};
		case 'carcass':
			return {
				title: str(i.number),
				description: join([typeof i.weight_g === 'number' && weight(i.weight_g), str(i.grade) && `Grade ${str(i.grade)}`]),
				badge: null
			};
		default:
			return { title: str(i.title) || str(i.name) || i.id, description: '', badge: null };
	}
}
