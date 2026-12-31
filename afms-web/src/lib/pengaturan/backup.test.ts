import { describe, expect, it } from 'vitest';
import { backupWarning, driveLabel, fileSize, newSecret, statusLabel, type BackupItem, type BackupOverview } from './backup';

const item = (p: Partial<BackupItem>): BackupItem => ({
	id: '1', trigger: 'scheduled', status: 'succeeded', requested_by: null, created_at: '2026-12-31T02:00:00+07:00', finished_at: null,
	database_size: 1, photo_count: 0, photo_size: 0, new_photo_count: 0, local_available: true, drive_status: 'sent', message: null, ...p
});
const view = (p: Partial<BackupOverview>): BackupOverview => ({
	enabled: true, drive_enabled: true, drive_source: 'app', schedule_time: '02:00', keep_days: 14, is_running: false, last_success_at: '2026-12-31T02:00:00+07:00', items: [], ...p
});
const at = (s: string) => Date.parse(s);

describe('backupWarning', () => {
	it('sehat, atau belum pernah backup', () => {
		expect(backupWarning(view({ items: [item({})] }), at('2027-01-01T02:00:00+07:00'))).toBeNull();
		expect(backupWarning(view({ last_success_at: null }), 0)).toBeNull();
	});
	it('gagal terakhir tetap terlihat walau backup baru sedang berjalan', () => {
		const items = [item({ status: 'running' }), item({ status: 'partial', message: 'Google tidak dapat dihubungi.' })];
		expect(backupWarning(view({ items, is_running: true }), 0)).toBe('Backup terakhir bermasalah. Google tidak dapat dihubungi.');
	});
	it('terlewat lebih dari 36 jam', () => expect(backupWarning(view({}), at('2027-01-01T15:00:00+07:00'))).toMatch('36 jam'));
	it('belum aktif', () => expect(backupWarning(view({ enabled: false }), 0)).toBe('Backup belum diaktifkan di server.'));
});

it('kunci baru: 64 hex dan tidak berulang', () => {
	expect(newSecret()).toMatch(/^[0-9a-f]{64}$/);
	expect(newSecret()).not.toBe(newSecret());
});

it('label dan ukuran', () => {
	expect(fileSize(null)).toBe('—');
	expect([0, 999, 482_133, 88_210_332, 2_500_000_000].map(fileSize)).toEqual(['0 B', '999 B', '482 KB', '88,2 MB', '2,5 GB']);
	expect(statusLabel('partial').tone).toBe('warning');
	expect(statusLabel('lain')).toEqual({ text: 'lain', tone: 'neutral' });
	expect([null, 'sent', 'off'].map(driveLabel)).toEqual(['—', 'Terkirim', 'Belum dipasang']);
});
