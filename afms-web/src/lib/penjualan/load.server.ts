// Pemuat bersama halaman Penjualan (hanya server): daftar, detail, dan aksi POST ber-konfirmasi.
// Pola: izin → api() → 501 = data contoh (ditandai di UI) → galat lain tidak disamarkan.
import { error, fail, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isMissing, isNotImplemented, pickQuery, withoutActions, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import { jakartaToday } from './period';
import { sampleLookupCustomers, type SampleQuery } from './sample';

export const FORBIDDEN_MESSAGE =
	'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

type Ev = Pick<RequestEvent, 'url' | 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'> & { parent: () => Promise<{ permissions: string[] }> };

export function forbid(): never {
	error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}

export interface ListResult<T, S> {
	rows: T[];
	page: PageInfo;
	summary: S | null;
	sample: boolean;
	loadError: string | null;
	query: Record<string, string>;
	/** Ada saringan/pencarian aktif → empty state "kosong karena saringan". */
	filtered: boolean;
	permissions: string[];
}

export interface ListOptions<T, S> {
	permission: string;
	path: string;
	/** Daftar putih query yang diteruskan ke API (persis nama di kontrak). */
	allowed: readonly string[];
	/** Query tetap (mis. `kind`), tidak dihitung sebagai saringan. */
	fixed?: Record<string, string>;
	/** Perbaiki query sebelum dikirim (mis. buang `sort` 💰 tanpa izin). */
	sanitize?: (query: Record<string, string>, permissions: string[]) => Record<string, string>;
	sample: (permissions: string[], query: SampleQuery, today: string) => { rows: T[]; page: PageInfo; summary: S | undefined };
}

export async function loadList<T, S>(event: Ev, o: ListOptions<T, S>): Promise<ListResult<T, S>> {
	const { permissions } = await event.parent();
	if (!can(permissions, o.permission)) forbid();

	let query = pickQuery(event.url, o.allowed);
	if (o.sanitize) query = o.sanitize(query, permissions);
	// Tanggal tanpa chip periode = rentang kustom.
	if ((query.from || query.to) && (!query.period || query.period === 'all')) query.period = 'custom';
	if (query.period && query.period !== 'custom') {
		delete query.from;
		delete query.to;
	}
	const filtered = Object.keys(query).some((k) => k !== 'cursor' && k !== 'sort') && !(Object.keys(query).length === 1 && query.period === 'all');

	const r = await api<T[]>(event, o.path, { query: { ...query, ...(o.fixed ?? {}) } });
	const base = { query, filtered, permissions };
	const dummy = await showDummy(event, r, query, o.path);
	if (r.ok && !dummy) {
		return { rows: r.data, page: (r.page as PageInfo) ?? {}, summary: (r.summary as S) ?? null, sample: false, loadError: null, ...base };
	}
	// 501, atau daftar asli kosong tanpa saringan → data dummy (bertanda di UI, aksi dinonaktifkan).
	if (r.ok || isNotImplemented(r)) {
		const s = o.sample(permissions, { ...query, ...(o.fixed ?? {}) }, jakartaToday());
		return { rows: s.rows.map(withoutActions), page: s.page, summary: s.summary ?? null, sample: true, loadError: null, ...base };
	}
	if (r.error.status === 403) forbid();
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message, ...base };
}

export interface DetailOptions<T> {
	permission: string;
	path: string;
	sample: (permissions: string[]) => T | null;
	query?: Record<string, string>;
}

export async function loadDetail<T>(event: Ev, o: DetailOptions<T>): Promise<{ data: T; sample: boolean; permissions: string[] }> {
	const { permissions } = await event.parent();
	if (!can(permissions, o.permission)) forbid();
	const r = await api<T>(event, o.path, { query: o.query });
	if (r.ok) return { data: r.data, sample: false, permissions };
	if (isMissing(r)) {
		// id milik data dummy (dibuka dari daftar dummy).
		const s = o.sample(permissions);
		if (s) return { data: withoutActions(s), sample: true, permissions };
	}
	if (isNotImplemented(r)) {
		const s = o.sample(permissions);
		if (s) return { data: withoutActions(s), sample: true, permissions };
		error(404, 'Data dummy untuk dokumen ini belum tersedia.', { code: 'not_found' });
	}
	if (r.error.status === 403) forbid();
	error(r.error.status || 503, r.error.message, { code: r.error.code });
}

/** Hasil aksi untuk `form` di halaman. */
export interface ActionOutcome {
	ok: boolean;
	message: string;
	fields?: { field: string; message: string }[];
}

/**
 * POST aksi (🔁 Idempotency-Key dibuat otomatis oleh api()). 501 → pesan jelas, tidak pura-pura berhasil.
 * Setelah sukses SvelteKit memuat ulang `load` halaman, sehingga status/allowed_actions selalu dari server.
 */
export async function runPost(event: RequestEvent, path: string, body: unknown, okMessage: string) {
	const r = await api<unknown>(event, path, { method: 'POST', body });
	if (r.ok) {
		return { ok: true, message: okMessage } satisfies ActionOutcome;
	}
	if (r.error.status === 501) {
		return fail(501, { ok: false, message: 'Aksi ini belum tersedia di API sehingga tidak ada yang disimpan. Coba lagi setelah endpoint diimplementasikan.' } satisfies ActionOutcome);
	}
	const fields = r.error.fields.map((f) => ({ field: f.field, message: f.message }));
	return fail(r.error.status || 500, { ok: false, message: r.error.message, fields } satisfies ActionOutcome);
}

/** Daftar customer untuk select saringan (`GET /v1/lookups/customers`); gagal/tanpa izin → kosong (saringan tetap berfungsi tanpa pilihan). */
export async function loadCustomerOptions(event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>, permissions: string[]): Promise<{ id: string; label: string }[]> {
	if (!can(permissions, 'customer.view')) return [];
	const r = await api<{ id: string; label: string }[]>(event, '/v1/lookups/customers', { query: { include_inactive: 'true', limit: 100 } });
	if (r.ok) return r.data;
	if (isNotImplemented(r)) return sampleLookupCustomers().map((c) => ({ id: c.id, label: c.label }));
	return [];
}
