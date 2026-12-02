// Form "Pindahkan ABK" (POST /v1/employee-transfers, kontrak 06 §5.7). Validasi saat simpan: semua galat sekaligus,
// pesan persis dari kontrak. Jenis perpindahan (type) dan asal (from) ditentukan server — klien tidak mengirimnya.

export const TRANSFER_FIELDS = ['employee_id', 'pen_id', 'block_id', 'shift', 'effective_date', 'reason'] as const;
export type TransferField = (typeof TRANSFER_FIELDS)[number];
export type TransferValues = Record<TransferField, string>;

export const TRANSFER_MSG = {
	employee: 'ABK wajib dipilih.',
	pen: 'Kandang tujuan wajib dipilih.',
	block: 'Blok tujuan wajib dipilih.',
	shift: 'Shift tujuan wajib dipilih.',
	date: 'Tanggal efektif wajib diisi.',
	reason: 'Alasan wajib diisi.'
} as const;

const ISO = /^\d{4}-\d{2}-\d{2}$/;

export function isIsoDate(s: string): boolean {
	if (!ISO.test(s)) return false;
	const d = new Date(`${s}T00:00:00Z`);
	return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

export function readTransfer(fd: FormData): TransferValues {
	const v = {} as TransferValues;
	for (const f of TRANSFER_FIELDS) v[f] = String(fd.get(f) ?? '').trim();
	return v;
}

export function validateTransfer(v: TransferValues): Partial<Record<TransferField, string>> {
	const e: Partial<Record<TransferField, string>> = {};
	if (!v.employee_id) e.employee_id = TRANSFER_MSG.employee;
	if (!v.pen_id) e.pen_id = TRANSFER_MSG.pen;
	if (!v.block_id) e.block_id = TRANSFER_MSG.block;
	if (!v.shift) e.shift = TRANSFER_MSG.shift;
	if (!isIsoDate(v.effective_date)) e.effective_date = TRANSFER_MSG.date;
	if (!v.reason) e.reason = TRANSFER_MSG.reason;
	return e;
}

export function transferBody(v: TransferValues): Record<TransferField, string> {
	return { ...v };
}
