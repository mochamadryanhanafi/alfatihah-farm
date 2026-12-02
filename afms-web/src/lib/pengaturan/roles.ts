// Matriks Hak Akses: Modul × Aksi ↔ string izin (kontrak §6.4). Murni, diuji.
import type { PermissionModule } from './types';

/** Role memegang semua izin (`*`) — hanya role super_admin; tidak dapat diubah di web. */
export const hasAll = (perms: readonly string[]) => perms.includes('*');

/** Izin tersimpan → himpunan string izin eksplisit yang tercentang (wildcard `modul.*` & `*` diperluas). */
export function expandChecked(perms: readonly string[], catalog: readonly PermissionModule[]): Set<string> {
	const out = new Set<string>();
	const all = hasAll(perms);
	for (const m of catalog) {
		const wild = all || perms.includes(m.wildcard);
		for (const a of m.actions) if (wild || perms.includes(a.permission)) out.add(a.permission);
	}
	return out;
}

/**
 * Centang → daftar izin untuk dikirim. Modul yang semua aksinya tercentang dan semula memakai wildcard
 * `modul.*` tetap dikirim sebagai wildcard (jangan mengubah makna izin); izin di luar katalog dipertahankan.
 */
export function collapseChecked(checked: ReadonlySet<string>, original: readonly string[], catalog: readonly PermissionModule[]): string[] {
	const out: string[] = [];
	const known = new Set<string>();
	for (const m of catalog) {
		known.add(m.wildcard);
		const perms = m.actions.map((a) => a.permission);
		perms.forEach((p) => known.add(p));
		const allOn = perms.length > 0 && perms.every((p) => checked.has(p));
		if (allOn && original.includes(m.wildcard)) out.push(m.wildcard);
		else for (const p of perms) if (checked.has(p)) out.push(p);
	}
	// Izin yang tidak ada di katalog (mis. domain baru) tidak boleh hilang diam-diam.
	for (const p of original) if (p !== '*' && !known.has(p)) out.push(p);
	return out;
}

export type BulkMode = 'all' | 'view' | 'none';

/** Tombol massal. Izin yang tidak boleh diubah pemanggil (`grantable=false`) tidak disentuh. */
export function bulkSet(mode: BulkMode, current: ReadonlySet<string>, catalog: readonly PermissionModule[]): Set<string> {
	const next = new Set(current);
	for (const m of catalog) {
		for (const a of m.actions) {
			if (!a.grantable) continue;
			const on = mode === 'all' || (mode === 'view' && a.key === 'view');
			if (on) next.add(a.permission);
			else next.delete(a.permission);
		}
	}
	return next;
}
