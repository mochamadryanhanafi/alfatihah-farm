import { describe, expect, it } from 'vitest';
import { paginateSample } from './sample';
import { activeFilterCount, firstHref, nextHref, pickQuery } from './list';

const rows = Array.from({ length: 25 }, (_, i) => ({ id: i + 1, name: i % 2 ? `Ganjil ${i}` : `Genap ${i}` }));

describe('paginateSample', () => {
	it('halaman pertama, lanjut dengan kursor, dan habis', () => {
		const p1 = paginateSample(rows, { size: 10 });
		expect(p1.items).toHaveLength(10);
		expect(p1.page).toEqual({ total: 25, has_more: true, next_cursor: '10' });
		const p3 = paginateSample(rows, { size: 10, cursor: '20' });
		expect(p3.items).toHaveLength(5);
		expect(p3.page.has_more).toBe(false);
		expect(p3.page.next_cursor).toBeNull();
	});
	it('mencari dan menyaring; total mengikuti saringan', () => {
		const r = paginateSample(rows, { q: 'ganjil', haystack: (x) => x.name });
		expect(r.filteredTotal).toBe(12);
		expect(paginateSample(rows, { filter: (x) => x.id <= 3 }).items).toHaveLength(3);
	});
	it('kursor ngawur dianggap awal', () => expect(paginateSample(rows, { cursor: 'abc' }).items[0].id).toBe(1));
	it('kosong', () => expect(paginateSample([], {}).page).toEqual({ total: 0, has_more: false, next_cursor: null }));
});

describe('helper query', () => {
	const url = new URL('http://x/invoices?status=unpaid&q=sate&cursor=10&evil=1&empty=');
	it('pickQuery hanya yang diizinkan dan tak kosong', () => {
		expect(pickQuery(url, ['status', 'q', 'cursor', 'empty', 'tidak-ada'])).toEqual({ status: 'unpaid', q: 'sate', cursor: '10' });
	});
	it('activeFilterCount mengabaikan q/cursor/sort', () => expect(activeFilterCount({ status: 'a', q: 'b', cursor: '1', customer_id: 'z' })).toBe(2));
	it('nextHref & firstHref menerima objek bergaya page.url (searchParams read-only)', () => {
		const ro = { pathname: '/tasks', searchParams: { toString: () => 'scope=team&cursor=5' } };
		expect(nextHref(ro, '15')).toBe('/tasks?scope=team&cursor=15');
		expect(firstHref(ro)).toBe('/tasks?scope=team');
	});
	it('nextHref & firstHref', () => {
		expect(nextHref(url, '20')).toContain('cursor=20');
		expect(nextHref(url, '20')).toContain('status=unpaid');
		expect(firstHref(url)).not.toContain('cursor');
		expect(firstHref(new URL('http://x/a?cursor=3'))).toBe('/a');
	});
});
