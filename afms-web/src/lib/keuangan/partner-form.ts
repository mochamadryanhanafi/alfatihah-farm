// Formulir Mitra (Tambah/Ubah) — DESIGN.md §10.1, kontrak 07 §6.14.1. Validasi rinci ditegakkan API.
import { bankAccountBody, nullIfBlank } from './act';
import type { Partner } from './types';

export const PARTNER_FIELDS = ['name', 'scheme', 'pic_name', 'phone', 'email', 'address', 'notes', 'bank_name', 'account_number', 'account_holder'] as const;
export type PartnerField = (typeof PARTNER_FIELDS)[number];
export type PartnerValues = Record<PartnerField, string>;

export const emptyPartner = (): PartnerValues => Object.fromEntries(PARTNER_FIELDS.map((f) => [f, ''])) as PartnerValues;

export function partnerValues(p: Partner): PartnerValues {
	return {
		name: p.name,
		scheme: p.scheme,
		pic_name: p.pic_name ?? '',
		phone: p.phone ?? '',
		email: p.email ?? '',
		address: p.address ?? '',
		notes: p.notes ?? '',
		bank_name: p.bank_account?.bank_name ?? '',
		account_number: p.bank_account?.account_number ?? '',
		account_holder: p.bank_account?.account_holder ?? ''
	};
}

/** Badan POST/PATCH. Skema hanya dikirim bila perlu (PATCH ditolak bila kontrak aktif dan skema ikut dikirim). */
export function partnerBody(v: PartnerValues, opts: { includeScheme: boolean }): Record<string, unknown> {
	return {
		name: v.name.trim(),
		...(opts.includeScheme ? { scheme: v.scheme } : {}),
		pic_name: nullIfBlank(v.pic_name),
		phone: nullIfBlank(v.phone),
		email: nullIfBlank(v.email),
		address: nullIfBlank(v.address),
		notes: nullIfBlank(v.notes),
		bank_account: bankAccountBody(v.bank_name, v.account_number, v.account_holder)
	};
}

/** `bank_account.account_number` → `account_number` agar cocok dengan nama field formulir. */
export function partnerFieldErrors(fields: Record<string, string>): Partial<Record<PartnerField, string>> {
	const out: Partial<Record<PartnerField, string>> = {};
	for (const [k, msg] of Object.entries(fields)) {
		const key = k.replace(/^bank_account\./, '') as PartnerField;
		if ((PARTNER_FIELDS as readonly string[]).includes(key)) out[key] ??= msg;
	}
	return out;
}
