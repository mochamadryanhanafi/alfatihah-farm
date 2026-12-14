import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ApiResult } from './api';

const calls: Record<string, unknown>[] = [];
let replies: ApiResult<unknown[]>[] = [];
vi.mock('./api', () => ({
	api: vi.fn(async (_e: unknown, _p: string, o: { query: Record<string, unknown> }) => {
		calls.push(o.query);
		return replies.shift();
	})
}));

const { domainIsEmpty, showDummy } = await import('./empty-domain');
const { isEmptyUnfiltered, withoutActions } = await import('./list');

const ok = (data: unknown[]): ApiResult<unknown[]> => ({ ok: true, status: 200, data, headers: new Headers() });
const fail = (status: number): ApiResult<unknown[]> => ({ ok: false, error: { status, code: 'x', message: 'x' } as never });
const ev = {} as never;

beforeEach(() => {
	calls.length = 0;
	replies = [];
});

describe('isEmptyUnfiltered', () => {
	it('kosong tanpa saringan (sort boleh) → true', () => {
		expect(isEmptyUnfiltered(ok([]), {})).toBe(true);
		expect(isEmptyUnfiltered(ok([]), { sort: 'date' })).toBe(true);
	});
	it('ada baris, saringan, kursor, atau galat → false', () => {
		expect(isEmptyUnfiltered(ok([{}]), {})).toBe(false);
		expect(isEmptyUnfiltered(ok([]), { q: 'x' })).toBe(false);
		expect(isEmptyUnfiltered(ok([]), { cursor: 'c' })).toBe(false);
		expect(isEmptyUnfiltered(fail(501), {})).toBe(false);
	});
});

describe('domainIsEmpty', () => {
	it('period=all kosong → true; ada data di periode lain → false', async () => {
		replies = [ok([])];
		expect(await domainIsEmpty(ev, '/v1/x')).toBe(true);
		expect(calls[0]).toEqual({ period: 'all', limit: 1 });
		replies = [ok([{}])];
		expect(await domainIsEmpty(ev, '/v1/x')).toBe(false);
	});
	it('period ditolak (400) → coba tanpa periode', async () => {
		replies = [fail(400), ok([])];
		expect(await domainIsEmpty(ev, '/v1/x')).toBe(true);
		expect(calls[1]).toEqual({ limit: 1 });
	});
	it('galat lain → false (tidak menampilkan dummy)', async () => {
		replies = [fail(503)];
		expect(await domainIsEmpty(ev, '/v1/x')).toBe(false);
	});
});

describe('showDummy', () => {
	it('hanya bila daftar kosong tanpa saringan DAN domain kosong', async () => {
		replies = [ok([])];
		expect(await showDummy(ev, ok([]), {}, '/v1/x')).toBe(true);
		expect(await showDummy(ev, ok([]), { q: 'a' }, '/v1/x')).toBe(false);
		expect(await showDummy(ev, ok([{}]), {}, '/v1/x')).toBe(false);
		expect(calls).toHaveLength(1); // tidak ada probe bila daftar tidak kosong / tersaring
	});
});

describe('withoutActions', () => {
	it('mengosongkan allowed_actions, objek lain apa adanya', () => {
		expect(withoutActions({ id: 'a', allowed_actions: ['void'] })).toEqual({ id: 'a', allowed_actions: [] });
		expect(withoutActions({ id: 'b' })).toEqual({ id: 'b' });
	});
});
