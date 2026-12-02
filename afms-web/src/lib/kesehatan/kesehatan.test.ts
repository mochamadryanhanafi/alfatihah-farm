import { describe, expect, it } from 'vitest';
import { DESTINATION_LABEL, kgToGrams, label, locationText, medicineText, QUARANTINE_STATUS_LABEL, sexBreed, signedPercent, signedWeight } from './labels';
import {
	SAMPLE_DATE,
	sampleHealth,
	sampleHealthDetail,
	sampleOverdue,
	sampleQuarantineDetail,
	sampleQuarantines,
	sampleWeighings
} from './sample';

describe('label & format', () => {
	it('label enum dikenal & tak dikenal', () => {
		expect(label(QUARANTINE_STATUS_LABEL, 'cleared')).toBe('Clearance');
		expect(label(DESTINATION_LABEL, 'stay')).toBe('Tetap di blok ini');
		expect(label(QUARANTINE_STATUS_LABEL, 'zzz')).toBe('zzz');
		expect(label(QUARANTINE_STATUS_LABEL, null)).toBe('—');
	});
	it('lokasi, jenis ternak, obat', () => {
		expect(locationText({ pen_id: '1', pen_name: 'Kandang 2', block_id: '2', block_code: 'A1', is_quarantine_block: false })).toBe('Kandang 2 · A1');
		expect(locationText({ pen_id: '1', pen_name: 'Kandang 2', block_id: null, block_code: null, is_quarantine_block: false })).toBe('Kandang 2');
		expect(locationText(null)).toBe('—');
		expect(sexBreed('male', 'Dorper')).toBe('Jantan · Dorper');
		expect(medicineText({ name: 'B-Kompleks' }, '2 ml')).toBe('B-Kompleks (2 ml)');
		expect(medicineText(null, null)).toBe('—');
	});
	it('selisih bertanda', () => {
		expect(signedWeight(900)).toBe('+0,9 kg');
		expect(signedWeight(-1500)).toBe('-1,5 kg');
		expect(signedWeight(0)).toBe('0 kg');
		expect(signedWeight(null)).toBe('—');
		expect(signedPercent(2.3)).toBe('+2,3%');
		expect(signedPercent(-33.3)).toBe('-33,3%');
	});
	it('kg → gram', () => {
		expect(kgToGrams('38,5')).toBe(38500);
		expect(kgToGrams('38.5')).toBe(38500);
		expect(kgToGrams(' 40 ')).toBe(40000);
		expect(kgToGrams('')).toBeNull();
		expect(kgToGrams('abc')).toBeNull();
		expect(kgToGrams('-3')).toBeNull();
	});
});

describe('data contoh', () => {
	it('penimbangan: tanggal contoh terisi, tanggal lain kosong', () => {
		const a = sampleWeighings({ date: SAMPLE_DATE });
		expect(a.items.length).toBeGreaterThan(0);
		expect(a.summary.weighed_count).toBe(12);
		const b = sampleWeighings({ date: '2026-01-01' });
		expect(b.items).toHaveLength(0);
		expect(b.summary.weighed_count).toBe(0);
		expect(sampleWeighings({ date: SAMPLE_DATE, q: 'zzz-tak-ada' }).items).toHaveLength(0);
	});
	it('ternak belum ditimbang: ada yang belum pernah & yang terlambat', () => {
		const { items, total } = sampleOverdue();
		expect(total).toBe(items.length);
		expect(items.some((o) => o.last_weighed_on === null)).toBe(true);
		expect(items.some((o) => o.last_weighed_on !== null)).toBe(true);
	});
	it('kesehatan: paging kursor & saringan status', () => {
		const p1 = sampleHealth({});
		expect(p1.items).toHaveLength(10);
		expect(p1.page.has_more).toBe(true);
		const q = sampleHealth({ statusAfter: 'quarantine' });
		expect(q.items.every((h) => h.status_after === 'quarantine')).toBe(true);
	});
	it('detail kesehatan: fixture, turunan dari daftar, dan tak ditemukan', () => {
		const first = sampleHealth({}).items[0];
		expect(sampleHealthDetail(first.id)?.livestock.eartag).toBe(first.livestock.eartag);
		expect(sampleHealthDetail('tidak-ada')).toBeNull();
	});
	it('karantina: tab aktif/riwayat/semua', () => {
		const act = sampleQuarantines({ tab: 'active' });
		expect(act.items.every((x) => x.status === 'active')).toBe(true);
		const his = sampleQuarantines({ tab: 'history' });
		expect(his.items.every((x) => x.status !== 'active')).toBe(true);
		const all = sampleQuarantines({ tab: 'all' });
		expect(all.page.total).toBe(act.page.total! + his.page.total!);
	});
	it('detail karantina: aksi akhiri hanya untuk yang aktif', () => {
		for (const x of sampleQuarantines({ tab: 'all' }).items) {
			const d = sampleQuarantineDetail(x.id)!;
			expect(d.allowed_actions?.includes('end') ?? false).toBe(x.status === 'active');
		}
		expect(sampleQuarantineDetail('tidak-ada')).toBeNull();
	});
	it('tidak ada field rupiah', () => {
		const all = JSON.stringify([sampleHealth({}).items, sampleQuarantines({ tab: 'all' }).items, sampleWeighings({ date: SAMPLE_DATE }).items]);
		expect(all).not.toMatch(/price|cost|rupiah|_idr|harga/i);
	});
});
