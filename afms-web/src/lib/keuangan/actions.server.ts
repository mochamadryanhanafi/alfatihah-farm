import { fail } from '@sveltejs/kit';
import type { RequestEvent } from '@sveltejs/kit';
import type { ApiError } from '#lib/types';
import { fieldMap } from './act';

/** Bentuk data `fail()` yang dipakai dialog/formulir modul ini. */
export interface ActionFailure {
	message: string;
	code: string;
	fields: Record<string, string>;
	values: Record<string, string>;
}

/** Galat API → `fail()` (HTTP asli; galat jaringan = 503). Pesan API apa adanya. */
export function apiFailure(err: ApiError, values: Record<string, string> = {}) {
	return fail(err.status === 0 ? 503 : err.status || 500, {
		message: err.message,
		code: err.code,
		fields: fieldMap(err),
		values
	} satisfies ActionFailure);
}

/** Galat validasi sisi server web (sebelum memanggil API). */
export function validationFailure(fields: Record<string, string>, values: Record<string, string> = {}, message = 'Ada isian yang belum benar.') {
	return fail(422, { message, code: 'validation_failed', fields, values } satisfies ActionFailure);
}

export interface FormReader {
	str(key: string): string;
	all(key: string): string[];
	idem: string | undefined;
	values(keys: readonly string[]): Record<string, string>;
}

export async function readForm(event: Pick<RequestEvent, 'request'>): Promise<FormReader> {
	const fd = await event.request.formData();
	const str = (k: string) => String(fd.get(k) ?? '');
	return {
		str,
		all: (k) => fd.getAll(k).map((v) => String(v)),
		idem: str('idem') || undefined,
		values: (keys) => Object.fromEntries(keys.map((k) => [k, str(k)]))
	};
}

/** Versi optimistic-locking dari isian tersembunyi; `undefined` bila tak ada/bukan angka. */
export function versionOf(f: FormReader): number | undefined {
	const raw = f.str('version');
	return /^\d+$/.test(raw) ? Number(raw) : undefined;
}
