// Sisi server formulir Sales Order & Customer (AFMS-503/505): proxy sumber item, pratinjau, simpan.
// Browser tidak memegang token (BFF): semua panggilan lewat api(). Pesan galat API diteruskan APA ADANYA.
import { error, fail, json, redirect, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { toFailure } from '../actions.server';
import { forbid } from '../load.server';
import { api } from '#lib/server/api';
import { serverConfig } from '#lib/server/config';
import { COOKIE } from '#lib/server/session';
import type { Me } from '#lib/types';
import { isIntent, sanitizeBody } from './so-form';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

interface SourceDef {
	path: string;
	allowed: readonly string[];
}

// Query yang boleh diteruskan: persis nama di kontrak 05-penjualan.md §5.2 / §5.10.
const SOURCES: Record<string, SourceDef> = {
	livestock: { path: '/v1/sales-orders/item-sources/livestock', allowed: ['q', 'pen_id', 'exclude_sales_order_id', 'price_basis', 'limit', 'cursor'] },
	products: { path: '/v1/sales-orders/item-sources/products', allowed: ['q', 'group', 'limit', 'cursor'] },
	carcasses: { path: '/v1/sales-orders/item-sources/carcasses', allowed: ['q', 'status', 'exclude_sales_order_id', 'limit', 'cursor'] },
	services: { path: '/v1/services/catalog', allowed: [] },
	customers: { path: '/v1/lookups/customers', allowed: ['q', 'limit', 'cursor'] },
	pens: { path: '/v1/lookups/pens', allowed: ['limit'] }
};

/**
 * `unit_products` (produk satuan) ada di tingkat atas respons item-sources/products, di luar `data`; api() hanya meneruskan `data`.
 * Diambil dengan satu GET langsung memakai token yang baru saja dijamin segar oleh api(). TODO(shared): api() sebaiknya mengembalikan
 * kunci tingkat atas lain (diminta di laporan); setelah itu fungsi ini dihapus.
 */
async function fetchUnitProducts(ev: Ev, query: URLSearchParams): Promise<unknown[]> {
	const cfg = serverConfig(ev);
	const token = ev.cookies.get(COOKIE.access);
	if (!cfg.apiBase || !token) return [];
	const url = new URL(cfg.apiBase + SOURCES.products.path);
	for (const [k, v] of query) url.searchParams.set(k, v);
	const headers = new Headers({ Accept: 'application/json', Authorization: `Bearer ${token}`, 'X-App-Platform': 'web' });
	const farm = ev.cookies.get(COOKIE.farm);
	if (farm) headers.set('X-Farm-Id', farm);
	if (cfg.edgeSecret) headers.set('X-Afms-Edge-Secret', cfg.edgeSecret);
	try {
		const res = await ev.fetch(url, { headers, signal: AbortSignal.timeout(15_000) });
		if (!res.ok) return [];
		const j = (await res.json()) as { unit_products?: unknown[] };
		return Array.isArray(j.unit_products) ? j.unit_products : [];
	} catch {
		return [];
	}
}

/** Izin farm aktif untuk endpoint +server (tidak ada data layout di sini): dari GET /v1/me. */
export async function permissionsOf(ev: Ev & { locals: { farmId?: string } }): Promise<string[]> {
	const me = await api<Me>(ev, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	const farm = me.data.farms.find((f) => f.id === ev.locals.farmId) ?? me.data.farms[0];
	return farm?.permissions ?? [];
}

/** GET proxy sumber/lookup. Hanya akun `sales.manage`. */
export async function lookupProxy(event: RequestEvent): Promise<Response> {
	const permissions = await permissionsOf(event);
	if (!can(permissions, 'sales.manage')) forbid();
	const name = event.params.source ?? '';
	const def = SOURCES[name];
	if (!def) error(404, 'Sumber tidak dikenal.', { code: 'not_found' });
	const query: Record<string, string> = {};
	const sp = new URLSearchParams();
	for (const k of def.allowed) {
		const v = event.url.searchParams.get(k);
		if (v) {
			query[k] = v;
			sp.set(k, v);
		}
	}
	const r = await api<unknown[]>(event, def.path, { query });
	if (!r.ok) return json({ ok: false, message: r.error.message, code: r.error.code }, { status: r.error.status || 500 });
	let unit_products: unknown[] = [];
	if (name === 'products' && query.group !== 'meat' && !query.cursor) unit_products = await fetchUnitProducts(event, sp);
	return json({ ok: true, data: r.data, page: r.page ?? {}, unit_products });
}

/** POST pratinjau: tidak menulis apa pun; total/terbilang/peringatan dari server. */
export async function previewProxy(event: RequestEvent): Promise<Response> {
	const permissions = await permissionsOf(event);
	if (!can(permissions, 'sales.manage')) forbid();
	let raw: unknown;
	try {
		raw = await event.request.json();
	} catch {
		return json({ ok: false, message: 'Permintaan tidak valid.', code: 'bad_request', fields: [] }, { status: 400 });
	}
	const body = sanitizeBody(raw, can(permissions, 'finance.view'));
	if (!body) return json({ ok: false, message: 'Permintaan tidak valid.', code: 'bad_request', fields: [] }, { status: 400 });
	// Mengubah draft: ternak/karkas/stok milik draft itu sendiri tidak dianggap terpakai order lain.
	const exclude = event.url.searchParams.get('exclude_sales_order_id') || undefined;
	const r = await api<unknown>(event, '/v1/sales-orders/preview', { method: 'POST', body, query: { exclude_sales_order_id: exclude } });
	if (!r.ok) {
		return json({ ok: false, message: r.error.message, code: r.error.code, fields: r.error.fields }, { status: r.error.status || 500 });
	}
	return json({ ok: true, data: r.data, warnings: r.warnings ?? [] });
}

interface Saved {
	id: string;
	version?: number;
}

/**
 * Simpan Sales Order. Mode `create`: `POST /v1/sales-orders` dengan `intent`. Mode `edit`: `PATCH …/{id}` (+ `version`), lalu bila
 * intent `propose`/`submit` → POST aksi terkait (PATCH tidak memuat `intent`, kontrak §5.2). Bila langkah kedua gagal, perubahan
 * sudah tersimpan: pesan menyebutnya dan `version` baru dikembalikan agar kirim ulang tidak kena `stale_version`.
 */
export async function saveSalesOrder(event: RequestEvent, mode: 'create' | 'edit') {
	const permissions = await permissionsOf(event);
	if (!can(permissions, 'sales.manage')) forbid();
	const fd = await event.request.formData();
	const intent = String(fd.get('intent') ?? '');
	if (!isIntent(intent)) return fail(422, { message: 'Aksi simpan tidak dikenal.', fields: [], code: 'validation_failed' });
	let raw: unknown;
	try {
		raw = JSON.parse(String(fd.get('payload') ?? ''));
	} catch {
		return fail(400, { message: 'Permintaan tidak valid.', fields: [], code: 'bad_request' });
	}
	const body = sanitizeBody(raw, can(permissions, 'finance.view'));
	if (!body) return fail(400, { message: 'Permintaan tidak valid.', fields: [], code: 'bad_request' });
	const idem = String(fd.get('idem') ?? '') || undefined;

	if (mode === 'create') {
		const r = await api<Saved>(event, '/v1/sales-orders', { method: 'POST', body: { intent, ...body }, idempotencyKey: idem });
		if (!r.ok) return failFrom(r.error);
		redirect(303, `/sales-orders/${encodeURIComponent(r.data.id)}?disimpan=${intent}`);
	}

	const id = event.params.id ?? '';
	const base = `/v1/sales-orders/${encodeURIComponent(id)}`;
	const vRaw = String(fd.get('version') ?? '');
	const patchBody = { ...body, ...(/^\d+$/.test(vRaw) ? { version: Number(vRaw) } : {}) };
	const p = await api<Saved>(event, base, { method: 'PATCH', body: patchBody });
	if (!p.ok) return failFrom(p.error);
	if (intent === 'save_draft') redirect(303, `/sales-orders/${encodeURIComponent(id)}?disimpan=save_draft`);

	const next = await api<unknown>(event, `${base}/${intent}`, { method: 'POST', body: {}, idempotencyKey: idem });
	if (!next.ok) {
		const f = failFrom(next.error);
		f.data.message = `Perubahan sudah tersimpan, tetapi ${intent === 'submit' ? 'submit' : 'pengajuan'} gagal. ${f.data.message}`;
		f.data.version = p.data.version;
		return f;
	}
	redirect(303, `/sales-orders/${encodeURIComponent(id)}?disimpan=${intent}`);
}

function failFrom(e: Parameters<typeof toFailure>[0]) {
	const f = toFailure(e) as ReturnType<typeof fail> & { data: { message: string; code?: string; fields?: { field: string; message: string }[]; version?: number } };
	return f;
}

