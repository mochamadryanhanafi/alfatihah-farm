// Tipe respons API — kontrak: afms-api/docs/endpoints/02-ternak.md §4.5–4.7, §5.11–5.21.
// Bobot = integer gram. Modul ini tidak memuat field rupiah.

export interface Location {
	pen_id: string;
	pen_name: string;
	block_id: string | null;
	block_code: string | null;
	is_quarantine_block: boolean;
}

export interface LivestockRef {
	id: string;
	eartag: string;
	sex: string;
	breed_name: string | null;
	status: string;
	location: Location | null;
}

export interface PersonRef {
	id: string;
	name: string;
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
	correction: {
		replaces_id: string;
		previous_weight_g: number;
		reason: string;
		corrected_by: PersonRef;
		corrected_at: string;
	} | null;
	livestock: LivestockRef;
	officer: PersonRef;
	notes: string | null;
	created_at: string;
	allowed_actions: string[];
}

export interface WeighingSummary {
	weighed_count: number;
	avg_weight_g: number;
	never_weighed_count: number;
	overdue_count: number;
}

export interface OverdueLivestock {
	livestock: LivestockRef;
	last_weight_g: number;
	last_weighed_on: string | null;
	days_since_last_weighing: number | null;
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
	livestock: LivestockRef;
	officer: PersonRef;
	status_after: string;
	is_recovered: boolean;
	// hanya detail
	quarantine?: { id: string; location: Location } | null;
	recovered_at?: string | null;
	recovered_by?: PersonRef | null;
	recorded_by?: PersonRef;
	created_at?: string;
	allowed_actions?: string[];
}

/** Catatan kesehatan ringkas di dalam Quarantine (tanpa livestock/officer lengkap pada `last_health_record`). */
export interface HealthRecordBrief {
	id: string;
	date: string;
	treatment_type: { id: string; name: string };
	complaint?: string | null;
	action: string | null;
	medicine: { id: string; name: string } | null;
	dose: string | null;
	result_notes: string | null;
	officer?: PersonRef;
	status_after?: string;
	is_recovered?: boolean;
}

export interface HealthSummary {
	quarantined_count: number;
	sick_count: number;
	treatment_count: number;
	recovered_count: number;
}

export interface Quarantine {
	id: string;
	livestock: LivestockRef;
	status: string;
	source: string;
	quarantine_location: Location;
	origin_location: Location | null;
	start_date: string;
	end_date: string | null;
	duration_days: number;
	complaint: string | null;
	last_health_record: HealthRecordBrief | null;
	officer: PersonRef | null;
	// hanya detail
	is_health_cleared?: boolean | null;
	destination?: string | null;
	end_transfer?: { id: string; number: string } | null;
	end_notes?: string | null;
	health_records?: HealthRecordBrief[];
	allowed_actions?: string[];
}

export interface QuarantineSummary {
	quarantined_count: number;
	recovered_count: number;
	dead_count: number;
	avg_duration_days: number | null;
}
