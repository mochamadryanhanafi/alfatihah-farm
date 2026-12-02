import { describe, expect, it } from 'vitest';
import { RELEASE_PARTNER, bulkBody, bulkFieldName, bulkHash, bulkParams, bulkSummary, readBulk, validateBulk, type BulkValues } from './bulk';

const TODAY = '2026-11-26';
const base = (over: Partial<BulkValues> = {}): BulkValues => ({
	action: 'change_condition',
	ids: ['a', 'b'],
	all_filtered: false,
	expected_count: '',
	to_pen_id: '',
	to_block_id: '',
	reason: 'other',
	note: '',
	date: '',
	partner_id: '',
	condition: 'weak',
	exit_category: '',
	exit_date: '',
	destination: '',
	exit_note: '',
	...over
});

describe('aksi massal ternak', () => {
	it('readBulk membaca ids berulang dan bawaan alasan `other`', () => {
		const fd = new FormData();
		fd.append('action', 'move_pen');
		fd.append('ids', 'a');
		fd.append('ids', 'b');
		fd.append('all_filtered', '1');
		const v = readBulk(fd);
		expect(v.ids).toEqual(['a', 'b']);
		expect(v.reason).toBe('other');
		expect(v.all_filtered).toBe(true);
	});

	it('validasi: aksi tak dikenal, pilihan kosong, > 500', () => {
		expect(validateBulk(base({ action: 'zzz' }), TODAY)).toEqual({ action: 'Aksi tidak dikenal.' });
		expect(validateBulk(base({ ids: [] }), TODAY).selection).toBe('Pilih ternak terlebih dahulu.');
		expect(validateBulk(base({ ids: Array.from({ length: 501 }, (_, i) => String(i)) }), TODAY).selection).toBe('Maksimal 500 ternak per aksi.');
		expect(validateBulk(base({ ids: [], all_filtered: true, expected_count: '600' }), TODAY).selection).toBe('Maksimal 500 ternak per aksi.');
		expect(validateBulk(base({ ids: [], all_filtered: true, expected_count: '12' }), TODAY)).toEqual({});
	});

	it('validasi per aksi menampilkan semua galat sekaligus', () => {
		expect(validateBulk(base({ action: 'move_pen' }), TODAY)).toEqual({ to_pen_id: 'Kandang tujuan wajib dipilih.' });
		expect(validateBulk(base({ action: 'move_pen', to_pen_id: 'p', date: '2026-12-01', reason: 'x' }), TODAY)).toMatchObject({
			date: 'Tanggal mutasi tidak boleh melewati hari ini.',
			reason: 'Alasan mutasi wajib dipilih.'
		});
		expect(validateBulk(base({ action: 'assign_partner' }), TODAY)).toHaveProperty('partner_id');
		expect(validateBulk(base({ action: 'change_condition', condition: 'sick' }), TODAY)).toHaveProperty('condition'); // Sakit tidak tersedia
		expect(validateBulk(base({ action: 'mark_exited', exit_category: 'sold' }), TODAY).exit_category).toBe('Jenis keluar wajib dipilih.');
	});

	it('params per aksi; melepas mitra mengirim null', () => {
		expect(bulkParams(base({ action: 'assign_partner', partner_id: RELEASE_PARTNER }))).toEqual({ partner_id: null });
		expect(bulkParams(base({ action: 'assign_partner', partner_id: 'm1' }))).toEqual({ partner_id: 'm1' });
		expect(bulkParams(base({ action: 'change_condition', condition: 'nursing' }))).toEqual({ condition: 'nursing' });
		expect(bulkParams(base({ action: 'mark_exited', exit_category: 'grant', destination: ' Masjid ', exit_note: '' }))).toEqual({
			exit_category: 'grant',
			exit_date: undefined,
			destination: 'Masjid',
			note: undefined
		});
	});

	it('badan: ids atau filter+expected_count; dry_run mengikuti fase', () => {
		expect(bulkBody(base(), {}, true)).toEqual({ action: 'change_condition', selection: { ids: ['a', 'b'] }, params: { condition: 'weak' }, dry_run: true });
		const b = bulkBody(base({ ids: [], all_filtered: true, expected_count: '12' }), { status: 'active' }, false);
		expect(b.selection).toEqual({ filter: { status: 'active' }, expected_count: 12 });
		expect(b.dry_run).toBe(false);
	});

	it('hash pratinjau: stabil terhadap urutan ids, berubah bila params/pilihan berubah, tidak bergantung dry_run', () => {
		const h = bulkHash(base({ ids: ['a', 'b'] }), {});
		expect(bulkHash(base({ ids: ['b', 'a'] }), {})).toBe(h);
		expect(bulkHash(base({ condition: 'nursing' }), {})).not.toBe(h);
		expect(bulkHash(base({ ids: ['a'] }), {})).not.toBe(h);
		expect(bulkHash(base({ ids: [], all_filtered: true, expected_count: '5' }), { status: 'active' })).not.toBe(bulkHash(base({ ids: [], all_filtered: true, expected_count: '5' }), { status: 'all' }));
	});

	it('peta nama field galat API', () => {
		expect(bulkFieldName('move_pen', 'params.to_pen_id')).toBe('to_pen_id');
		expect(bulkFieldName('mark_exited', 'params.note')).toBe('exit_note');
		expect(bulkFieldName('move_pen', 'params.note')).toBe('note');
		expect(bulkFieldName('move_pen', 'selection.ids')).toBe('selection');
	});

	it('ringkasan pratinjau vs komit', () => {
		const r = { action: 'x', dry_run: true, requested: 12, succeeded: 11, failed: 1, results: [] };
		expect(bulkSummary(r)).toContain('11 akan berhasil');
		expect(bulkSummary({ ...r, dry_run: false })).toContain('11 berhasil');
	});
});
