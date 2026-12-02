// Pembantu formulir Customer (AFMS-503). Kontrak: afms-api/docs/endpoints/05-penjualan.md §5.1 (POST/PATCH /v1/customers).
// Validasi (nama wajib, panjang, format telepon/email) dilakukan API dan semua galat field tampil sekaligus; klien hanya
// membentuk badan permintaan. Formulir ini tidak memuat field uang (💰): kontrak customer tidak punya.

export const CUSTOMER_FIELDS = ['name', 'type', 'company', 'phone', 'whatsapp', 'email', 'tax_id', 'address', 'note'] as const;
export type CustomerField = (typeof CUSTOMER_FIELDS)[number];
export type CustomerValues = Record<CustomerField, string> & { is_active: boolean };
export type CustomerErrors = Partial<Record<CustomerField | 'is_active' | 'version', string>>;

export function emptyCustomer(): CustomerValues {
	return { name: '', type: 'retail', company: '', phone: '', whatsapp: '', email: '', tax_id: '', address: '', note: '', is_active: true };
}

export interface CustomerLike {
	name: string;
	type: string;
	company?: string | null;
	phone?: string | null;
	whatsapp?: string | null;
	email?: string | null;
	tax_id?: string | null;
	address?: string | null;
	note?: string | null;
	is_active: boolean;
}

export function customerFromDetail(c: CustomerLike): CustomerValues {
	return {
		name: c.name,
		type: c.type,
		company: c.company ?? '',
		phone: c.phone ?? '',
		whatsapp: c.whatsapp ?? '',
		email: c.email ?? '',
		tax_id: c.tax_id ?? '',
		address: c.address ?? '',
		note: c.note ?? '',
		is_active: c.is_active
	};
}

/** Badan permintaan: teks di-trim, isian opsional kosong → `null` (PATCH: mengosongkan field). `version` hanya untuk PATCH. */
export function customerBody(v: CustomerValues, version?: number): Record<string, unknown> {
	const opt = (s: string) => (s.trim() === '' ? null : s.trim());
	const b: Record<string, unknown> = {
		name: v.name.trim(),
		type: v.type,
		company: opt(v.company),
		phone: opt(v.phone),
		whatsapp: opt(v.whatsapp),
		email: opt(v.email),
		tax_id: opt(v.tax_id),
		address: opt(v.address),
		note: opt(v.note),
		is_active: v.is_active
	};
	if (version !== undefined) b.version = version;
	return b;
}
