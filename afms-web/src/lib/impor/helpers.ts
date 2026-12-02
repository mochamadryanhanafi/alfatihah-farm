// Pembantu murni modul Impor & pekerjaan latar belakang (mudah diuji).
import type { ImportRecord, ImportRow, ImportTemplate, Job } from './types';

/** Impor yang masih diproses server: halaman memeriksa ulang tiap 2 detik (kontrak §6.11). */
export const isImportBusy = (status: string): boolean => status === 'validating' || status === 'committing';
export const isJobBusy = (status: string): boolean => status === 'queued' || status === 'running';
export const POLL_MS = 2000;
/** Batas polling agar halaman tidak menunggu tanpa akhir (kontrak §5.2: pekerjaan > 15 menit dianggap gagal oleh server). */
export const POLL_MAX_MS = 15 * 60 * 1000;

export const MAX_IMPORT_BYTES = 5 * 1024 * 1024;

export interface ImportFormInput {
	templateKey: string;
	fileName: string;
	fileSize: number;
}

/** Validasi sisi web sebelum mengunggah. Pesan: kontrak §6.11 / 01 §5.19; sisanya `TODO(design)`. */
export function validateImportForm(input: ImportFormInput, templates: readonly ImportTemplate[]): Record<string, string> {
	const errors: Record<string, string> = {};
	if (!templates.some((t) => t.key === input.templateKey)) errors.template = 'Jenis impor tidak dikenal.';
	if (!input.fileName || input.fileSize <= 0) errors.file = 'Berkas wajib dipilih.';
	else if (!/\.(xlsx|csv)$/i.test(input.fileName)) errors.file = 'Berkas harus berformat .xlsx atau .csv.'; // TODO(design)
	else if (input.fileSize > MAX_IMPORT_BYTES) errors.file = 'Ukuran berkas maksimal 5 MB.'; // TODO(design)
	return errors;
}

/** Badan `POST /v1/imports` dari template terpilih: `dataset` hanya untuk master_data. */
export function importBody(t: ImportTemplate, uploadId: string): Record<string, unknown> {
	return { resource: t.resource, ...(t.resource === 'master_data' && t.dataset ? { dataset: t.dataset } : {}), upload_id: uploadId };
}

/** Komit: tombol tampil bila server mengizinkan; dengan baris galat, pengguna harus memilih melewati baris itu. */
export function commitMode(i: Pick<ImportRecord, 'allowed_actions' | 'error_count'>): 'none' | 'plain' | 'needs_skip' {
	if (!i.allowed_actions.includes('commit')) return 'none';
	return (i.error_count ?? 0) > 0 ? 'needs_skip' : 'plain';
}

export const canCancel = (i: Pick<ImportRecord, 'allowed_actions'>): boolean => i.allowed_actions.includes('cancel');

/** Ringkasan satu baris pratinjau: `kunci: nilai` (nilai kosong dilewati). */
export function rowSummary(row: Pick<ImportRow, 'data'>, max = 6): string {
	const parts: string[] = [];
	for (const [k, v] of Object.entries(row.data ?? {})) {
		if (v === null || v === undefined || v === '') continue;
		parts.push(`${k}: ${typeof v === 'object' ? JSON.stringify(v) : String(v)}`);
		if (parts.length >= max) break;
	}
	return parts.join(' · ');
}

/** URL unduhan bertanda tangan harus http(s) (jangan mengalihkan ke skema lain). */
export const isHttpUrl = (u: unknown): u is string => typeof u === 'string' && /^https?:\/\//i.test(u);

/** Pekerjaan yang sudah selesai dan memiliki berkas yang dapat diunduh. */
export const jobDownload = (j: Pick<Job, 'status' | 'result'>): string | null => (j.status === 'succeeded' && isHttpUrl(j.result?.url) ? (j.result?.url ?? null) : null);

/** Ambang laporan besar untuk Excel/CSV: lewat ini web memakai `export-jobs` (asinkron). Selaras ambang `POST /v1/exports` (§6.9). */
export const ASYNC_EXPORT_ROWS = 5000;
export const useAsyncExport = (format: string, totalRows: number | null | undefined): boolean => format !== 'pdf' && (totalRows ?? 0) > ASYNC_EXPORT_ROWS;
