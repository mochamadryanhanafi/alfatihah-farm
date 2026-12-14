import { canOrOpen } from '#lib/auth/can';
import { NAV } from '#lib/nav';

export interface SettingsTab {
	title: string;
	href: string;
}

/** Tab Pengaturan yang boleh diakses (daftar & izin dari lib/nav.ts grup `pengaturan`). */
export function settingsTabs(permissions: readonly string[]): SettingsTab[] {
	const group = NAV.find((g) => g.id === 'pengaturan');
	// Hanya rute /settings/… yang menjadi tab (DESIGN §12: 10 tab). Item lain di grup menu samping (mis. Import Massal)
	// tetap tampil di sidebar tetapi bukan tab halaman Pengaturan.
	return (group?.items ?? [])
		.filter((i) => i.href.startsWith('/settings/') && canOrOpen(permissions, i.permission))
		.map((i) => ({ title: i.title, href: i.href }));
}

/** Tab aktif untuk path (rute anak seperti /settings/users/new tetap menandai tab induknya). */
export function activeTabHref(tabs: readonly SettingsTab[], path: string): string | undefined {
	const p = path.replace(/\/+$/, '') || '/';
	// Paling spesifik menang (mis. /settings/master/farms → tab Farm, bukan Master Data).
	return tabs
		.filter((t) => p === t.href || p.startsWith(t.href + '/'))
		.sort((a, b) => b.href.length - a.href.length)[0]?.href;
}
