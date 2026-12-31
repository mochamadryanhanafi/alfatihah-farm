import { describe, expect, it } from 'vitest';
import { EXTRA_PAGES, findPage, isActive, NAV, sectionFor, visibleNav } from './nav';

const hrefs = () => [
	...NAV.flatMap((g) => (g.href ? [g.href] : (g.items ?? []).map((i) => i.href))),
	...EXTRA_PAGES.map((e) => e.href)
];

describe('struktur menu', () => {
	it('10 menu utama (+ Beranda Denah), 35 submenu (+14 item Pengaturan: 10 dari DESIGN.md + Farm + Import Massal + Backup + Email)', () => {
		expect(NAV).toHaveLength(10);
		const sub = NAV.filter((g) => g.id !== 'pengaturan').flatMap((g) => g.items ?? []);
		expect(sub).toHaveLength(35);
		expect(NAV.find((g) => g.id === 'pengaturan')?.items).toHaveLength(14);
	});
	it('href unik dan diawali /', () => {
		const h = hrefs();
		expect(new Set(h).size).toBe(h.length);
		expect(h.every((x) => x.startsWith('/'))).toBe(true);
	});
});

describe('visibleNav', () => {
	it('super-admin (*) melihat semuanya kecuali Beranda Denah', () => {
		const nav = visibleNav(['*']);
		expect(nav).toHaveLength(9);
		expect(nav.map((g) => g.id)).not.toContain('beranda');
	});
	it('Beranda Denah: farm.view tanpa finance.view', () => {
		expect(visibleNav(['farm.*', 'dashboard.view']).map((g) => g.id).slice(0, 2)).toEqual(['beranda', 'dashboard']);
		expect(visibleNav(['farm.view', 'finance.view']).map((g) => g.id)).not.toContain('beranda');
	});
	it('tanpa izin: tidak ada menu', () => expect(visibleNav([])).toEqual([]));
	it('farm-manager: Penjualan hanya Customer, Mitra & Keuangan hanya Mitra (RBAC.md)', () => {
		const fm = ['dashboard.view', 'livestock.*', 'customer.view', 'partner.view', 'report.*', 'inventory.view'];
		const nav = visibleNav(fm);
		expect(nav.find((g) => g.id === 'penjualan')?.items?.map((i) => i.title)).toEqual(['Customer']);
		expect(nav.find((g) => g.id === 'keuangan')?.items?.map((i) => i.title)).toEqual(['Mitra']);
	});
	it('abk tidak melihat Gaji', () => {
		const abk = ['employee.view', 'task.view', 'performance.view'];
		const tim = visibleNav(abk).find((g) => g.id === 'tim');
		expect(tim?.items?.map((i) => i.title)).not.toContain('Gaji Tim Kandang');
	});
});

describe('findPage & isActive', () => {
	it('menemukan halaman dan menolak yang tak dikenal', () => {
		expect(findPage('/invoices')?.item.title).toBe('Invoice');
		expect(findPage('/invoices/')?.item.title).toBe('Invoice');
		expect(findPage('/tidak-ada')).toBeUndefined();
		expect(findPage('/profile')?.item.title).toBe('Profil & Password');
	});
	it('Master Data ternak tidak aktif untuk /animals/incoming', () => {
		expect(isActive('/animals', '/animals/incoming')).toBe(false);
		expect(isActive('/animals/incoming', '/animals/incoming')).toBe(true);
		expect(isActive('/animals', '/animals/123')).toBe(true);
		// Menu samping Pengaturan: Farm lebih spesifik daripada Master Data.
		expect(isActive('/settings/master/farms', '/settings/master/farms/new')).toBe(true);
		expect(isActive('/settings/master', '/settings/master/farms')).toBe(false);
		expect(isActive('/settings/master', '/settings/master/blocks')).toBe(true);
	});
});

describe('sectionFor', () => {
	it('detail dan sub-rute mengikuti halaman induk terpanjang', () => {
		expect(sectionFor('/invoices/0193-abc')?.title).toBe('Invoice');
		expect(sectionFor('/animals/incoming')?.title).toBe('Ternak Masuk');
		expect(sectionFor('/animals/0193')?.title).toBe('Master Data');
		expect(sectionFor('/barns/blocks/9')?.title).toBe('Data Kandang');
		expect(sectionFor('/settings/roles/3')?.title).toBe('Hak Akses');
	});
	it('tidak cocok awalan teks tanpa batas segmen', () => {
		expect(sectionFor('/invoicesx')).toBeUndefined();
		expect(sectionFor('/')).toBeUndefined();
	});
});
