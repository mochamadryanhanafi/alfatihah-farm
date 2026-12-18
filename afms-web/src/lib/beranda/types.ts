// Tipe respons `GET /v1/home` yang dipakai Beranda Denah. Sumber: afms-api/docs/endpoints/01-inti-umum.md §4.8–§4.9.
// Tiap blok dihilangkan server bila izinnya tidak ada, jadi semua opsional. Varian `manager` tidak memuat rupiah
// untuk peran tanpa `finance.view` (beranda ini hanya untuk peran tersebut).

export interface HomeTarget {
	screen: string;
	id?: string | null;
	params?: Record<string, string>;
}

export interface AttentionItem {
	key: string;
	severity: 'danger' | 'warning';
	count: number | null;
	title: string;
	subtitle: string | null;
	short_label: string;
	/** Dihilangkan server bila pengguna tidak boleh membuka tujuannya (baris tampil tanpa chevron). */
	target?: HomeTarget;
}

export interface LivestockSummary {
	scope: 'farm' | 'own_pen';
	scope_pen_name: string | null;
	active_count: number;
	pen_count: number;
	sick_count: number;
	quarantined_count: number;
	unweighed_count: number;
}

export interface TaskToday {
	id: string;
	title: string;
	pen_name: string | null;
	assignee_name: string | null;
	due_at: string | null;
	status: string;
	is_overdue: boolean;
}

export interface TasksToday {
	scope: 'all' | 'mine';
	done_count: number;
	total_count: number;
	items: TaskToday[];
}

export interface LastHandover {
	id: string;
	pen_name: string;
	from_shift: string;
	to_shift: string;
	handed_over_at: string;
	from_name: string;
	to_name: string;
	variance_count: number;
}

export interface Home {
	variant: 'super_admin' | 'manager' | 'finance' | 'staff' | 'cold_storage';
	attention?: { total: number; items: AttentionItem[] };
	quick_actions?: string[];
	livestock_summary?: LivestockSummary;
	tasks_today?: TasksToday;
	last_handover?: LastHandover | null;
}
