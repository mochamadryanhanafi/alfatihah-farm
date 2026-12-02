// Aksi ekspor daftar keuangan (Biaya, Pendapatan, Profitabilitas) → POST /v1/exports (07 §6.9). Memakai ulang
// `startExport` (lib/impor/export.server): 201 → alihkan ke URL bertanda tangan; 202 → Job yang di-polling ExportButtons.
// Saringan yang dikirim = query daftar sumber (periode + saringan halaman), tanpa kursor; izin export.run + izin lihat
// sumber ditegakkan API (403), setiap ekspor dicatat di Audit Trail oleh server.
import { fail, type RequestEvent } from '@sveltejs/kit';
import { startExport } from '#lib/impor/export.server';
import { resolvePeriod } from '#lib/keuangan/period';
import { pickQuery } from '#lib/server/list';

export type ExportResource = 'expenses' | 'revenues' | 'profitability';

/** `format` dari form dibatasi ke yang didukung sumbernya (`pdf` hanya profitability, 07 §6.9). */
export function parseExportFormat(v: FormDataEntryValue | null, allowed: readonly string[]): string | null {
	return typeof v === 'string' && allowed.includes(v) ? v : null;
}

/** Saringan ekspor: periode terselesaikan + parameter daftar yang diizinkan (nilai kosong dibuang). */
export function exportFilters(url: URL, keys: readonly string[]): Record<string, string> {
	return { ...pickQuery(url, keys), ...resolvePeriod(url).query };
}

/**
 * @param tweak membuang nilai saringan yang oleh halaman diabaikan (mis. status tak dikenal) agar ekspor = isi layar.
 */
export function exportAction(
	resource: ExportResource,
	keys: readonly string[],
	formats: readonly string[] = ['xlsx', 'csv'],
	tweak?: (filters: Record<string, string>) => void
) {
	return async (event: RequestEvent) => {
		const format = parseExportFormat((await event.request.formData()).get('format'), formats);
		if (!format) return fail(422, { exportError: 'Format tidak didukung untuk data ini.' });
		const filters = exportFilters(event.url, keys);
		tweak?.(filters);
		return startExport(event, '/v1/exports', { resource, format, filters });
	};
}
