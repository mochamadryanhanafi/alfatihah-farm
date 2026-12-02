// Tipe respons API Impor & pekerjaan latar. Kontrak: afms-api/docs/endpoints/07-web-admin.md §5.2, §6.9, §6.11.

export type ImportResource = 'livestock_intakes' | 'weighings' | 'master_data';
export type ImportStatus = 'validating' | 'validated' | 'failed' | 'committing' | 'committed' | 'cancelled' | 'expired';
export type ImportRowStatus = 'valid' | 'warning' | 'error';

export interface PersonRef {
	id: string;
	name: string;
}

export interface ImportRecord {
	id: string;
	resource: ImportResource;
	dataset: string | null;
	status: ImportStatus;
	file_name: string;
	row_count: number | null;
	valid_count: number | null;
	warning_count: number | null;
	error_count: number | null;
	skipped_count: number | null;
	commit_summary: { created_count: number; skipped_count: number } | null;
	error: { code: string; message: string } | null;
	created_by: PersonRef | null;
	created_at: string;
	committed_at: string | null;
	expires_at: string | null;
	allowed_actions: string[];
}

export interface ImportTemplateColumn {
	key: string;
	label: string;
	type: string;
	required: boolean;
	example: string | null;
	notes: string | null;
}

export interface ImportTemplate {
	key: string;
	resource: ImportResource;
	dataset: string | null;
	label: string;
	write_permission: string;
	max_rows: number;
	columns: ImportTemplateColumn[];
}

export interface ImportRowIssue {
	field?: string;
	code: string;
	message: string;
}

export interface ImportRow {
	row_number: number;
	status: ImportRowStatus;
	data: Record<string, unknown>;
	errors: ImportRowIssue[];
	warnings: ImportRowIssue[];
}

export type JobStatus = 'queued' | 'running' | 'succeeded' | 'failed' | 'expired';

export interface JobResult {
	url: string;
	filename: string;
	content_type: string;
	size: number;
	row_count: number;
	expires_at: string;
}

export interface Job {
	id: string;
	kind: 'export' | 'report_export';
	status: JobStatus;
	progress_percent: number | null;
	created_at: string;
	finished_at: string | null;
	result: JobResult | null;
	error: { code: string; message: string } | null;
}

export interface ExportFormat {
	format: string;
	label: string;
	/** Form action (mis. `?/export` atau `?/exportAsync`), boleh memuat query. */
	action: string;
}

/** Berkas unduhan siap pakai (respons ekspor sinkron `201`). */
export type ExportFile = JobResult;
