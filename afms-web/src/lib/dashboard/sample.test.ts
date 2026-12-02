import { describe, expect, it } from 'vitest';
import { pruneByPermissions, sampleDashboard, sampleTrends } from './sample';

const FARM_MANAGER = ['dashboard.view', 'livestock.*', 'weighing.*', 'farm.*', 'transfer.*', 'slaughter.*', 'carcass.view', 'inventory.view', 'customer.view'];
const ABK = ['dashboard.view', 'livestock.view', 'weighing.*', 'farm.view', 'transfer.view'];
const FINANCE = ['dashboard.view', 'livestock.view', 'invoice.*', 'finance.*', 'inventory.view'];

// Kunci yang menandai uang (💰) pada respons dashboard.
const MONEY_KEYS = /_amount$/;
function moneyKeys(o: unknown, found: string[] = []): string[] {
	if (Array.isArray(o)) o.forEach((x) => moneyKeys(x, found));
	else if (o && typeof o === 'object')
		for (const [k, v] of Object.entries(o)) {
			if (MONEY_KEYS.test(k)) found.push(k);
			moneyKeys(v, found);
		}
	return found;
}

describe('data contoh meniru penghilangan blok oleh server', () => {
	it('super admin menerima semua blok', () => {
		const d = sampleDashboard(['*'], 'this_month', '2026-11-01', '2026-11-30');
		for (const k of ['population', 'intakes', 'conditions', 'operations', 'finance', 'slaughter_storage', 'latest_alerts', 'overdue_invoices']) {
			expect(d).toHaveProperty(k);
		}
		expect(Object.keys(sampleTrends(['*'])).sort()).toEqual(['finance_monthly', 'intake_exit', 'population_vs_capacity', 'status_composition']);
	});

	it('tanpa finance.view/invoice.view: tidak ada satu pun field uang', () => {
		for (const perms of [FARM_MANAGER, ABK]) {
			const d = sampleDashboard(perms, 'this_month', '2026-11-01', '2026-11-30');
			expect(d).not.toHaveProperty('finance');
			expect(d).not.toHaveProperty('overdue_invoices');
			expect(moneyKeys(d)).toEqual([]);
			expect(moneyKeys(sampleTrends(perms))).toEqual([]);
			expect(sampleTrends(perms)).not.toHaveProperty('finance_monthly');
		}
	});

	it('finance melihat blok keuangan dan invoice jatuh tempo', () => {
		const d = sampleDashboard(FINANCE, 'this_month', '2026-11-01', '2026-11-30');
		expect(d.finance?.revenue_amount).toBeGreaterThan(0);
		expect(d.overdue_invoices?.items.length).toBeGreaterThan(0);
		expect(sampleTrends(FINANCE)).toHaveProperty('finance_monthly');
	});

	it('izin per field operasional dan gudang', () => {
		const abk = sampleDashboard(ABK, 'today', '2026-11-13', '2026-11-13');
		expect(abk.operations).toMatchObject({ pen_count: 3, weighed_today_count: 30, transferred_today_count: 4 });
		expect(abk.slaughter_storage).toBeUndefined();

		const onlyInventory = sampleDashboard(['dashboard.view', 'inventory.view'], 'this_month', '2026-11-01', '2026-11-30');
		expect(onlyInventory.slaughter_storage).toHaveProperty('cold_storage_stock_weight_g');
		expect(onlyInventory.slaughter_storage).not.toHaveProperty('slaughtered_count');
		expect(onlyInventory.operations).toBeUndefined();
	});

	it('meta.period mengikuti permintaan', () => {
		expect(sampleDashboard(['*'], 'today', '2026-11-13', '2026-11-13').meta.period).toEqual({ key: 'today', from: '2026-11-13', to: '2026-11-13' });
	});

	it('pruneByPermissions tidak mengubah objek asli', () => {
		const src = sampleDashboard(['*'], 'this_month', '2026-11-01', '2026-11-30');
		pruneByPermissions(src, []);
		expect(src).toHaveProperty('finance');
	});

	it('angka contoh konsisten', () => {
		const p = sampleDashboard(['*'], 'this_month', '2026-11-01', '2026-11-30').population!;
		expect(p.male_count + p.female_count).toBe(p.in_stock_count);
		expect(p.sold_count + p.slaughtered_count).toBe(p.exited_count);
		const f = sampleDashboard(['*'], 'this_month', '2026-11-01', '2026-11-30').finance!;
		expect(f.revenue_amount - f.expense_amount).toBe(f.profit_amount);
		const trend = sampleTrends(['*']).finance_monthly!;
		for (const m of trend) expect(m.revenue_amount - m.expense_amount).toBe(m.profit_amount);
	});
});
