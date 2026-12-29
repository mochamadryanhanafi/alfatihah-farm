import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'svelte/server';

const api = vi.hoisted(() => vi.fn());
vi.mock('#lib/server/api', async (original) => ({ ...(await original<object>()), api }));
vi.mock('$app/state', () => ({ navigating: { to: null }, page: { url: new URL('http://x/weighings'), form: null, data: {} } }));

import { load } from './+page.server';
import Page from './+page.svelte';

const row = (i: number, last: string | null) => ({
	livestock: { id: `${last}-${i}`, eartag: `T-${i}`, location: null },
	last_weight_g: 20000,
	last_weighed_on: last,
	days_since_last_weighing: last ? 60 : null
});
const summary = { weighed_count: 0, avg_weight_g: 0, never_weighed_count: 410, overdue_count: 537 };

/** Server tiruan: halaman dibatasi `limit`, yang belum pernah ditimbang selalu di depan (kontrak 02-ternak §5.12). */
function serve(lateFails = false) {
	api.mockImplementation(async (_e: unknown, path: string, o: { query: { group?: string; limit?: number } }) => {
		if (path === '/v1/weighings') return { ok: true, data: [], page: { total: 0 }, summary };
		if (path !== '/v1/weighings/overdue') return { ok: true, data: [] };
		if (lateFails && o.query.group === 'late') return { ok: false, status: 503, error: { code: 'x', message: 'Server sibuk.' } };
		const all = [...Array.from({ length: 410 }, (_, i) => row(i, null)), ...Array.from({ length: 127 }, (_, i) => row(i, '2026-10-05'))];
		const rows = all.filter((r) => !o.query.group || (o.query.group === 'never') === (r.last_weighed_on === null));
		return { ok: true, data: rows.slice(0, o.query.limit ?? 20), page: { total: rows.length } };
	});
}

async function html() {
	const event = { url: new URL('http://x/weighings'), parent: async () => ({ permissions: ['weighing.view'] }) };
	const data = await load(event as never);
	const { body } = render(Page as never, { props: { data, form: null } as never });
	return body.replace(/<!--.*?-->/gs, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ');
}

describe('Penimbangan: angka kartu = angka tabel', () => {
	beforeEach(() => api.mockReset());

	it('410 belum pernah dan 127 lewat jadwal, walau melebihi satu halaman API', async () => {
		serve();
		const t = await html();
		expect(t.match(/Belum Pernah Ditimbang 410/g)).toHaveLength(2);
		expect(t.match(/Lewat Jadwal Timbang 127/g)).toHaveLength(2);
		expect(t).toContain('Menampilkan 5 dari 410 ternak');
		expect(t).toContain('Menampilkan 5 dari 127 ternak');
		expect(t).not.toContain('Tidak ada ternak');
	});

	it('daftar gagal dimuat tampil sebagai galat, bukan "Tidak ada ternak"', async () => {
		serve(true);
		const t = await html();
		expect(t).toContain('Server sibuk.');
		expect(t).not.toContain('Tidak ada ternak');
	});
});
