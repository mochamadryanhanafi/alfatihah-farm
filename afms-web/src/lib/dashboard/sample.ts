// DATA CONTOH (fiktif) bentuk respons /v1/dashboard dan /v1/dashboard/trends.
// Dipakai HANYA saat API membalas 501 (endpoint belum diimplementasikan) agar halaman bisa dibangun dan
// dilihat. Meniru perilaku server: blok yang izinnya tak ada dihilangkan (lihat pruneByPermissions).
// Angka populasi mengikuti contoh di afms-api/docs/endpoints/07-web-admin.md §6.7.
import { can } from '#lib/auth/can';
import type { Dashboard, PeriodKey, Trends } from './types';

const FULL: Dashboard = {
	meta: { period: { key: 'this_month', from: '2026-11-01', to: '2026-11-30' } },
	population: {
		in_stock_count: 421,
		male_count: 255,
		female_count: 166,
		active_count: 398,
		ready_to_slaughter_count: 64,
		sick_count: 12,
		quarantined_count: 11,
		sold_count: 20,
		slaughtered_count: 8,
		exited_count: 28,
		dead_count: 2
	},
	intakes: {
		today: { head_count: 6, initial_weight_g: 148_500 },
		this_week: { head_count: 24, initial_weight_g: 612_000 },
		this_month: { head_count: 61, initial_weight_g: 1_540_500 },
		top_supplier: { id: 'sample-supplier', name: 'CV Sumber Ternak Makmur', head_count: 38 }
	},
	conditions: {
		items: [
			{ condition: 'healthy', count: 389 },
			{ condition: 'sick', count: 12 },
			{ condition: 'weak', count: 9 },
			{ condition: 'adapting', count: 11 }
		],
		quarantined_count: 11
	},
	operations: {
		pen_count: 3,
		capacity: 480,
		utilization_percent: 87.7,
		block_count: 24,
		empty_block_count: 1,
		weighed_today_count: 30,
		transferred_today_count: 4
	},
	finance: {
		revenue_amount: 136_000_000,
		expense_amount: 98_750_000,
		profit_amount: 37_250_000,
		margin_percent: 27.4,
		receivable_amount: 21_500_000
	},
	slaughter_storage: {
		slaughtered_count: 8,
		yield_percent: 48.6,
		carcass_count: 9,
		cold_storage_stock_weight_g: 233_400,
		utilization_percent: 21.7,
		near_expiry_count: 2,
		expired_count: 1
	},
	latest_alerts: [
		{ id: 'a1', type: 'invoice_overdue', severity: 'important', title: 'Invoice jatuh tempo', message: 'INV-2026-10-0019 lewat jatuh tempo 7 hari.', is_read: false, created_at: '2026-11-13T09:12:00+07:00' },
		{ id: 'a2', type: 'cold_storage_expiry', severity: 'warning', title: 'Stok hampir kedaluwarsa', message: '2 LOT di Cold Storage Utama kedaluwarsa dalam 1 hari.', is_read: false, created_at: '2026-11-13T08:40:00+07:00' },
		{ id: 'a3', type: 'livestock_sick', severity: 'warning', title: 'Ternak sakit bertambah', message: '3 ekor ternak baru dicatat sakit di Kandang 3.', is_read: true, created_at: '2026-11-12T16:05:00+07:00' }
	],
	overdue_invoices: {
		count: 2,
		outstanding_amount: 9_800_000,
		items: [
			{ id: 'i1', number: 'INV-2026-10-0019', customer_name: 'PT Aqiqah Berkah Nusantara', due_date: '2026-11-06', days_overdue: 7, outstanding_amount: 5_600_000 },
			{ id: 'i2', number: 'INV-2026-11-0004', customer_name: 'Bu Tini', due_date: '2026-11-10', days_overdue: 3, outstanding_amount: 4_200_000 }
		]
	}
};

const TRENDS: Trends = {
	finance_monthly: [
		{ month: '2026-06', revenue_amount: 88_000_000, expense_amount: 71_000_000, profit_amount: 17_000_000 },
		{ month: '2026-07', revenue_amount: 102_500_000, expense_amount: 80_200_000, profit_amount: 22_300_000 },
		{ month: '2026-08', revenue_amount: 175_000_000, expense_amount: 128_000_000, profit_amount: 47_000_000 },
		{ month: '2026-09', revenue_amount: 119_000_000, expense_amount: 90_500_000, profit_amount: 28_500_000 },
		{ month: '2026-10', revenue_amount: 124_000_000, expense_amount: 94_000_000, profit_amount: 30_000_000 },
		{ month: '2026-11', revenue_amount: 136_000_000, expense_amount: 98_750_000, profit_amount: 37_250_000 }
	],
	population_vs_capacity: [
		{ pen: { id: 'p1', name: 'Kandang 1' }, population: 150, capacity: 160 },
		{ pen: { id: 'p2', name: 'Kandang 2' }, population: 148, capacity: 160 },
		{ pen: { id: 'p3', name: 'Kandang 3' }, population: 123, capacity: 160 }
	],
	status_composition: [
		{ status: 'active', count: 421 },
		{ status: 'sold_alive', count: 20 },
		{ status: 'slaughtered', count: 8 },
		{ status: 'dead', count: 2 }
	],
	intake_exit: {
		granularity: 'day',
		points: [
			{ bucket: '2026-11-03', intake_count: 12, exit_count: 4 },
			{ bucket: '2026-11-05', intake_count: 8, exit_count: 6 },
			{ bucket: '2026-11-07', intake_count: 15, exit_count: 3 },
			{ bucket: '2026-11-10', intake_count: 10, exit_count: 9 },
			{ bucket: '2026-11-12', intake_count: 16, exit_count: 6 }
		]
	}
};

/** Meniru server: buang blok/seri yang izinnya tidak ada. Tanpa `finance.view` tak ada satu pun field uang. */
export function pruneByPermissions<T extends Dashboard | Trends>(data: T, permissions: readonly string[]): T {
	const out: Record<string, unknown> = { ...data };
	const drop = (key: string, perm: string) => {
		if (!can(permissions, perm)) delete out[key];
	};
	if ('meta' in out) {
		drop('population', 'livestock.view');
		drop('intakes', 'livestock.view');
		drop('conditions', 'livestock.view');
		drop('finance', 'finance.view');
		drop('overdue_invoices', 'invoice.view');
		const ops = { ...((out.operations as Dashboard['operations']) ?? {}) };
		if (!can(permissions, 'farm.view')) {
			delete ops.pen_count;
			delete ops.capacity;
			delete ops.utilization_percent;
			delete ops.block_count;
			delete ops.empty_block_count;
		}
		if (!can(permissions, 'weighing.view')) delete ops.weighed_today_count;
		if (!can(permissions, 'transfer.view')) delete ops.transferred_today_count;
		if (Object.keys(ops).length) out.operations = ops;
		else delete out.operations;
		const ss = { ...((out.slaughter_storage as Dashboard['slaughter_storage']) ?? {}) };
		if (!can(permissions, 'slaughter.view')) {
			delete ss.slaughtered_count;
			delete ss.yield_percent;
		}
		if (!can(permissions, 'carcass.view')) delete ss.carcass_count;
		if (!can(permissions, 'inventory.view')) {
			delete ss.cold_storage_stock_weight_g;
			delete ss.utilization_percent;
			delete ss.near_expiry_count;
			delete ss.expired_count;
		}
		if (Object.keys(ss).length) out.slaughter_storage = ss;
		else delete out.slaughter_storage;
	} else {
		drop('finance_monthly', 'finance.view');
		drop('population_vs_capacity', 'farm.view');
		drop('status_composition', 'livestock.view');
		drop('intake_exit', 'livestock.view');
	}
	return out as T;
}

export function sampleDashboard(permissions: readonly string[], period: PeriodKey, from: string, to: string): Dashboard {
	const d = structuredClone(FULL);
	d.meta.period = { key: period, from, to };
	return pruneByPermissions(d, permissions);
}

export function sampleTrends(permissions: readonly string[]): Trends {
	return pruneByPermissions(structuredClone(TRENDS), permissions);
}
