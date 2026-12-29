// Unggah berkas (multipart) ke POST /v1/uploads (01-inti-umum §5.19) lewat BFF.
// `api()` hanya mengirim JSON, jadi pembungkus ini memakai ulang token dari cookie sesi tanpa menyuntingnya.
// Token tidak pernah ke browser; berkas diteruskan dari server SvelteKit ke API.
import type { RequestEvent } from '@sveltejs/kit';
import type { ApiError } from '#lib/types';
import { api } from '#lib/server/api';
import { serverConfig } from '#lib/server/config';
import { COOKIE } from '#lib/server/session';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export type UploadPurpose =
	| 'company_logo'
	| 'signature'
	| 'import_file'
	| 'task_proof'
	| 'employee_photo'
	| 'payment_proof'
	| 'livestock_document'
	| 'mortality_proof'
	| 'delivery_proof';
export interface UploadedFile {
	id: string;
	content_type: string;
	size: number;
}
export type UploadResult = { ok: true; data: UploadedFile } | { ok: false; error: ApiError };

const NETWORK: ApiError = { status: 0, code: 'network', message: 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.', fields: [] };

/** True bila `v` adalah berkas yang benar-benar dipilih (input file kosong mengirim File berukuran 0). */
export function isChosenFile(v: unknown): v is File {
	return typeof v === 'object' && v !== null && 'size' in v && 'name' in v && typeof (v as File).arrayBuffer === 'function' && (v as File).size > 0;
}

async function post(ev: Ev, file: File, purpose: UploadPurpose, token: string | undefined, key: string): Promise<UploadResult & { status: number; code?: string }> {
	const cfg = serverConfig(ev);
	if (!cfg.apiBase) return { ok: false, status: 0, error: { ...NETWORK, code: 'not_configured', message: 'AFMS_API_BASE_URL belum diatur di server web.' } };
	const fd = new FormData();
	fd.set('purpose', purpose);
	fd.set('file', file, file.name);
	const headers = new Headers({ Accept: 'application/json', 'X-App-Platform': 'web', 'Accept-Language': 'id', 'Idempotency-Key': key });
	if (token) headers.set('Authorization', `Bearer ${token}`);
	const farm = ev.cookies.get(COOKIE.farm);
	if (farm) headers.set('X-Farm-Id', farm);
	if (cfg.edgeSecret) {
		headers.set('X-Afms-Edge-Secret', cfg.edgeSecret);
		try {
			headers.set('X-Afms-Client-Ip', ev.getClientAddress());
		} catch {
			/* abaikan */
		}
	}
	let res: Response;
	try {
		res = await ev.fetch(new URL(cfg.apiBase + '/v1/uploads'), { method: 'POST', headers, body: fd, signal: AbortSignal.timeout(60_000), redirect: 'manual' });
	} catch {
		return { ok: false, status: 0, error: NETWORK };
	}
	let json: Record<string, unknown> | null = null;
	try {
		json = (await res.json()) as Record<string, unknown>;
	} catch {
		/* bukan JSON */
	}
	if (res.ok && json && typeof json.data === 'object' && json.data) return { ok: true, status: res.status, data: json.data as UploadedFile };
	const err = (json?.error ?? {}) as Partial<ApiError>;
	return {
		ok: false,
		status: res.status,
		code: err.code,
		error: {
			status: res.status,
			code: err.code ?? (res.status >= 500 ? 'internal' : 'error'),
			message: err.message ?? NETWORK.message,
			fields: Array.isArray(err.fields) ? err.fields : []
		}
	};
}

/**
 * Unggah satu berkas. Bila access token sudah kedaluwarsa, `api()` (yang merotasi token) dipanggil lebih dulu
 * agar cookie baru tersedia, lalu unggahan diulang sekali. `Idempotency-Key` tetap sama pada ulangan.
 */
export async function uploadFile(ev: Ev, file: File, purpose: UploadPurpose): Promise<UploadResult> {
	const key = crypto.randomUUID();
	let token = ev.cookies.get(COOKIE.access);
	if (!token) {
		await api(ev, '/v1/me', { farm: false });
		token = ev.cookies.get(COOKIE.access);
	}
	let r = await post(ev, file, purpose, token, key);
	if (!r.ok && r.status === 401) {
		await api(ev, '/v1/me', { farm: false });
		r = await post(ev, file, purpose, ev.cookies.get(COOKIE.access), key);
	}
	return r.ok ? { ok: true, data: r.data } : { ok: false, error: r.error };
}
