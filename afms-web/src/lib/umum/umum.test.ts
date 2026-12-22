import { describe, expect, it } from 'vitest';
import {
	MAIN_REPORT_IDS,
	NOTIFICATION_TYPE_LABEL,
	REPORT_GROUP_LABEL,
	REPORT_GROUP_ORDER,
	label,
	notificationHref,
	scanDetailHref,
	searchHref,
	TRACE_TYPE
} from './labels';
import { cellTone, formatValue, mainReports, parseReportQuery, periodLabel, periodParams, pruneMoney, rowCountText, truncatedText } from './report';
import { sampleCatalog, sampleNotifications, sampleReport, sampleScan, sampleSearch, sampleTrace, searchScopes, stripMoney } from './sample';
import type { ReportColumn } from './types';

const MANAGER = ['report.*', 'livestock.*', 'weighing.*', 'health.*', 'mortality.*', 'farm.*', 'feed.*', 'variance.*', 'customer.view', 'inventory.view', 'carcass.view', 'partner.view'];
const FINANCE = ['report.*', 'finance.*', 'invoice.*', 'customer.view', 'partner.view', 'inventory.view', 'livestock.view', 'payment.*'];
const ADMIN = ['*'];
const ABK = ['livestock.view', 'weighing.view', 'health.view', 'feed.view', 'mortality.view', 'farm.view'];

describe('label', () => {
	it('enum tak dikenal ditampilkan apa adanya', () => {
		expect(label(NOTIFICATION_TYPE_LABEL, 'tipe_baru')).toBe('tipe_baru');
		expect(label(REPORT_GROUP_LABEL, 'control')).toBe('Kontrol');
	});
	it('semua kelompok laporan berlabel', () => {
		for (const g of REPORT_GROUP_ORDER) expect(REPORT_GROUP_LABEL[g]).toBeTruthy();
	});
	it('tautan tujuan', () => {
		expect(notificationHref({ screen: 'AFMS-102', id: 'x', params: { tab: 'weight' } })).toBe('/animals/x?tab=weight');
		expect(notificationHref({ screen: 'AFMS-999', id: 'x' })).toBeNull();
		expect(notificationHref(undefined)).toBeNull();
		expect(searchHref('invoice', 'a b')).toBe('/invoices/a%20b');
		expect(searchHref('lain', '1')).toBeNull();
		expect(scanDetailHref('product_lot', '9')).toBe('/lots/9');
		expect(TRACE_TYPE.product_lot).toBe('product-lot');
	});
});

describe('formatValue', () => {
	const status: ReportColumn = { key: 's', label: 'Status', type: 'status', options: [{ value: 'overdue', label: 'Jatuh Tempo', tone: 'danger' }] };
	it('menurut tipe', () => {
		expect(formatValue(3850000, 'money')).toBe('Rp 3.850.000');
		expect(formatValue(-1000, 'money')).toBe('−Rp 1.000');
		expect(formatValue(38500, 'weight')).toBe('38,5 kg');
		expect(formatValue('2026-11-13', 'date')).toBe('13 Nov 2026');
		expect(formatValue(1284, 'integer')).toBe('1.284');
		expect(formatValue(12.345, 'number')).toBe('12,35');
		expect(formatValue(48.6, 'percent')).toBe('48,6%');
		expect(formatValue(true, 'boolean')).toBe('Ya');
		expect(formatValue(false, 'boolean')).toBe('Tidak');
		expect(formatValue('overdue', 'status', status)).toBe('Jatuh Tempo');
		expect(formatValue('baru', 'status', status)).toBe('baru');
		expect(formatValue(null, 'money')).toBe('');
	});
	it('nada sel dari server', () => {
		expect(cellTone(status, 'overdue')).toBe('danger');
		expect(cellTone({ key: 'd', label: 'D', type: 'date' }, '2026-11-01', { d: 'danger' })).toBe('danger');
		expect(cellTone({ key: 'd', label: 'D', type: 'date' }, '2026-11-01')).toBeNull();
	});
});

describe('periode', () => {
	it('label', () => {
		expect(periodLabel('2026-11-01', '2026-11-13')).toBe('1–13 Nov 2026');
		expect(periodLabel('2026-01-01', '2026-11-13')).toBe('1 Jan–13 Nov 2026');
		expect(periodLabel('2025-11-01', '2026-11-13')).toBe('1 Nov 2025–13 Nov 2026');
		expect(periodLabel('2026-11-13', '2026-11-13')).toBe('13 Nov 2026');
		expect(periodLabel('2026-08-01', '2026-08-31')).toBe('1–31 Agt 2026');
		expect(periodLabel(null, null)).toBe('Semua periode');
	});
	it('parse query', () => {
		const now = new Date('2026-11-13T03:00:00Z');
		expect(parseReportQuery(new URL('http://x/r'), now).period).toBe('this_month');
		const q = parseReportQuery(new URL('http://x/r?period=this_week&status=issued&cursor=2&q=a&Bad=1'), now);
		expect(q.period).toBe('this_week');
		expect(q.filters).toEqual({ status: 'issued' });
		const c = parseReportQuery(new URL('http://x/r?from=2026-11-01&to=2026-11-05'), now);
		expect(c).toMatchObject({ period: 'custom', from: '2026-11-01', to: '2026-11-05', invalidRange: false });
		const bad = parseReportQuery(new URL('http://x/r?from=2026-11-09&to=2026-11-05'), now);
		expect(bad).toMatchObject({ period: 'this_month', invalidRange: true, from: null });
		expect(parseReportQuery(new URL('http://x/r?period=custom&from=2026-11-01'), now).invalidRange).toBe(true);
		expect(periodParams({ period: 'custom', from: '2026-11-01', to: '2026-11-05' }).toString()).toBe('period=custom&from=2026-11-01&to=2026-11-05');
		expect(periodParams({ period: 'today' }).toString()).toBe('period=today');
	});
	it('teks terpotong & kaki', () => {
		expect(truncatedText(500, 1284)).toBe('Menampilkan 500 baris pertama dari 1.284 baris. Baris total mencakup seluruh data. Bagikan sebagai Excel atau CSV untuk data lengkap.');
		expect(rowCountText({ row_count: 11, total_row_count: 11, is_truncated: false })).toBe('11 baris data');
		expect(rowCountText({ row_count: 500, total_row_count: 1284, is_truncated: true })).toBe('500 dari 1.284 baris ditampilkan');
	});
});

describe('data contoh laporan', () => {
	it('katalog menurut izin; kelompok semua dikenal', () => {
		const admin = sampleCatalog(ADMIN);
		expect(admin).toHaveLength(44);
		expect(admin.some((r) => r.id === 'audit-trail')).toBe(true);
		const fin = sampleCatalog(FINANCE);
		expect(fin.some((r) => r.id === 'audit-trail')).toBe(false);
		const mgr = sampleCatalog(MANAGER);
		expect(mgr.length).toBeLessThan(fin.length);
		expect(mgr.some((r) => r.id === 'expenses')).toBe(false);
		expect(sampleCatalog(ABK)).toEqual([]);
		for (const r of admin) expect(REPORT_GROUP_LABEL[r.group]).toBeTruthy();
	});
	it('laporan tak berizin/tak ada → null', () => {
		expect(sampleReport('expenses', MANAGER)).toBeNull();
		expect(sampleReport('audit-trail', FINANCE)).toBeNull();
		expect(sampleReport('tidak-ada', ADMIN)).toBeNull();
		expect(sampleReport('invoices', ABK)).toBeNull();
	});
	it('invoice: finance melihat rupiah, varian status', () => {
		const r = sampleReport('invoices', FINANCE)!;
		expect(r.columns.some((c) => c.type === 'money')).toBe(true);
		expect(r.rows.every((x) => x.cells.length === r.columns.length)).toBe(true);
		expect(sampleReport('invoices', FINANCE, { status: 'overdue' })!.rows.length).toBeLessThanOrEqual(r.rows.length);
	});
	it('tanpa finance.view: tidak ada kolom/KPI/total uang', () => {
		const r = sampleReport('feed-purchases', MANAGER)!;
		expect(r.columns.some((c) => c.type === 'money')).toBe(false);
		expect(r.kpis.some((k) => k.type === 'money')).toBe(false);
		const full = sampleReport('feed-purchases', FINANCE)!;
		const pruned = pruneMoney(full);
		expect(pruned.columns.some((c) => c.type === 'money')).toBe(false);
		expect(pruned.rows.every((x) => x.cells.length === pruned.columns.length)).toBe(true);
		if (pruned.totals) expect(pruned.totals).toHaveLength(pruned.columns.length);
		expect(JSON.stringify(pruned.rows)).not.toMatch(/Rp /);
	});
	it('contoh terpotong', () => {
		const r = sampleReport('weighing-log', MANAGER)!;
		expect(r.is_truncated).toBe(true);
		expect(r.total_row_count).toBeGreaterThan(r.row_count);
	});
});

describe('data contoh notifikasi', () => {
	it('admin melihat semua; ABK tanpa invoice', () => {
		const all = sampleNotifications(ADMIN);
		expect(all.items).toHaveLength(7);
		expect(all.unread).toBe(5);
		const abk = sampleNotifications(ABK);
		expect(abk.items.some((n) => n.type === 'invoice_overdue')).toBe(false);
		expect(abk.items.some((n) => n.type === 'handover_variance')).toBe(false);
	});
	it('tanpa finance.view pesan tak memuat rupiah', () => {
		for (const n of sampleNotifications(ABK).items) expect(n.message).not.toMatch(/Rp /);
		expect(stripMoney('Penyebab: kembung. Estimasi kerugian Rp 2.400.000.')).toBe('Penyebab: kembung.');
		expect(stripMoney('PT X · sisa Rp 5.600.000 · terlambat 19 hari.')).toBe('PT X · terlambat 19 hari.');
	});
	it('filter belum dibaca; unread tak ikut filter', () => {
		const u = sampleNotifications(ADMIN, { filter: 'unread' });
		expect(u.items.every((n) => !n.is_read)).toBe(true);
		expect(u.unread).toBe(5);
		expect(u.page.total).toBe(5);
	});
});

describe('data contoh pencarian', () => {
	it('cakupan menurut izin', () => {
		expect(searchScopes(ADMIN)).toEqual(['livestock', 'customer', 'invoice', 'partner', 'meat_product', 'carcass']);
		expect(searchScopes(ABK)).toEqual(['livestock']);
		expect(searchScopes(MANAGER)).not.toContain('invoice');
	});
	it('mencari dan memangkas uang', () => {
		const a = sampleSearch(ADMIN, '014');
		expect(a.total).toBeGreaterThan(0);
		expect(a.groups.map((g) => g.type)).toContain('invoice');
		expect(JSON.stringify(a)).toContain('total_amount');
		const abk = sampleSearch(ABK, '014');
		expect(abk.groups.every((g) => g.type === 'livestock')).toBe(true);
		expect(JSON.stringify(abk)).not.toContain('total_amount');
		const noMoney = sampleSearch(['invoice.view', 'livestock.view'], '0014');
		expect(JSON.stringify(noMoney)).not.toContain('total_amount');
		expect(sampleSearch(ADMIN, 'zzzzzz')).toMatchObject({ total: 0, groups: [] });
	});
});

describe('data contoh scan & trace', () => {
	it('cocok persis, tak peka huruf', () => {
		expect(sampleScan('dmb-0142', ADMIN)).toHaveLength(1);
		expect(sampleScan('XXX', ADMIN)).toEqual([]);
	});
	it('aksi menurut izin', () => {
		expect(sampleScan('DMB-0142', ['livestock.view'])[0].allowed_actions).toEqual(['view_detail']);
		expect(sampleScan('DMB-0142', ['trace.view'])[0].allowed_actions).toEqual(['trace']);
		expect(sampleScan('DMB-0142', ABK)).toHaveLength(1);
	});
	it('trace: bagian tanpa izin ditandai restricted dan dibuang', () => {
		const m = sampleScan('DMB-0142', ADMIN)[0];
		const t = sampleTrace('livestock', m.id, ADMIN)!;
		expect(t.livestock).toBeTruthy();
		const limited = sampleTrace('livestock', m.id, ['trace.view', 'livestock.view'])!;
		expect(limited.locations).toBeUndefined();
		expect(limited.chain.find((n) => n.key === 'location')!.restricted).toBe(true);
		expect(sampleTrace('livestock', m.id, ABK)).toBeNull();
		expect(sampleTrace('livestock', 'lain', ADMIN)).toBeNull();
	});
});

describe('Laporan Utama', () => {
	const cat = [{ id: 'sales' }, { id: 'feed' }, { id: 'livestock-population' }, { id: 'feed-stock-card' }];
	it('urut sesuai daftar, yang tidak ada di katalog (tanpa izin) dihilangkan', () => {
		expect(mainReports(cat, MAIN_REPORT_IDS).map((r) => r.id)).toEqual(['livestock-population', 'sales', 'feed-stock-card']);
	});
	it('daftar utama tidak berduplikat', () => {
		expect(new Set(MAIN_REPORT_IDS).size).toBe(MAIN_REPORT_IDS.length);
	});
});
