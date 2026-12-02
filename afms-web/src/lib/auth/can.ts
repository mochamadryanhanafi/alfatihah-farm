/**
 * Evaluasi izin dari server (`permissions[]`): `*`, `domain.*`, `domain.aksi`.
 * Sama dengan algoritma di docs/spec/RBAC.md §2. Penegakan sebenarnya tetap di API;
 * ini hanya untuk menyembunyikan menu dan menolak rute lebih awal.
 */
export function can(permissions: readonly string[], permission: string): boolean {
	return permissions.some(
		(p) => p === '*' || p === permission || (p.endsWith('.*') && permission.startsWith(p.slice(0, -1)))
	);
}

/** Izin kosong/undefined = hanya perlu login. */
export function canOrOpen(permissions: readonly string[], permission?: string): boolean {
	return !permission || can(permissions, permission);
}
