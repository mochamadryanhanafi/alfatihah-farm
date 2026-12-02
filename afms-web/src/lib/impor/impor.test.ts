import { describe, expect, it } from 'vitest';
import { ASYNC_EXPORT_ROWS, commitMode, importBody, isHttpUrl, isImportBusy, isJobBusy, jobDownload, rowSummary, useAsyncExport, validateImportForm } from './helpers';
import { IMPORT_STATUS_LABEL, JOB_STATUS_LABEL, label } from './labels';
import type { ImportTemplate } from './types';

const tpl = (key: string, resource: ImportTemplate['resource'], dataset: string | null = null): ImportTemplate => ({ key, resource, dataset, label: key, write_permission: 'x', max_rows: 5000, columns: [] });
const T = [tpl('livestock-intakes', 'livestock_intakes'), tpl('master-data-breeds', 'master_data', 'breeds')];

describe('label impor', () => {
	it('status impor dari kontrak', () => {
		expect(IMPORT_STATUS_LABEL.validated).toBe('Siap diproses');
		expect(IMPORT_STATUS_LABEL.committed).toBe('Selesai');
		expect(JOB_STATUS_LABEL.queued).toBe('Antre');
	});
	it('enum tak dikenal ditampilkan apa adanya', () => {
		expect(label(IMPORT_STATUS_LABEL, 'baru_ada')).toBe('baru_ada');
	});
});

describe('validateImportForm', () => {
	it('semua galat sekaligus', () => {
		expect(validateImportForm({ templateKey: 'x', fileName: '', fileSize: 0 }, T)).toEqual({ template: 'Jenis impor tidak dikenal.', file: 'Berkas wajib dipilih.' });
	});
	it('ekstensi dan ukuran', () => {
		expect(validateImportForm({ templateKey: 'livestock-intakes', fileName: 'a.pdf', fileSize: 10 }, T).file).toMatch(/\.xlsx atau \.csv/);
		expect(validateImportForm({ templateKey: 'livestock-intakes', fileName: 'a.csv', fileSize: 5 * 1024 * 1024 + 1 }, T).file).toMatch(/5 MB/);
		expect(validateImportForm({ templateKey: 'livestock-intakes', fileName: 'A.XLSX', fileSize: 100 }, T)).toEqual({});
	});
});

describe('importBody', () => {
	it('dataset hanya untuk master_data', () => {
		expect(importBody(T[0], 'u1')).toEqual({ resource: 'livestock_intakes', upload_id: 'u1' });
		expect(importBody(T[1], 'u2')).toEqual({ resource: 'master_data', dataset: 'breeds', upload_id: 'u2' });
	});
});

describe('commitMode', () => {
	it('mengikuti allowed_actions dan jumlah galat', () => {
		expect(commitMode({ allowed_actions: [], error_count: 0 })).toBe('none');
		expect(commitMode({ allowed_actions: ['commit', 'cancel'], error_count: 0 })).toBe('plain');
		expect(commitMode({ allowed_actions: ['commit'], error_count: 2 })).toBe('needs_skip');
	});
});

describe('polling & unduhan', () => {
	it('status sibuk', () => {
		expect(isImportBusy('validating')).toBe(true);
		expect(isImportBusy('committing')).toBe(true);
		expect(isImportBusy('committed')).toBe(false);
		expect(isJobBusy('queued')).toBe(true);
		expect(isJobBusy('succeeded')).toBe(false);
	});
	it('hanya URL http(s)', () => {
		expect(isHttpUrl('https://x/y')).toBe(true);
		expect(isHttpUrl('javascript:alert(1)')).toBe(false);
		expect(isHttpUrl(null)).toBe(false);
	});
	it('jobDownload hanya untuk succeeded berURL sah', () => {
		const result = { url: 'http://h/f', filename: 'a', content_type: 'x', size: 1, row_count: 1, expires_at: '' };
		expect(jobDownload({ status: 'succeeded', result })).toBe('http://h/f');
		expect(jobDownload({ status: 'running', result: null })).toBeNull();
		expect(jobDownload({ status: 'succeeded', result: { ...result, url: 'ftp://x' } })).toBeNull();
	});
	it('ekspor asinkron untuk Excel/CSV di atas ambang', () => {
		expect(useAsyncExport('xlsx', ASYNC_EXPORT_ROWS + 1)).toBe(true);
		expect(useAsyncExport('csv', ASYNC_EXPORT_ROWS)).toBe(false);
		expect(useAsyncExport('pdf', 100000)).toBe(false);
		expect(useAsyncExport('xlsx', null)).toBe(false);
	});
});

describe('rowSummary', () => {
	it('melewati nilai kosong dan membatasi jumlah', () => {
		expect(rowSummary({ data: { eartag: 'DMB-1', weight_g: 38500, notes: '', x: null } })).toBe('eartag: DMB-1 · weight_g: 38500');
		expect(rowSummary({ data: { a: 1, b: 2, c: 3 } }, 2)).toBe('a: 1 · b: 2');
	});
});
