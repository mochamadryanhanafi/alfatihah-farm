import { can, canOrOpen } from './auth/can';

/** Pintu menu web — urutan & label dari DESIGN.md §2; izin dari docs/spec/RBAC.md §3 dan afms-api 07 §3. */
export interface NavItem {
	title: string;
	href: string;
	/** Izin minimum; kosong = cukup login. */
	permission?: string;
}

export interface NavGroup {
	id: string;
	title: string;
	icon: string; // nama ikon Lucide (lihat ui/icons.ts)
	/** Grup tanpa anak (Dashboard, Laporan): langsung tautan. */
	href?: string;
	permission?: string;
	/** Disembunyikan bila pengguna punya izin ini (Beranda Denah hanya untuk peran tanpa izin keuangan). */
	unless?: string;
	items?: NavItem[];
}

export const NAV: NavGroup[] = [
	// Beranda Denah (Farm Manager): lihat routes/(app)/beranda. Peran dengan finance.view tetap memakai Dashboard.
	{ id: 'beranda', title: 'Beranda', icon: 'house', href: '/beranda', permission: 'farm.view', unless: 'finance.view' },
	{ id: 'dashboard', title: 'Dashboard', icon: 'layout-dashboard', href: '/dashboard', permission: 'dashboard.view' },
	{
		id: 'ternak',
		title: 'Ternak',
		icon: 'rabbit',
		items: [
			{ title: 'Master Data', href: '/animals', permission: 'livestock.view' },
			{ title: 'Ternak Masuk', href: '/animals/incoming', permission: 'livestock.view' },
			{ title: 'Penimbangan', href: '/weighings', permission: 'weighing.view' },
			{ title: 'Kesehatan & Treatment', href: '/health', permission: 'health.view' },
			{ title: 'Karantina', href: '/quarantines', permission: 'health.view' },
			{ title: 'Ternak Keluar', href: '/exits', permission: 'exit.view' },
			{ title: 'Kematian', href: '/mortalities', permission: 'mortality.view' }
		]
	},
	{
		id: 'kandang',
		title: 'Kandang',
		icon: 'warehouse',
		items: [
			{ title: 'Data Kandang', href: '/barns', permission: 'farm.view' },
			{ title: 'Mutasi', href: '/transfers', permission: 'transfer.view' },
			{ title: 'Serah Terima Shift', href: '/handovers', permission: 'handover.view' },
			{ title: 'Stok & Persediaan', href: '/feed', permission: 'feed.view' },
			{ title: 'Pemberian Pakan', href: '/feedings', permission: 'feed.view' }
		]
	},
	{
		id: 'tim',
		title: 'Tim Kandang',
		icon: 'users',
		items: [
			{ title: 'Data ABK', href: '/employees', permission: 'employee.view' },
			{ title: 'Tugas', href: '/tasks', permission: 'task.view' },
			{ title: 'Perpindahan ABK', href: '/employee-movements', permission: 'employee.view' },
			{ title: 'Performa ABK', href: '/performance', permission: 'performance.view' },
			{ title: 'Gaji Tim Kandang', href: '/payrolls', permission: 'payroll.view' }
		]
	},
	{
		id: 'gudang',
		title: 'Pemotongan & Gudang',
		icon: 'snowflake',
		items: [
			{ title: 'Pemotongan', href: '/slaughter', permission: 'slaughter.view' },
			{ title: 'Karkas', href: '/carcasses', permission: 'carcass.view' },
			{ title: 'Cold Storage', href: '/storages', permission: 'inventory.view' },
			{ title: 'Produk Daging Potong', href: '/lots', permission: 'inventory.view' }
		]
	},
	{
		id: 'penjualan',
		title: 'Penjualan',
		icon: 'shopping-cart',
		items: [
			{ title: 'Customer', href: '/customers', permission: 'customer.view' },
			{ title: 'Sales Order', href: '/sales-orders', permission: 'sales.view' },
			{ title: 'Jasa Aqiqah & Pupuk', href: '/service-sales', permission: 'sales.view' },
			{ title: 'Nota Timbang', href: '/weighing-notes', permission: 'sales.view' },
			{ title: 'Invoice', href: '/invoices', permission: 'invoice.view' },
			{ title: 'Kwitansi', href: '/receipts', permission: 'payment.view' },
			{ title: 'Surat Jalan', href: '/delivery-notes', permission: 'sales.view' },
			{ title: 'Pembayaran', href: '/payments', permission: 'payment.view' },
			{ title: 'Pengiriman', href: '/shipments', permission: 'shipment.view' }
		]
	},
	{
		id: 'keuangan',
		title: 'Mitra & Keuangan',
		icon: 'handshake',
		items: [
			{ title: 'Mitra', href: '/partners', permission: 'partner.view' },
			{ title: 'Biaya', href: '/costs', permission: 'finance.view' },
			{ title: 'Pendapatan', href: '/revenues', permission: 'finance.view' },
			{ title: 'Profitabilitas', href: '/profitability', permission: 'finance.view' },
			{ title: 'Tutup Periode', href: '/period-locks', permission: 'period.view' }
		]
	},
	{ id: 'laporan', title: 'Laporan', icon: 'chart-column', href: '/reports', permission: 'report.view' },
	{
		id: 'pengaturan',
		title: 'Pengaturan',
		icon: 'settings',
		items: [
			{ title: 'Umum', href: '/settings/general', permission: 'settings.view' },
			{ title: 'Master Data', href: '/settings/master', permission: 'master.view' },
			{ title: 'Farm', href: '/settings/master/farms', permission: 'farm.admin' },
			{ title: 'Import Massal', href: '/imports', permission: 'import.manage' },
			{ title: 'User & Roles', href: '/settings/users', permission: 'user.view' },
			{ title: 'Hak Akses', href: '/settings/roles', permission: 'role.view' },
			{ title: 'Audit Trail', href: '/settings/audit', permission: 'audit.view' },
			{ title: 'Bahasa', href: '/settings/language', permission: 'settings.view' },
			{ title: 'Nomor Dokumen', href: '/settings/numbering', permission: 'settings.view' },
			{ title: 'Template Dokumen', href: '/settings/templates', permission: 'settings.view' },
			{ title: 'Integrasi', href: '/settings/integrations', permission: 'api_token.manage' },
			{ title: 'Sistem', href: '/settings/system', permission: 'system.view' },
			{ title: 'Backup', href: '/settings/backup', permission: 'system.backup' },
			{ title: 'Email', href: '/settings/email', permission: 'system.email' }
		]
	}
];

/** Halaman dari topbar/akun (bukan sidebar). `permission` kosong = cukup login. */
export const EXTRA_PAGES: NavItem[] = [
	{ title: 'Scan & Trace', href: '/scan', permission: 'scan.use' },
	{ title: 'Notifikasi', href: '/notifications' },
	{ title: 'Pencarian', href: '/search' },
	{ title: 'Profil & Password', href: '/profile' }
];

const norm = (p: string) => (p.length > 1 ? p.replace(/\/+$/, '') : p);

/** Cari halaman berdasarkan path persis (tanpa query). */
export function findPage(path: string): { item: NavItem; group?: NavGroup } | undefined {
	const p = norm(path);
	for (const g of NAV) {
		if (g.href && norm(g.href) === p) return { item: { title: g.title, href: g.href, permission: g.permission }, group: g };
		for (const it of g.items ?? []) if (norm(it.href) === p) return { item: it, group: g };
	}
	const extra = EXTRA_PAGES.find((e) => norm(e.href) === p);
	return extra ? { item: extra } : undefined;
}

/** Menu yang boleh dilihat: item tanpa izin disembunyikan; grup kosong disembunyikan. */
export function visibleNav(permissions: readonly string[]): NavGroup[] {
	const out: NavGroup[] = [];
	for (const g of NAV) {
		if (g.items) {
			const items = g.items.filter((i) => canOrOpen(permissions, i.permission));
			if (items.length) out.push({ ...g, items });
		} else if (canOrOpen(permissions, g.permission) && !(g.unless && can(permissions, g.unless))) {
			out.push(g);
		}
	}
	return out;
}

/** Tujuan saat grup diklik: halaman pertama yang boleh diakses. */
export function firstHref(group: NavGroup): string | undefined {
	return group.items?.[0]?.href ?? group.href;
}

/**
 * Apakah `href` aktif untuk path saat ini: persis, atau induk bersegmen — kecuali ada item lain
 * yang lebih spesifik dan cocok (mis. /animals tidak aktif di /animals/incoming).
 */
export function isActive(href: string, path: string): boolean {
	const h = norm(href);
	const p = norm(path);
	if (p === h) return true;
	if (!p.startsWith(h + '/')) return false;
	const moreSpecific = NAV.flatMap((g) => g.items ?? []).some((i) => {
		const ih = norm(i.href);
		return ih !== h && ih.startsWith(h + '/') && (p === ih || p.startsWith(ih + '/'));
	});
	return !moreSpecific;
}

/** Halaman terdekat untuk path apa pun (termasuk detail /invoices/123): item dengan href terpanjang yang menjadi awalan bersegmen. */
export function sectionFor(path: string): NavItem | undefined {
	const p = norm(path);
	let best: NavItem | undefined;
	const consider = (it: NavItem) => {
		const h = norm(it.href);
		if ((p === h || p.startsWith(h + '/')) && (!best || h.length > norm(best.href).length)) best = it;
	};
	for (const g of NAV) {
		if (g.href) consider({ title: g.title, href: g.href, permission: g.permission });
		for (const it of g.items ?? []) consider(it);
	}
	for (const e of EXTRA_PAGES) consider(e);
	return best;
}

/**
 * Preferensi tampilan menu samping desktop. Bawaan = kecil (hanya ikon); "wide" = lebar penuh.
 * Disimpan di cookie biasa (bukan rahasia, boleh dibaca JS) agar server langsung merender lebar yang benar
 * tanpa kedip saat halaman dimuat.
 */
export const NAV_MINI_COOKIE = 'afms_nav';
export const NAV_WIDE_VALUE = 'wide';
export const NAV_MINI_VALUE = 'mini';
