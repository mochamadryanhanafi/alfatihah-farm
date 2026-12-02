import { error } from '@sveltejs/kit';
import { can } from '#lib/auth/can';

export const FORBIDDEN_MESSAGE =
	'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 (bukan halaman kosong) bila tak ada satu pun izin yang dimiliki. */
export function requireAny(permissions: readonly string[], ...needed: string[]): void {
	if (!needed.some((p) => can(permissions, p))) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}

/** Pesan galat jaringan/API untuk `EmptyState` + "Coba lagi". */
export function loadErrorMessage(e: { status: number; message: string }): string {
	return e.message;
}
