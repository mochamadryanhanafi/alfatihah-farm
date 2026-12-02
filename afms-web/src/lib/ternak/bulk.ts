// Aksi massal ternak (kontrak 07 §6.10 `POST /v1/livestock/bulk-actions`). Helper murni: validasi, badan permintaan, hash pratinjau.
// Pesan galat persis dari kontrak; yang tidak tertulis ditandai TODO(design). Server tetap yang menentukan hasil per ternak.

export const BULK_MAX = 500;

export type BulkAction = 'move_pen' | 'assign_partner' | 'change_condition' | 'mark_exited';

/** Label tombol aksi (DESIGN.md §5.1: Pindah Kandang, Tetapkan Mitra, Ubah Status, Ubah Kondisi). */
export const BULK_LABEL: Record<BulkAction, string> = {
	move_pen: 'Pindah Kandang',
	assign_partner: 'Tetapkan Mitra',
	mark_exited: 'Ubah Status',
	change_condition: 'Ubah Kondisi'
};
export const BULK_ORDER: BulkAction[] = ['move_pen', 'assign_partner', 'mark_exited', 'change_condition'];

/** Izin tambahan per aksi (router hanya memeriksa livestock.manage). */
export const BULK_PERMISSION: Record<BulkAction, string | null> = {
	move_pen: 'transfer.manage',
	assign_partner: 'partner.view',
	mark_exited: 'exit.manage',
	change_condition: null
};

export const isBulkAction = (a: string): a is BulkAction => (BULK_ORDER as string[]).includes(a);

/** `sick` tidak tersedia (Kondisi Sakit dicatat lewat Kesehatan & Treatment). */
export const BULK_CONDITIONS = ['healthy', 'weak', 'nursing', 'weaned', 'adapting'] as const;
export const MOVE_REASONS = ['separation', 'capacity', 'quarantine', 'other'] as const;
export const BULK_EXIT_CATEGORIES = ['grant', 'farm_transfer', 'other'] as const;
/** Nilai khusus kolom Mitra: melepas mitra (`partner_id: null`). */
export const RELEASE_PARTNER = '__release';

export interface BulkValues {
	action: string;
	ids: string[];
	/** "Pilih semua hasil filter": kirim `filter` + `expected_count`, bukan `ids`. */
	all_filtered: boolean;
	expected_count: string;
	to_pen_id: string;
	to_block_id: string;
	reason: string;
	note: string;
	date: string;
	partner_id: string;
	condition: string;
	exit_category: string;
	exit_date: string;
	destination: string;
	exit_note: string;
}

export const PARAM_FIELDS = ['to_pen_id', 'to_block_id', 'reason', 'note', 'date', 'partner_id', 'condition', 'exit_category', 'exit_date', 'destination', 'exit_note'] as const;

export function readBulk(fd: FormData): BulkValues {
	const s = (k: string) => String(fd.get(k) ?? '');
	return {
		action: s('action'),
		ids: fd.getAll('ids').map(String).filter(Boolean),
		all_filtered: s('all_filtered') === '1',
		expected_count: s('expected_count'),
		to_pen_id: s('to_pen_id'),
		to_block_id: s('to_block_id'),
		reason: s('reason') || 'other',
		note: s('note'),
		date: s('date'),
		partner_id: s('partner_id'),
		condition: s('condition'),
		exit_category: s('exit_category'),
		exit_date: s('exit_date'),
		destination: s('destination'),
		exit_note: s('exit_note')
	};
}

export type BulkErrors = Record<string, string>;

/** Semua galat sekaligus. `canDo(action)` = izin tambahan aksi sudah terpenuhi (UI menghilangkan aksi terlarang; ini lapis kedua). */
export function validateBulk(v: BulkValues, today: string): BulkErrors {
	const e: BulkErrors = {};
	if (!isBulkAction(v.action)) {
		e.action = 'Aksi tidak dikenal.';
		return e;
	}
	if (v.all_filtered) {
		const n = Number(v.expected_count);
		if (!Number.isInteger(n) || n <= 0) e.selection = 'Pilih ternak terlebih dahulu.';
		else if (n > BULK_MAX) e.selection = 'Maksimal 500 ternak per aksi.';
	} else if (v.ids.length === 0) e.selection = 'Pilih ternak terlebih dahulu.';
	else if (v.ids.length > BULK_MAX) e.selection = 'Maksimal 500 ternak per aksi.';

	if (v.action === 'move_pen') {
		if (!v.to_pen_id.trim()) e.to_pen_id = 'Kandang tujuan wajib dipilih.';
		if (v.date.trim() && v.date.trim() > today) e.date = 'Tanggal mutasi tidak boleh melewati hari ini.';
		if (!(MOVE_REASONS as readonly string[]).includes(v.reason)) e.reason = 'Alasan mutasi wajib dipilih.';
		if (v.note.trim().length > 255) e.note = 'Catatan maksimal 255 karakter.'; // TODO(design)
	}
	if (v.action === 'assign_partner' && !v.partner_id.trim()) e.partner_id = 'Mitra wajib dipilih.'; // TODO(design): teks Mitra belum dipilih
	if (v.action === 'change_condition' && !(BULK_CONDITIONS as readonly string[]).includes(v.condition)) e.condition = 'Kondisi wajib dipilih.'; // TODO(design)
	if (v.action === 'mark_exited') {
		if (!(BULK_EXIT_CATEGORIES as readonly string[]).includes(v.exit_category)) e.exit_category = 'Jenis keluar wajib dipilih.';
		if (v.exit_date.trim() && v.exit_date.trim() > today) e.exit_date = 'Tanggal keluar tidak boleh melewati hari ini.'; // TODO(design)
		if (v.destination.trim().length > 120) e.destination = 'Tujuan maksimal 120 karakter.'; // TODO(design)
		if (v.exit_note.trim().length > 500) e.exit_note = 'Catatan maksimal 500 karakter.'; // TODO(design)
	}
	return e;
}

const nul = (s: string) => (s.trim() === '' ? undefined : s.trim());

/** `params` menurut aksi (kontrak §6.10). Field opsional kosong tidak dikirim. */
export function bulkParams(v: BulkValues): Record<string, unknown> {
	switch (v.action) {
		case 'move_pen':
			return { to_pen_id: v.to_pen_id.trim(), to_block_id: nul(v.to_block_id), reason: v.reason, note: nul(v.note), date: nul(v.date) };
		case 'assign_partner':
			return { partner_id: v.partner_id === RELEASE_PARTNER ? null : v.partner_id.trim() };
		case 'change_condition':
			return { condition: v.condition };
		case 'mark_exited':
			return { exit_category: v.exit_category, exit_date: nul(v.exit_date), destination: nul(v.destination), note: nul(v.exit_note) };
		default:
			return {};
	}
}

/** Badan permintaan. `filter` dipakai bila "semua hasil filter"; `expected_count` wajib menyertainya (kontrak §5.3). */
export function bulkBody(v: BulkValues, filter: Record<string, string>, dryRun: boolean): Record<string, unknown> {
	const selection = v.all_filtered ? { filter, expected_count: Number(v.expected_count) } : { ids: v.ids };
	return { action: v.action, selection, params: bulkParams(v), dry_run: dryRun };
}

/** Peta field galat API (`params.x` / `selection…`) → nama kontrol form. `note` milik mark_exited dipetakan ke `exit_note`. */
export function bulkFieldName(action: string, f: string): string {
	const k = f.replace(/^params./, "");
	if (k === "selection" || k.startsWith("selection.")) return "selection";
	if (k === "note" && action === "mark_exited") return "exit_note";
	return k;
}

/** Hash ringan (FNV-1a) badan permintaan TANPA dry_run: komit hanya sah bila isian sama dengan yang dipratinjau. Bukan pengaman; hanya cegah salah klik. */
export function bulkHash(v: BulkValues, filter: Record<string, string>): string {
	const body = { ...bulkBody({ ...v, ids: [...v.ids].sort() }, filter, false) } as Record<string, unknown>;
	delete body.dry_run;
	const text = JSON.stringify(body, (_k, val) => (val && typeof val === 'object' && !Array.isArray(val) ? Object.fromEntries(Object.entries(val).sort(([a], [b]) => a.localeCompare(b))) : val));
	let h = 0x811c9dc5;
	for (let i = 0; i < text.length; i++) {
		h ^= text.charCodeAt(i);
		h = Math.imul(h, 0x01000193) >>> 0;
	}
	return h.toString(16);
}

/** Hasil respons bulk (`data`). */
export interface BulkResult {
	action: string;
	dry_run: boolean;
	requested: number;
	succeeded: number;
	failed: number;
	documents?: { id: string; number: string }[];
	results: { livestock_id: string; eartag: string; status: string; error: { code: string; message: string } | null }[];
}

/** Ringkasan satu baris hasil (pratinjau/komit). */
export function bulkSummary(r: BulkResult): string {
	const verb = r.dry_run ? 'akan berhasil' : 'berhasil';
	return `${r.requested} ekor diminta: ${r.succeeded} ${verb}, ${r.failed} gagal.`; // TODO(design): teks ringkasan hasil aksi massal belum ada di DESIGN.md
}
