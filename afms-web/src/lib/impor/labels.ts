// Label Indonesia untuk enum Impor & pekerjaan latar (kontrak 07 §4 — API tidak mengirim label). Enum tak dikenal ditampilkan apa adanya.
import type { ImportResource, ImportRowStatus, ImportStatus, JobStatus } from './types';

export const IMPORT_STATUS_LABEL: Record<ImportStatus, string> = {
	validating: 'Memvalidasi',
	validated: 'Siap diproses',
	failed: 'Gagal',
	committing: 'Memproses',
	committed: 'Selesai',
	cancelled: 'Dibatalkan',
	expired: 'Kedaluwarsa'
};

export const IMPORT_STATUS_TONE: Record<ImportStatus, 'neutral' | 'info' | 'success' | 'warning' | 'danger'> = {
	validating: 'info',
	validated: 'warning',
	failed: 'danger',
	committing: 'info',
	committed: 'success',
	cancelled: 'neutral',
	expired: 'neutral'
};

export const IMPORT_ROW_STATUS_LABEL: Record<ImportRowStatus, string> = { valid: 'Valid', warning: 'Peringatan', error: 'Galat' };

export const IMPORT_RESOURCE_LABEL: Record<ImportResource, string> = {
	livestock_intakes: 'Ternak Masuk',
	weighings: 'Hasil Timbang',
	master_data: 'Master Data'
};

export const JOB_STATUS_LABEL: Record<JobStatus, string> = {
	queued: 'Antre',
	running: 'Berjalan',
	succeeded: 'Selesai',
	failed: 'Gagal',
	expired: 'Kedaluwarsa'
};

export const label = <T extends string>(map: Record<T, string>, key: string): string => (map as Record<string, string>)[key] ?? key;
