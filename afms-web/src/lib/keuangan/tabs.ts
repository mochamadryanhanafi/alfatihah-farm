// Tab profil mitra (DESIGN.md §10.1: 8 tab).
export const PARTNER_TABS = [
	{ key: 'ringkasan', label: 'Ringkasan' },
	{ key: 'kontrak', label: 'Kontrak' },
	{ key: 'ternak', label: 'Ternak' },
	{ key: 'biaya', label: 'Biaya' },
	{ key: 'klaim', label: 'Klaim' },
	{ key: 'ledger', label: 'Ledger' },
	{ key: 'settlement', label: 'Settlement' },
	{ key: 'riwayat', label: 'Riwayat' }
] as const;

export type PartnerTab = (typeof PARTNER_TABS)[number]['key'];
