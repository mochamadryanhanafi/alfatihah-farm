// Unggah foto dari form multipart (server). Memakai ulang `lib/impor/upload.server.ts` (BFF → POST /v1/uploads);
// token tidak pernah ke browser. Berkas kosong (input file tidak diisi) = tidak ada unggahan.
import type { RequestEvent } from '@sveltejs/kit';
import { isChosenFile, uploadFile, type UploadPurpose } from '#lib/impor/upload.server';
import { uploadErrorMessage, type PhotoPurpose } from './foto';

export type PhotoResult = { kind: 'none' } | { kind: 'ok'; id: string } | { kind: 'error'; status: number; message: string };

/**
 * Unggah berkas `field` dari `form` bila dipilih.
 * Catatan: `UploadPurpose` di `lib/impor` baru memuat `company_logo | signature | import_file`; kontrak 01 §3.12 juga
 * mengenal `task_proof` dan `employee_photo` (lihat "Perubahan bersama yang diminta" di laporan) — jalur tetap sama.
 */
export async function uploadPhoto(event: RequestEvent, form: FormData, field: string, purpose: PhotoPurpose): Promise<PhotoResult> {
	const file = form.get(field);
	if (!isChosenFile(file)) return { kind: 'none' };
	const r = await uploadFile(event, file, purpose as UploadPurpose);
	if (r.ok) return { kind: 'ok', id: r.data.id };
	return { kind: 'error', status: r.error.status === 0 ? 503 : r.error.status || 500, message: uploadErrorMessage(r.error) };
}
