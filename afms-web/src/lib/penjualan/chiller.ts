// Lampiran biaya mobil chiller (07 §6.13.4). Server menghitung jam lembur dan biaya — klien hanya
// mengisi rute, jarak, jam berangkat/kembali, lalu menampilkan hasil server.

export interface ChillerDetails {
	route: string;
	/** Desimal sebagai string, 2 angka desimal. */
	distance_km: string;
	depart_at: string;
	return_at: string;
	overtime_hours: string;
	// 💰 hanya bila pengguna punya finance.view.
	chiller_amount?: number;
	overtime_amount?: number;
	rate_per_km_amount?: number;
	driver_overtime_rate_per_hour_amount?: number;
	work_start_time: string;
	work_end_time: string;
	updated_at: string;
}

export interface ChillerResponse {
	data: ChillerDetails | null;
	allowed_actions: string[];
}

const pad = (n: number) => String(n).padStart(2, '0');
const JAKARTA_OFFSET_MIN = 7 * 60;

/** ISO (zona apa pun) → nilai `<input type="datetime-local">` dalam waktu Asia/Jakarta (WIB tetap +07:00). */
export function toLocalInput(iso: string | null | undefined): string {
	if (!iso) return '';
	const t = Date.parse(iso);
	if (Number.isNaN(t)) return '';
	const d = new Date(t + JAKARTA_OFFSET_MIN * 60_000);
	return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}T${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}`;
}

/** Nilai `datetime-local` (waktu Jakarta) → ISO dengan offset `+07:00`; kosong/tak valid → `null`. */
export function fromLocalInput(value: string | null | undefined): string | null {
	const s = (value ?? '').trim();
	const m = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})(?::(\d{2}))?$/.exec(s);
	if (!m) return null;
	return `${m[1]}T${m[2]}:${m[3] ?? '00'}+07:00`;
}

/** Jarak "12,5" (koma desimal id-ID) → "12.5" untuk API. Tidak memvalidasi rentang (itu tugas server). */
export function normalizeDecimal(raw: string | null | undefined): string {
	return (raw ?? '').trim().replace(/\s+/g, '').replace(',', '.');
}

export interface ChillerForm {
	route: string;
	distance_km: string;
	depart_at: string;
	return_at: string;
	reason: string;
	version: number | undefined;
	clear: boolean;
}

/** Badan `PUT /v1/sales-orders/{id}/chiller-details`. `reason` hanya dikirim bila diisi (wajib bila SO sudah punya invoice — dicek API). */
export function buildChillerBody(f: ChillerForm): Record<string, unknown> {
	const body: Record<string, unknown> = {};
	if (f.clear) {
		body.clear = true;
	} else {
		body.route = f.route.trim();
		body.distance_km = normalizeDecimal(f.distance_km);
		const dep = fromLocalInput(f.depart_at);
		const ret = fromLocalInput(f.return_at);
		// Kosong/tak valid dikirim sebagai null agar server yang menolak dengan pesannya sendiri.
		body.depart_at = dep;
		body.return_at = ret;
	}
	if (f.version !== undefined) body.version = f.version;
	if (f.reason.trim()) body.reason = f.reason.trim();
	return body;
}
