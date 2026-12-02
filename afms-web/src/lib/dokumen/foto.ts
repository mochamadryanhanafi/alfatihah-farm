// Pembantu murni unggah foto (bukti tugas, foto ABK). Pesan galat diteruskan APA ADANYA dari API
// (`POST /v1/uploads`: `Jenis berkas tidak didukung…`, `Ukuran berkas terlalu besar…`) — tidak ada teks buatan sendiri.
import type { ApiError } from '#lib/types';

/** Tujuan unggahan yang dipakai modul ini (01-inti-umum §3.12). */
export type PhotoPurpose = 'task_proof' | 'employee_photo';

/** Pesan galat unggahan: pesan field `file`/`purpose` bila ada, selain itu pesan umum API. */
export function uploadErrorMessage(err: Pick<ApiError, 'message' | 'fields'>): string {
	const f = err.fields.find((x) => x.field === 'file') ?? err.fields.find((x) => x.field === 'purpose');
	return f?.message ?? err.message;
}
