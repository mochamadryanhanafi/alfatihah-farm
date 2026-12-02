import type { PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { sampleSearch, searchScopes } from '#lib/umum/sample';
import type { SearchResult } from '#lib/umum/types';

/** Pesan kontrak 01 §5.13 (`q` 2–64 karakter). */
const TOO_SHORT = 'Ketik minimal 2 huruf atau angka.';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	// Pencarian tidak punya izin khusus: cakupan grup mengikuti izin (01 §3.9), disaring server.
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 64);
	const scopes = searchScopes(permissions);
	const base = { q, scopes, result: null as SearchResult | null, hint: null as string | null, sample: false, loadError: null as string | null };

	if (q.length === 0) return base;
	if ([...q].length < 2) return { ...base, hint: TOO_SHORT };

	const r = await api<SearchResult>(event, '/v1/search', { query: { q } });
	if (r.ok) return { ...base, result: r.data };
	if (isNotImplemented(r)) return { ...base, result: sampleSearch(permissions, q), sample: true };
	if (r.error.status === 422) return { ...base, hint: r.error.fields.find((f) => f.field === 'q')?.message ?? TOO_SHORT };
	return { ...base, loadError: r.error.message };
};
