import { describe, expect, it } from 'vitest';
import { APPROVE_MAX, approveSummary, isFatalStatus, readApproveIds, validateApproveIds, type ApproveOutcome } from './approveBulk';

const out = (over: Partial<ApproveOutcome> = {}): ApproveOutcome => ({ requested: 5, approved: 5, already: 0, failed: [], stopped: null, ...over });

describe('setujui kematian massal', () => {
	it('membaca id unik tanpa yang kosong', () => {
		const fd = new FormData();
		for (const v of ['a', ' b ', '', 'a', 'c']) fd.append('ids', v);
		expect(readApproveIds(fd)).toEqual(['a', 'b', 'c']);
	});

	it('memvalidasi jumlah pilihan', () => {
		expect(validateApproveIds([])).toBe('Pilih laporan kematian terlebih dahulu.');
		expect(validateApproveIds(['x'])).toBeNull();
		expect(validateApproveIds(Array.from({ length: APPROVE_MAX }, (_, i) => String(i)))).toBeNull();
		expect(validateApproveIds(Array.from({ length: APPROVE_MAX + 1 }, (_, i) => String(i)))).toBe('Maksimal 100 laporan sekali proses.');
	});

	it('galat menyeluruh menghentikan proses; galat per catatan tidak', () => {
		for (const s of [0, 401, 403, 429, 500, 501, 503]) expect(isFatalStatus(s)).toBe(true);
		for (const s of [404, 409, 422]) expect(isFatalStatus(s)).toBe(false);
	});

	it('ringkasan hasil', () => {
		expect(approveSummary(out())).toBe('5 dari 5 laporan kematian disetujui.');
		expect(approveSummary(out({ approved: 3, already: 1, failed: [{ id: 'z', message: 'x' }] }))).toBe('3 dari 5 laporan kematian disetujui. 1 sudah disetujui sebelumnya. 1 gagal.');
		expect(approveSummary(out({ approved: 2, stopped: 'Sesi berakhir.' }))).toBe('2 dari 5 laporan kematian disetujui. 3 belum diproses.');
	});
});
