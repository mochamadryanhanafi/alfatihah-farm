// Pembantu form action sisi server untuk aksi tulis modul Kandang & Stok (hanya diimpor dari +page.server.ts).
import { fail, type RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { failStatus, mapApiFail, type ActionResult, type FormErrors } from './formkit';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export interface RunOptions<T> {
	action: string;
	path: string;
	body?: unknown;
	/** Nilai isian yang dikembalikan saat galat (agar form terisi ulang). */
	values?: Record<string, string>;
	/** Kunci idempotensi dari form (hidden `idem`). */
	idem?: string;
	known?: (field: string) => boolean;
	rename?: (field: string) => string;
	/** Pesan sukses dari respons API. */
	ok: (data: T) => string;
}

/** Galat validasi klien: semua galat sekaligus, tanpa memanggil API. */
export function invalid(action: string, values: Record<string, string>, errors: FormErrors) {
	return fail(422, { action, values, errors, banner: 'Ada isian yang belum benar.' } satisfies ActionResult);
}

/** Panggil API (POST + Idempotency-Key) dan ubah hasilnya menjadi hasil form action (sukses / galat per field + banner). */
export async function runAction<T>(event: Ev, o: RunOptions<T>) {
	const r = await api<T>(event, o.path, { method: 'POST', body: o.body ?? {}, idempotencyKey: o.idem || undefined });
	if (r.ok) return { action: o.action, ok: o.ok(r.data) } satisfies ActionResult;
	const m = mapApiFail(r.error, o.known ?? (() => false), o.rename);
	return fail(failStatus(r.error), {
		action: o.action,
		values: o.values,
		errors: m.errors,
		banner: m.banner,
		extra: m.extra,
		reload: r.error.status === 409
	} satisfies ActionResult);
}

/** Id pengguna yang masuk (untuk `officer_id`/`pic_id`): dibaca dari API, bukan dari isian form yang bisa dipalsukan. */
export async function currentUserId(event: Ev): Promise<string | null> {
	const r = await api<{ id: string }>(event, '/v1/me', { farm: false });
	return r.ok ? r.data.id : null;
}
