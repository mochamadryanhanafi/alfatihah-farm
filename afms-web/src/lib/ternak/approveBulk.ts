// Setujui laporan kematian secara massal (web saja). Tidak ada endpoint bulk di API: server action memanggil
// `POST /v1/mortalities/{id}/approve` satu per satu, jadi izin, status, dan audit tetap ditegakkan server per catatan.
// Semua teks di sini belum ada di DESIGN.md → TODO(design).

/** Batas per proses = batas `limit` daftar API (1–100), cukup untuk satu halaman penuh. */
export const APPROVE_MAX = 100;

/** Id unik dari form (`ids` berulang), tanpa yang kosong. */
export function readApproveIds(fd: FormData): string[] {
	return [...new Set(fd.getAll('ids').map((v) => String(v).trim()).filter(Boolean))];
}

/** Pesan galat pilihan, atau null bila sah. */
export function validateApproveIds(ids: readonly string[]): string | null {
	if (ids.length === 0) return 'Pilih laporan kematian terlebih dahulu.'; // TODO(design)
	if (ids.length > APPROVE_MAX) return `Maksimal ${APPROVE_MAX} laporan sekali proses.`; // TODO(design)
	return null;
}

export interface ApproveFailure {
	id: string;
	message: string;
}

export interface ApproveOutcome {
	requested: number;
	approved: number;
	/** 409 state_conflict: sudah disetujui sebelumnya (mis. orang lain / kirim ulang) — bukan galat. */
	already: number;
	failed: ApproveFailure[];
	/** Galat menyeluruh (sesi habis, izin dicabut, server tak terjangkau) → proses dihentikan; sisanya tidak dikirim. */
	stopped: string | null;
}

/** Status HTTP yang menghentikan seluruh proses: tidak ada gunanya mencoba catatan berikutnya. */
export function isFatalStatus(status: number): boolean {
	return status === 0 || status === 401 || status === 403 || status === 429 || status >= 500;
}

/** Ringkasan satu kalimat hasil proses. */
export function approveSummary(o: ApproveOutcome): string {
	const n = (v: number) => v.toLocaleString('id-ID');
	const parts = [`${n(o.approved)} dari ${n(o.requested)} laporan kematian disetujui.`]; // TODO(design)
	if (o.already) parts.push(`${n(o.already)} sudah disetujui sebelumnya.`);
	if (o.failed.length) parts.push(`${n(o.failed.length)} gagal.`);
	const skipped = o.requested - o.approved - o.already - o.failed.length;
	if (o.stopped && skipped > 0) parts.push(`${n(skipped)} belum diproses.`);
	return parts.join(' ');
}
