// Proxy BFF untuk pemilih (lookup): browser tidak memegang token, jadi pencarian/paging pemilih lewat server web.
// Hanya nama lookup milik modul Ternak yang diteruskan (daftar putih); izin & lingkup farm ditegakkan API.
import { json, type RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';

const NAMES = new Set(['livestock', 'breeds', 'treatment-types', 'health-complaints', 'mortality-causes', 'pens', 'blocks', 'suppliers', 'partners', 'employees', 'stock-items']);
const PASS = ['q', 'limit', 'cursor', 'pen_id', 'with_occupancy', 'kind', 'status', 'sex', 'exclude_id', 'is_quarantined'];

export async function lookupGet(event: RequestEvent, name: string): Promise<Response> {
	if (!NAMES.has(name)) return json({ error: 'Pilihan tidak dikenal.' }, { status: 404 });
	const query: Record<string, string> = {};
	for (const k of PASS) {
		const v = event.url.searchParams.get(k);
		if (v) query[k] = v;
	}
	const r = await api<unknown[]>(event, `/v1/lookups/${name}`, { query });
	if (!r.ok) return json({ error: r.error.message }, { status: r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503 });
	const page = (r.page ?? {}) as { next_cursor?: string | null; has_more?: boolean; total?: number };
	return json({ items: r.data ?? [], next_cursor: page.next_cursor ?? null, has_more: Boolean(page.has_more), total: page.total ?? null });
}
