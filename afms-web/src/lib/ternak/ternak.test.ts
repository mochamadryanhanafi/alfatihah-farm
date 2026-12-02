import { describe, expect, it } from 'vitest';
import { EXIT_CATEGORY_LABEL, STATUS_LABEL, fileSize, label, locationText, signedKg } from './labels';
import { INTAKE_PERIODS, periodRange, resolvePeriod } from './period';
import {
	sampleExitDetail,
	sampleExits,
	sampleIntakes,
	sampleLivestockDetail,
	sampleLivestockList,
	sampleLivestockTab,
	sampleMortalities,
	sampleMortalityDetail
} from './sample';

const FARM_MANAGER = ['livestock.*', 'weighing.*', 'mortality.*', 'exit.view'];
const ABK = ['livestock.view', 'mortality.view', 'mortality.manage'];
const FINANCE = ['livestock.view', 'finance.*', 'exit.view', 'mortality.view'];

const MONEY = /_amount$/;
function moneyKeys(o: unknown, found: string[] = []): string[] {
	if (Array.isArray(o)) o.forEach((x) => moneyKeys(x, found));
	else if (o && typeof o === 'object')
		for (const [k, v] of Object.entries(o)) {
			if (MONEY.test(k)) found.push(k);
			moneyKeys(v, found);
		}
	return found;
}

describe('label & format', () => {
	it('enum dikenal dan tak dikenal', () => {
		expect(label(STATUS_LABEL, 'sold_alive')).toBe('Terjual Hidup');
		expect(label(EXIT_CATEGORY_LABEL, 'farm_transfer')).toBe('Pindah Farm');
		expect(label(STATUS_LABEL, 'baru')).toBe('baru');
	});
	it('lokasi, ukuran berkas, selisih bobot', () => {
		expect(locationText({ pen_name: 'Kandang 2', block_code: 'A1' })).toBe('Kandang 2 · A1');
		expect(locationText({ pen_name: 'Kandang 2', block_code: null })).toBe('Kandang 2');
		expect(locationText(null)).toBe('—');
		expect(fileSize(512)).toBe('512 B');
		expect(fileSize(1536)).toBe('1,5 KB');
		expect(fileSize(2 * 1024 * 1024)).toBe('2 MB');
		expect(signedKg(1700)).toBe('+1,7 kg');
		expect(signedKg(-500)).toBe('-0,5 kg');
		expect(signedKg(0)).toBe('0 kg');
	});
});

describe('periode', () => {
	it('rentang minggu (Senin) dan bulan', () => {
		expect(periodRange('this_week', '2026-11-13')).toEqual({ from: '2026-11-09', to: '2026-11-15' });
		expect(periodRange('this_month', '2026-11-13')).toEqual({ from: '2026-11-01', to: '2026-11-30' });
		expect(periodRange('all', '2026-11-13')).toBeNull();
		expect(periodRange('custom', '2026-11-13', '2026-11-10', '2026-11-05')).toBeNull();
	});
	it('resolvePeriod: bawaan, kunci di luar daftar, custom salah', () => {
		const t = '2026-11-13';
		expect(resolvePeriod(new URL('http://x/a'), INTAKE_PERIODS, t).key).toBe('this_month');
		expect(resolvePeriod(new URL('http://x/a?period=this_year'), INTAKE_PERIODS, t).key).toBe('this_month');
		const bad = resolvePeriod(new URL('http://x/a?period=custom&from=2026-11-10&to=2026-11-05'), INTAKE_PERIODS, t);
		expect(bad.key).toBe('this_month');
		expect(bad.customInvalid).toBe(true);
		const ok = resolvePeriod(new URL('http://x/a?period=custom&from=2026-11-01&to=2026-11-05'), INTAKE_PERIODS, t);
		expect(ok.query).toEqual({ period: 'custom', from: '2026-11-01', to: '2026-11-05' });
	});
});

describe('data contoh Master Data', () => {
	it('paging 20 baris dan total mengikuti saringan', () => {
		const all = sampleLivestockList({});
		expect(all.items).toHaveLength(20);
		expect(all.page.has_more).toBe(true);
		const active = sampleLivestockList({ status: 'active' });
		expect(active.page.total).toBeLessThanOrEqual(all.page.total!);
		const none = sampleLivestockList({ q: 'ZZZ' });
		expect(none.items).toHaveLength(0);
		expect(none.page.total).toBe(0);
		const sick = sampleLivestockList({ status: 'active', condition: 'sick' });
		expect(sick.items.every((r) => r.condition === 'sick')).toBe(true);
	});
	it('detail: uang hanya untuk finance.view; detail turunan dari baris daftar', () => {
		const detailId = '01930000-0000-7000-8000-000000001037';
		expect(moneyKeys(sampleLivestockDetail(detailId, FINANCE))).not.toHaveLength(0);
		expect(moneyKeys(sampleLivestockDetail(detailId, FARM_MANAGER))).toHaveLength(0);
		expect(moneyKeys(sampleLivestockDetail(detailId, ABK))).toHaveLength(0);
		const row = sampleLivestockList({}).items[0];
		const derived = sampleLivestockDetail(row.id, ABK)!;
		expect(derived.eartag).toBe(row.eartag);
		expect(derived.allowed_actions).toEqual([]);
		expect(sampleLivestockDetail('tidak-ada', ABK)).toBeNull();
	});
	it('tab: hanya ternak yang punya berkas contoh yang berisi', () => {
		const t = sampleLivestockTab('01930000-0000-7000-8000-000000001037', 'bobot');
		expect(t.tab === 'bobot' && t.rows.length).toBeGreaterThan(0);
		const e = sampleLivestockTab('lain', 'dokumen');
		expect(e.tab === 'dokumen' && e.rows).toHaveLength(0);
	});
});

describe('data contoh Ternak Masuk / Keluar', () => {
	it('ringkasan mengikuti periode; q tidak memengaruhi ringkasan', () => {
		const nov = sampleIntakes({ range: { from: '2026-11-01', to: '2026-11-30' } });
		expect(nov.summary.intake_count).toBe(nov.page.total);
		expect(nov.summary.by_date.reduce((s, d) => s + d.count, 0)).toBe(nov.summary.intake_count);
		const q = sampleIntakes({ range: { from: '2026-11-01', to: '2026-11-30' }, q: 'ZZZ' });
		expect(q.items).toHaveLength(0);
		expect(q.summary.intake_count).toBe(nov.summary.intake_count);
		const empty = sampleIntakes({ range: { from: '2020-01-01', to: '2020-01-02' } });
		expect(empty.summary).toMatchObject({ intake_count: 0, avg_initial_weight_g: 0, top_supplier: null });
	});
	it('keluar: total mencakup semua kategori; detail turunan', () => {
		const r = sampleExits({ range: null });
		expect(r.summary.total_count).toBe(r.page.total);
		expect(r.summary.sold_count + r.summary.dead_count + r.summary.slaughtered_count).toBeLessThanOrEqual(r.summary.total_count);
		const only = sampleExits({ range: null, category: 'sold' });
		expect(only.items.every((x) => x.category === 'sold')).toBe(true);
		expect(sampleExitDetail(r.items[0].id)?.number).toBe(r.items[0].number);
		expect(sampleExitDetail('x')).toBeNull();
	});
});

describe('data contoh Kematian: ABK tanpa rupiah', () => {
	it('daftar & ringkasan', () => {
		const fm = sampleMortalities({ range: null }, FARM_MANAGER);
		expect(moneyKeys(fm)).not.toHaveLength(0); // mortality.approve membuka kerugian
		const fin = sampleMortalities({ range: null }, FINANCE);
		expect(typeof fin.summary.loss_amount).toBe('number');
		const abk = sampleMortalities({ range: null }, ABK);
		expect(moneyKeys(abk)).toHaveLength(0);
		expect(abk.summary.loss_amount).toBeUndefined();
		expect(abk.summary.pending_approval_count).toBe(fm.summary.pending_approval_count);
	});
	it('detail: uang & aksi setuju sesuai izin', () => {
		const id = '01930000-0000-7000-8000-000000010705';
		expect(moneyKeys(sampleMortalityDetail(id, ABK))).toHaveLength(0);
		expect(sampleMortalityDetail(id, ABK)!.allowed_actions).not.toContain('approve');
		expect(sampleMortalityDetail(id, FARM_MANAGER)!.allowed_actions).toContain('approve');
		expect(sampleMortalityDetail(id, FINANCE)!.allowed_actions).not.toContain('approve');
		expect(typeof sampleMortalityDetail(id, FINANCE)!.loss_amount).toBe('number');
	});
});
