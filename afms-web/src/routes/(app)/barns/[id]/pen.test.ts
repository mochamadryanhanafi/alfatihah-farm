import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { samplePen, samplePens } from '#lib/kandang/sample';
import Page from './+page.svelte';

/** API sebelum 31 Des 2026 tidak mengirim `blocks` untuk kandang tanpa blok; halaman tidak boleh galat 500. */
describe('Detail Kandang tanpa blok', () => {
	it.each([
		['blocks tidak dikirim', undefined],
		['blocks kosong', []]
	])('%s → halaman tetap tampil', (_, blocks) => {
		const base = samplePen(['*'], samplePens(['*'], {}).data[0].id);
		const pen = { ...base, name: 'Kandang Uji', block_count: 0, unassigned_count: 109, blocks };
		const { body } = render(Page as never, { props: { data: { pen, transfers: [], handovers: [], canViewAnimals: true, sample: false } } as never });
		expect(body).toContain('Kandang ini belum punya blok.');
		expect(body).toContain('109 ekor belum punya blok.');
	});
});
