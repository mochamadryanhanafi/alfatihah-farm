// Halaman Pengaturan → Backup (07 §6.1.7). TODO(design): halaman ini tidak ada di DESIGN.md lama; semua teksnya baru.

export interface BackupItem {
	id: string;
	trigger: string;
	status: string;
	requested_by: { id: string; name: string | null } | null;
	created_at: string;
	finished_at: string | null;
	database_size: number | null;
	photo_count: number | null;
	photo_size: number | null;
	new_photo_count: number | null;
	local_available: boolean;
	drive_status: string | null;
	message: string | null;
}

export interface BackupOverview {
	enabled: boolean;
	drive_enabled: boolean;
	/** `server` = dari konfigurasi server (isian web terkunci), `app` = diisi di halaman ini. */
	drive_source: string | null;
	schedule_time: string;
	keep_days: number;
	is_running: boolean;
	last_success_at: string | null;
	items: BackupItem[];
}

type Tone = 'neutral' | 'danger' | 'warning' | 'success' | 'info';
export interface Label {
	text: string;
	tone: Tone;
}

const STATUS: Record<string, Label> = {
	queued: { text: 'Menunggu', tone: 'info' },
	running: { text: 'Berjalan', tone: 'info' },
	succeeded: { text: 'Berhasil', tone: 'success' },
	partial: { text: 'Belum ke Drive', tone: 'warning' },
	failed: { text: 'Gagal', tone: 'danger' }
};
export const statusLabel = (s: string): Label => STATUS[s] ?? { text: s, tone: 'neutral' };

const DRIVE: Record<string, string> = { sent: 'Terkirim', failed: 'Gagal', off: 'Belum dipasang' };
export const driveLabel = (s: string | null): string => (s ? (DRIVE[s] ?? s) : '—');

/** Kunci acak 64 karakter hex untuk dipasang di Apps Script dan di halaman ini. */
export function newSecret(): string {
	return Array.from(crypto.getRandomValues(new Uint8Array(32)), (b) => b.toString(16).padStart(2, '0')).join('');
}

export function fileSize(bytes: number | null): string {
	if (bytes === null) return '—';
	const units = ['B', 'KB', 'MB', 'GB', 'TB'];
	let v = bytes;
	let u = 0;
	while (v >= 1000 && u < units.length - 1) {
		v /= 1000;
		u++;
	}
	return `${v.toLocaleString('id-ID', { maximumFractionDigits: u < 2 ? 0 : 1 })} ${units[u]}`;
}

/** Peringatan di atas halaman; null = backup sehat. `now` dalam milidetik. */
export function backupWarning(o: BackupOverview, now: number): string | null {
	if (!o.enabled) return 'Backup belum diaktifkan di server.';
	const done = o.items.find((i) => i.status !== 'queued' && i.status !== 'running');
	if (done?.status === 'failed' || done?.status === 'partial') return `Backup terakhir bermasalah. ${done.message ?? ''}`.trim();
	// Jadwalnya harian: lewat 36 jam tanpa hasil berarti ada yang terlewat.
	if (!o.is_running && o.last_success_at && now - Date.parse(o.last_success_at) > 36 * 3600_000) return 'Backup terakhir yang berhasil sudah lebih dari 36 jam lalu.';
	return null;
}
