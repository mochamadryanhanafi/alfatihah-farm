// Pembantu halaman daftar Ternak: aksi Export (POST /v1/exports) dan ketersediaan Import Massal.
import { fail, type Action, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { parseListFormat, startExport } from '#lib/impor/export.server';
import { api } from '#lib/server/api';

/**
 * Server action `export`: Excel/CSV daftar dengan saringan yang sama dengan halaman (07 §6.9). `filters` = nama & nilai query endpoint daftar.
 * Izin `export.run` + izin lihat sumber ditegakkan API; tombol hanya dirender untuk pemilik `export.run`.
 */
export function listExport(resource: string, filters: (url: URL) => Record<string, string>): Action {
	return async (event) => {
		const format = parseListFormat((await event.request.formData()).get('format'));
		if (!format) return fail(422, { exportError: 'Format tidak didukung untuk data ini.' });
		const f = filters(event.url);
		return startExport(event, '/v1/exports', { resource, format, ...(Object.keys(f).length ? { filters: f } : {}) });
	};
}

export const canExport = (permissions: readonly string[]): boolean => can(permissions, 'export.run');

/** Kunci template impor yang boleh dipakai pemanggil (katalog hanya memuat yang diizinkan; 07 §6.11). Tanpa `import.manage` → kosong. */
export async function importKeys(event: RequestEvent, permissions: readonly string[]): Promise<string[]> {
	if (!can(permissions, 'import.manage')) return [];
	const r = await api<{ key: string }[]>(event, '/v1/import-templates');
	return r.ok && Array.isArray(r.data) ? r.data.map((t) => t.key) : [];
}
