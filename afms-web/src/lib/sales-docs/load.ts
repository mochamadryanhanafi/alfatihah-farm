// Pemuat bersama untuk daftar & detail modul Invoice/Kwitansi/Pembayaran (hanya dipakai di +page.server.ts).
import { error } from '@sveltejs/kit';
import type { RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isMissing, isNotImplemented, pickQuery, withoutActions, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import type { CustomerOption } from './types';
import { sampleCustomerOptions, type SampleList } from './sample';

export const FORBIDDEN_MESSAGE =
	'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 bila tanpa izin lihat (penegakan sebenarnya tetap di API). */
export function requireView(permissions: readonly string[], permission: string): void {
	if (!can(permissions, permission)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}

export interface ListResult<R, S> {
	rows: R[];
	page: PageInfo;
	summary: S | null;
	sample: boolean;
	loadError: string | null;
	/** Ada saringan/pencarian aktif → empty state "kosong karena saringan". */
	filtered: boolean;
	query: Record<string, string>;
}

/** `GET <path>` dengan query daftar-putih; 501 → data contoh; galat lain tidak disamarkan. */
export async function loadList<R, S>(
	event: RequestEvent,
	opts: { path: string; allowed: readonly string[]; sample: (q: Record<string, string>) => SampleList<R, S> }
): Promise<ListResult<R, S>> {
	const query = pickQuery(event.url, opts.allowed);
	const r = await api<R[]>(event, opts.path, { query });
	const filtered = Object.keys(query).some((k) => k !== 'cursor' && k !== 'sort');

	const dummy = await showDummy(event, r, query, opts.path);
	if (r.ok && !dummy) {
		return { rows: r.data, page: (r.page ?? {}) as PageInfo, summary: (r.summary ?? null) as S | null, sample: false, loadError: null, filtered, query };
	}
	if (r.ok || isNotImplemented(r)) {
		const s = opts.sample(query);
		return { rows: s.items.map(withoutActions), page: s.page, summary: s.summary, sample: true, loadError: null, filtered, query };
	}
	if (r.error.status === 403) error(403, r.error.message, { code: r.error.code });
	return { rows: [], page: {}, summary: null, sample: false, loadError: r.error.message, filtered, query };
}

/** Pilihan customer untuk saringan; gagal/501 → turunan dari data contoh, atau kosong. */
export async function loadCustomerOptions(event: RequestEvent, useSample: boolean): Promise<CustomerOption[]> {
	if (useSample) return sampleCustomerOptions();
	const r = await api<CustomerOption[]>(event, '/v1/lookups/customers', { query: { include_inactive: true, limit: 100 } });
	return r.ok ? r.data : [];
}

/** `GET <path>` detail: 501 → data contoh (atau 404 bila id tak ada di contoh); 404/403 → halaman galat. */
export async function loadDetail<T>(
	event: RequestEvent,
	opts: { path: string; noun: string; sample: () => T | null }
): Promise<{ item: T; sample: boolean }> {
	const r = await api<T>(event, opts.path);
	if (r.ok) return { item: r.data, sample: false };
	if (isNotImplemented(r) || isMissing(r)) {
		const item = opts.sample();
		if (!item) error(404, `${opts.noun} tidak ditemukan.`, { code: 'not_found' }); // TODO(design): teks 404 web
		return { item: withoutActions(item), sample: true };
	}
	error(r.error.status || 503, r.error.message, { code: r.error.code });
}

/** Halaman PDF dokumen: GET /v1/documents/{type}/{id} → alihkan ke URL bertanda tangan (≤ 5 menit). */
export async function documentRedirect(event: RequestEvent, type: 'invoice' | 'receipt' | 'legacy-service-note' | 'delivery-note' | 'weighing-note', id: string): Promise<Response> {
	const r = await api<{ status: string; url?: string }>(event, `/v1/documents/${type}/${id}`);
	if (r.ok && r.status === 200 && r.data.url) {
		// URL bertanda tangan tidak dicatat di log; alihkan langsung.
		return new Response(null, { status: 303, headers: { Location: r.data.url, 'Cache-Control': 'no-store' } });
	}
	if (r.ok) {
		// 202 processing
		return new Response('Menyiapkan dokumen… Muat ulang halaman ini beberapa detik lagi.', {
			status: 202,
			headers: { 'Content-Type': 'text/plain; charset=utf-8', 'Retry-After': '2', 'Cache-Control': 'no-store' }
		});
	}
	error(r.error.status || 503, r.error.status === 501 ? 'Dokumen PDF belum tersedia di API.' : r.error.message, { code: r.error.code });
}
