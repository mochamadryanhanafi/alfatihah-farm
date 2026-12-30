// Tipe respons API modul Ternak. Kontrak: afms-api/docs/endpoints/02-ternak.md §4.
// Bobot = gram (integer). Field 💰 dihilangkan server bila izin tak ada → opsional di sini.

import type { PageInfo } from '#lib/server/list';

export type { PageInfo };

export interface Location {
	pen_id: string;
	pen_name: string;
	block_id: string | null;
	block_code: string | null;
	is_quarantine_block: boolean;
}

export interface PersonRef {
	id: string;
	name: string;
}

export interface LivestockRef {
	id: string;
	eartag: string;
	sex: string;
	breed_name: string | null;
	status: string;
	location: Location | null;
}

/** Butir daftar Master Data (§4.2). */
export interface Livestock extends LivestockRef {
	condition: string;
	is_quarantined: boolean;
	last_weight_g: number | null;
	exit_date: string | null;
}

export interface LivestockExitInfo {
	exit_id: string;
	category: string;
	date: string;
	exit_weight_g: number | null;
	cause: string | null;
}

/** Detail ternak (§4.3). Semua field di luar `Livestock` opsional agar contoh turunan dari baris daftar tetap valid. */
/** Dokumen yang sedang memakai ternak (02 §4.3); butir tanpa izin tidak dikirim server. */
export interface CurrentActivity {
	kind: 'sales_order' | 'shipment' | 'slaughter_batch' | 'transfer' | (string & {});
	id: string;
	number: string;
	status: string;
	date: string;
}

export interface LivestockDetail extends Livestock {
	photo_url?: string | null;
	breed?: { id: string; name: string } | null;
	birth_date?: string | null;
	eartag_color?: string | null;
	origin?: string;
	supplier?: { id: string; name: string } | null;
	partner?: { id: string; name: string } | null;
	dam?: { id: string; eartag: string } | null;
	entry_date?: string;
	initial_weight_g?: number;
	last_weighed_on?: string | null;
	weight_gain_g?: number;
	adg_g_per_day?: number | null;
	located_since?: string | null;
	active_quarantine_id?: string | null;
	/** Kosong pada API yang belum diperbarui. */
	current_activities?: CurrentActivity[];
	notes?: string | null;
	/** 💰 finance.view */
	purchase_price_amount?: number | null;
	/** 💰 finance.view */
	accumulated_cost_amount?: number;
	exit?: LivestockExitInfo | null;
	version?: number;
	allowed_actions: string[];
}

export interface LivestockSummary {
	sick_count: number;
	quarantined_count: number;
	total_weight_g: number;
}

export interface Intake {
	id: string;
	livestock: LivestockRef;
	entry_date: string;
	initial_weight_g: number;
	origin: string;
	source_name: string | null;
	placement: Location;
}

export interface IntakeSummary {
	intake_count: number;
	total_initial_weight_g: number;
	avg_initial_weight_g: number;
	top_supplier: { id: string; name: string; count: number } | null;
	by_date: { date: string; count: number }[];
}

export interface ExitSource {
	type: string;
	id: string | null;
	number: string | null;
	customer_name: string | null;
	can_open: boolean;
}

/** Ternak keluar: butir daftar + field khusus detail (opsional). */
export interface Exit {
	id: string;
	number: string;
	livestock: LivestockRef;
	category: string;
	date: string;
	origin_location: Location | null;
	exit_weight_g: number | null;
	source: ExitSource;
	last_weight_g?: number | null;
	customer?: { id: string; name: string } | null;
	pic?: PersonRef | null;
	cause?: string | null;
	destination?: string | null;
	notes?: string | null;
	recorded_at?: string;
	allowed_actions?: string[];
}

export interface ExitSummary {
	sold_count: number;
	dead_count: number;
	slaughtered_count: number;
	total_count: number;
}

/** Kematian: butir daftar + field khusus detail (opsional). 💰 hanya bila izin (finance.view / mortality.approve). */
export interface Mortality {
	id: string;
	number: string;
	livestock: LivestockRef;
	date: string;
	death_weight_g: number;
	cause: string;
	officer: PersonRef;
	status: string;
	loss_amount?: number;
	price_per_kg_amount?: number;
	notes?: string | null;
	photo_url?: string | null;
	exit_id?: string;
	reported_by?: PersonRef;
	created_at?: string;
	approved_by?: PersonRef | null;
	approved_at?: string | null;
	allowed_actions?: string[];
}

export interface MortalitySummary {
	dead_count: number;
	pending_approval_count: number;
	/** 💰 */
	loss_amount?: number;
}

export interface Weighing {
	id: string;
	date: string;
	type: string;
	weight_g: number;
	previous_weight_g: number | null;
	delta_weight_g: number | null;
	delta_percent: number | null;
	is_unusual: boolean;
	correction_state: string;
	officer: PersonRef;
	notes: string | null;
}

export interface WeighingsSummary {
	initial_weight_g: number;
	last_weight_g: number;
	total_gain_g: number;
	adg_g_per_day: number | null;
}

export interface HealthRecord {
	id: string;
	date: string;
	treatment_type: { id: string; name: string };
	complaint: string | null;
	action: string | null;
	medicine: { id: string; name: string } | null;
	dose: string | null;
	result_notes: string | null;
	officer: PersonRef;
	status_after: string;
	is_recovered: boolean;
}

export interface Movement {
	id: string;
	type: string;
	date: string;
	from: Location | null;
	to: Location;
	transfer: { id: string; number: string } | null;
}

export interface LivestockDocument {
	id: string;
	name: string;
	content_type: string;
	size: number;
	uploaded_at: string;
	uploaded_by: PersonRef;
	file_url: string;
}

export interface LookupOption {
	id: string;
	label: string;
}

/** Data satu tab detail ternak (hanya tab aktif yang dimuat). */
export type TabData =
	| { tab: 'ringkasan' }
	| { tab: 'bobot'; rows: Weighing[]; summary: WeighingsSummary | null; page: PageInfo | null }
	| { tab: 'kesehatan'; rows: HealthRecord[]; episodes: number | null; page: PageInfo | null }
	| { tab: 'mutasi'; rows: Movement[]; page: PageInfo | null }
	| { tab: 'dokumen'; rows: LivestockDocument[]; page: PageInfo | null };
