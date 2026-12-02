import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { loadList } from '#lib/penjualan/load.server';
import { sampleCustomers } from '#lib/penjualan/sample';
import type { Customer } from '#lib/penjualan/types';

export const load: PageServerLoad = async (event) => {
	const result = await loadList<Customer, { customer_count: number; receivable_amount?: number }>(event, {
		permission: 'customer.view',
		path: '/v1/customers',
		allowed: ['cursor', 'q', 'type', 'is_active', 'sort'],
		// Urutan memakai field 💰: tanpa finance.view server membalas 403, jadi jangan dikirim.
		sanitize: (q, perms) => {
			if (q.sort && q.sort !== 'name' && !can(perms, 'finance.view')) delete q.sort;
			return q;
		},
		sample: (perms, q) => sampleCustomers(perms, q)
	});
	// FAB/tombol tambah dari izin tulis; formulirnya belum dibangun (lihat laporan) sehingga tidak ditampilkan.
	return { ...result, canSeeMoney: can(result.permissions, 'finance.view'), canManage: can(result.permissions, 'customer.manage') && !result.sample };
};
