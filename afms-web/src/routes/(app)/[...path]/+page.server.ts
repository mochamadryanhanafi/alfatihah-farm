import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { canOrOpen } from '#lib/auth/can';
import { findPage } from '#lib/nav';

/**
 * Penampung semua halaman menu yang belum dibangun. Bukan halaman yang tidak ada:
 * path harus ada di lib/nav.ts, dan izin diperiksa di server (menyembunyikan menu saja tidak cukup).
 * Modul yang sudah jadi menimpa rute ini dengan folder sendiri (mis. routes/(app)/invoices/).
 */
export const load: PageServerLoad = async ({ params, parent }) => {
	const found = findPage('/' + params.path);
	if (!found) error(404, 'Halaman tidak ditemukan.', { code: 'not_found' });

	const { permissions } = await parent();
	if (!canOrOpen(permissions, found.item.permission)) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}
	return { title: found.item.title, group: found.group?.title ?? null };
};
