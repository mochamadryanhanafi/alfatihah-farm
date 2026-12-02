// Label Indonesia untuk enum API (API tidak mengirim label). Sumber: 06-keuangan-tim-laporan.md §3.3.
// Enum tak dikenal ditampilkan apa adanya.
import type { Tone } from './types';

export const label = (map: Record<string, string>, key: string): string => map[key] ?? key;

export const EMPLOYEE_STATUS_LABEL: Record<string, string> = { active: 'Aktif', inactive: 'Nonaktif' };

export const SHIFT_LABEL: Record<string, string> = { morning: 'Pagi', afternoon: 'Siang', night: 'Malam' };

export const TASK_STATUS_LABEL: Record<string, string> = {
	not_started: 'Belum Dikerjakan',
	in_progress: 'Proses',
	overdue: 'Terlambat',
	rejected: 'Ditolak / Perlu Perbaikan',
	completed: 'Selesai',
	verified: 'Diverifikasi',
	cancelled: 'Dibatalkan'
};

export const TASK_STATUS_TONE: Record<string, Tone> = {
	not_started: 'neutral',
	in_progress: 'info',
	overdue: 'danger',
	rejected: 'danger',
	completed: 'success',
	verified: 'success',
	cancelled: 'neutral'
};

/** Chip status daftar tugas (`status_group`). */
export const TASK_GROUPS: { key: string; label: string }[] = [
	{ key: 'open', label: 'Masih terbuka' },
	{ key: 'overdue', label: 'Terlambat' },
	{ key: 'done', label: 'Selesai' },
	{ key: 'all', label: 'Semua status' }
];

export const TASK_ROLE_LABEL: Record<string, string> = { primary: 'PIC Utama', assistant: 'Pendamping' };

export const TASK_SOURCE_LABEL: Record<string, string> = { template: 'Dari Master Tugas', custom: 'Tulis sendiri' };

export const TASK_EVENT_LABEL: Record<string, string> = {
	created: 'Tugas dibuat',
	started: 'Mulai dikerjakan',
	completed: 'Ditandai selesai',
	verified: 'Diverifikasi',
	rejected: 'Ditolak — perlu perbaikan',
	cancelled: 'Tugas dibatalkan',
	reopened: 'Tugas dibuka lagi'
};

export const TRANSFER_TYPE_LABEL: Record<string, string> = {
	pen: 'Kandang',
	block: 'Blok',
	shift: 'Shift',
	combination: 'Kombinasi',
	entry: 'Masuk'
};

export const KPI_LABEL: Record<string, string> = {
	task_completion: 'Penyelesaian tugas',
	punctuality: 'Ketepatan waktu',
	shift_attendance: 'Kehadiran shift'
};

export const PAYROLL_STATUS_LABEL: Record<string, string> = { draft: 'Draft', approved: 'Disetujui', paid: 'Dibayar', cancelled: 'Dibatalkan' };

export const PAYROLL_STATUS_TONE: Record<string, Tone> = { draft: 'neutral', approved: 'info', paid: 'success', cancelled: 'neutral' };

export const PAYMENT_METHOD_LABEL: Record<string, string> = { transfer: 'Transfer', cash: 'Tunai' };

/** Teks pendamping warna skor (warna bukan satu-satunya penanda). TODO(design): teks belum ada di DESIGN.md. */
export const SCORE_TEXT: Record<string, string> = { success: 'Baik', warning: 'Cukup', danger: 'Perlu perhatian' };

/** Alasan slip dilewati saat membuat slip massal (kontrak 07 §6.17.1). TODO(design): teks belum ada di DESIGN.md. */
export const PAYROLL_SKIP_LABEL: Record<string, string> = { already_exists: 'Sudah punya slip untuk bulan ini', no_salary: 'Belum punya gaji pokok' };
