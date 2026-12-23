// Aksi tulis Penjualan yang berisiko (batal/void/hapus/revisi/lampiran) — hanya server.
// Kontrak: afms-api/docs/endpoints/07-web-admin.md §5.1 & §6.13. Alasan, versi, dan pesan galat diteruskan APA ADANYA
// dari API (tidak ada teks galat buatan sendiri); pemulihan stok/ternak/pendapatan dikerjakan server, hasilnya dimuat ulang.
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { ApiError } from '#lib/types';

/** Bentuk data `form` setelah aksi (juga dibaca ActionDialog). */
export interface ActionResult {
	ok: boolean;
	message: string;
	/** Kode galat API (mis. `stale_version`) — dipakai untuk menawarkan "Muat ulang". */
	code?: string;
	fields?: { field: string; message: string }[];
}

const NOT_IMPLEMENTED = 'Aksi ini belum tersedia di API sehingga tidak ada yang disimpan. Coba lagi setelah endpoint diimplementasikan.';

export function toFailure(e: ApiError) {
	if (e.status === 501) return fail(501, { ok: false, message: NOT_IMPLEMENTED } satisfies ActionResult);
	return fail(e.status || 500, {
		ok: false,
		message: e.message,
		code: e.code,
		fields: e.fields.map((f) => ({ field: f.field, message: f.message }))
	} satisfies ActionResult);
}

/** `version` dari form: hanya integer valid; selain itu tidak dikirim (kontrak: diabaikan bila dokumen tak punya `version`). */
export function parseVersion(v: FormDataEntryValue | null): number | undefined {
	if (v === null) return undefined;
	const s = String(v).trim();
	return /^\d+$/.test(s) ? Number(s) : undefined;
}

/** `POST …/void|cancel` dengan `{reason, version?}`. `reason` di-trim; validasinya (5–500) dilakukan API dan tampil per field. */
export async function runReasonPost(event: RequestEvent, path: string, okMessage: string) {
	const fd = await event.request.formData();
	const body: { reason: string; version?: number } = { reason: String(fd.get('reason') ?? '').trim() };
	const version = parseVersion(fd.get('version'));
	if (version !== undefined) body.version = version;
	const r = await api<unknown>(event, path, { method: 'POST', body });
	if (!r.ok) return toFailure(r.error);
	return { ok: true, message: okMessage } satisfies ActionResult;
}

/** `DELETE` (hapus draft/customer): `?version=` opsional; sukses → alihkan ke daftar dengan penanda `dihapus`. */
export async function runDelete(event: RequestEvent, path: string, redirectTo: string) {
	const fd = await event.request.formData();
	const version = parseVersion(fd.get('version'));
	const r = await api<unknown>(event, path, { method: 'DELETE', query: { version } });
	if (!r.ok) return toFailure(r.error);
	redirect(303, `${redirectTo}?dihapus=1`);
}

/** Pesan sukses + `warnings[].message` API apa adanya (mis. tarif chiller belum diatur, biaya di bawah Rp 1.000). */
function withWarnings(okMessage: string, warnings: unknown[] | undefined): string {
	const extra = ((warnings ?? []) as { message?: string }[]).map((w) => w.message).filter(Boolean).join(' ');
	return extra ? `${okMessage} ${extra}` : okMessage;
}

/** `PUT` dengan body JSON siap kirim. */
export async function runPut(event: RequestEvent, path: string, body: unknown, okMessage: string) {
	const r = await api<unknown>(event, path, { method: 'PUT', body });
	if (!r.ok) return toFailure(r.error);
	return { ok: true, message: withWarnings(okMessage, r.warnings) } satisfies ActionResult;
}

/** `PATCH` dengan body JSON. */
export async function runPatch(event: RequestEvent, path: string, body: unknown, okMessage: string) {
	const r = await api<unknown>(event, path, { method: 'PATCH', body });
	if (!r.ok) return toFailure(r.error);
	return { ok: true, message: withWarnings(okMessage, r.warnings) } satisfies ActionResult;
}

/** POST tanpa alasan (mis. `complete`), pesan galat dari API. */
export async function runPlainPost(event: RequestEvent, path: string, okMessage: string) {
	const r = await api<unknown>(event, path, { method: 'POST', body: {} });
	if (!r.ok) return toFailure(r.error);
	return { ok: true, message: okMessage } satisfies ActionResult;
}
