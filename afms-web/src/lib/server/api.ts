import { redirect, type RequestEvent } from '@sveltejs/kit';
import type { ApiError, TokenPair } from '#lib/types';
import { serverConfig } from './config';
import { clearSession, COOKIE, rememberChosen, setTokens } from './session';

/**
 * `extra`: kunci tingkat atas respons selain data/page/summary/warnings (mis. `invitation`, `unit_products`,
 * `allowed_actions` di luar `data`). Hanya ada bila API mengirimnya.
 */
export type ApiOk<T> = {
	ok: true;
	status: number;
	data: T;
	page?: unknown;
	summary?: unknown;
	warnings?: unknown[];
	extra?: Record<string, unknown>;
	headers: Headers;
};
export type ApiFail = { ok: false; error: ApiError };
const ENVELOPE_KEYS = new Set(['data', 'page', 'summary', 'warnings', 'error']);

/** Kunci tingkat atas di luar amplop baku; undefined bila tidak ada. */
function topLevelExtra(json: Record<string, unknown>): Record<string, unknown> | undefined {
	const out: Record<string, unknown> = {};
	for (const k of Object.keys(json)) if (!ENVELOPE_KEYS.has(k)) out[k] = json[k];
	return Object.keys(out).length ? out : undefined;
}

export type ApiResult<T> = ApiOk<T> | ApiFail;

export interface ApiOptions {
	method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE';
	query?: Record<string, string | number | boolean | undefined | null>;
	body?: unknown;
	/** Sertakan Authorization (default true). Login/refresh: false. */
	auth?: boolean;
	/** Sertakan X-Farm-Id dari cookie farm (default true). */
	farm?: boolean;
	/** Wajib untuk POST bermutasi (KONV §7). Bila kosong pada POST, dibuat otomatis per pemanggilan. */
	idempotencyKey?: string;
}

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

const NETWORK_ERROR: ApiError = {
	status: 0,
	code: 'network',
	// TODO(design): teks resmi AFMS-014 untuk web belum ada; ini mengikuti pesan server di 01-inti-umum.md §4.1.
	message: 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.',
	fields: []
};

/** Satu refresh per permintaan masuk; permintaan paralel dalam satu event berbagi hasilnya. */
const refreshInFlight = new WeakMap<object, Promise<string | null>>();

async function refreshAccessToken(ev: Ev): Promise<string | null> {
	const existing = refreshInFlight.get(ev.cookies);
	if (existing) return existing;
	const p = (async () => {
		const rt = ev.cookies.get(COOKIE.refresh);
		if (!rt) return null;
		const r = await call<TokenPair>(ev, '/v1/auth/refresh', { method: 'POST', body: { refresh_token: rt }, auth: false, farm: false });
		if (!r.ok) {
			clearSession(ev.cookies);
			return null;
		}
		setTokens(ev.cookies, r.data, rememberChosen(ev.cookies));
		return r.data.access_token;
	})();
	refreshInFlight.set(ev.cookies, p);
	try {
		return await p;
	} finally {
		refreshInFlight.delete(ev.cookies);
	}
}

async function call<T>(ev: Ev, path: string, opts: ApiOptions, tokenOverride?: string | null): Promise<ApiResult<T>> {
	const cfg = serverConfig(ev);
	if (!cfg.apiBase) {
		return { ok: false, error: { ...NETWORK_ERROR, code: 'not_configured', message: 'AFMS_API_BASE_URL belum diatur di server web.' } };
	}
	const method = opts.method ?? 'GET';
	const url = new URL(cfg.apiBase + path);
	for (const [k, v] of Object.entries(opts.query ?? {})) {
		if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, String(v));
	}

	const headers = new Headers({ Accept: 'application/json', 'X-App-Platform': 'web', 'Accept-Language': 'id' });
	if (opts.body !== undefined) headers.set('Content-Type', 'application/json');
	if (opts.auth !== false) {
		const token = tokenOverride ?? ev.cookies.get(COOKIE.access);
		if (token) headers.set('Authorization', `Bearer ${token}`);
	}
	if (opts.farm !== false) {
		const farm = ev.cookies.get(COOKIE.farm);
		if (farm) headers.set('X-Farm-Id', farm);
	}
	if (method === 'POST' && opts.auth !== false) headers.set('Idempotency-Key', opts.idempotencyKey ?? crypto.randomUUID());
	if (cfg.edgeSecret) {
		headers.set('X-Afms-Edge-Secret', cfg.edgeSecret);
		try {
			headers.set('X-Afms-Client-Ip', ev.getClientAddress());
		} catch {
			/* getClientAddress dapat gagal pada prerender; abaikan */
		}
	}

	let res: Response;
	try {
		res = await ev.fetch(url, {
			method,
			headers,
			body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
			signal: AbortSignal.timeout(20_000),
			redirect: 'manual'
		});
	} catch {
		return { ok: false, error: NETWORK_ERROR };
	}

	if (res.status === 204) return { ok: true, status: 204, data: undefined as T, headers: res.headers };

	let json: Record<string, unknown> | null = null;
	try {
		json = (await res.json()) as Record<string, unknown>;
	} catch {
		/* badan bukan JSON */
	}

	if (res.ok && json && 'data' in json) {
		return {
			ok: true,
			status: res.status,
			data: json.data as T,
			page: json.page,
			summary: json.summary,
			warnings: Array.isArray(json.warnings) ? json.warnings : undefined,
			extra: topLevelExtra(json),
			headers: res.headers
		};
	}

	const err = (json?.error ?? {}) as Partial<ApiError> & { request_id?: string };
	const retry = Number(res.headers.get('Retry-After'));
	return {
		ok: false,
		error: {
			status: res.status,
			code: err.code ?? (res.status >= 500 ? 'internal' : 'error'),
			message: err.message ?? NETWORK_ERROR.message,
			fields: Array.isArray(err.fields) ? err.fields : [],
			requestId: err.request_id,
			retryAfter: Number.isFinite(retry) && retry > 0 ? retry : undefined
		}
	};
}

/**
 * Memanggil API Go dari server SvelteKit (BFF). Menambah Authorization dari cookie, X-Farm-Id,
 * Idempotency-Key (POST), rahasia edge + IP klien; merotasi token sekali bila 401 `unauthenticated`.
 */
export async function api<T>(ev: Ev, path: string, opts: ApiOptions = {}): Promise<ApiResult<T>> {
	if (opts.auth === false) return call<T>(ev, path, opts);

	// Tanpa access token tetapi ada refresh token (cookie access kedaluwarsa lebih dulu) → refresh dulu.
	let token = ev.cookies.get(COOKIE.access) ?? null;
	if (!token && ev.cookies.get(COOKIE.refresh)) token = await refreshAccessToken(ev);

	let r = await call<T>(ev, path, opts, token);
	if (!r.ok && r.error.status === 401 && r.error.code === 'unauthenticated') {
		const fresh = await refreshAccessToken(ev);
		if (fresh) r = await call<T>(ev, path, opts, fresh);
	}
	// Bisa terjadi di tengah sesi (admin mewajibkan ganti password), jadi ditangani di satu tempat ini.
	if (!r.ok && r.error.code === 'password_change_required') redirect(303, '/verifikasi-akun');
	return r;
}
