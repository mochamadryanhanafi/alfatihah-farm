/** Hasil undangan dari API (kontrak 07 §6.3). `setup_url` hanya ada bila tautan harus disampaikan manual. */
export interface Invitation {
	delivery?: 'email' | 'manual';
	setup_url?: string;
	delivery_failed?: boolean;
}

export function manualLink(inv: unknown): { setupUrl: string | null; setupFailed: boolean } {
	const i = (inv ?? {}) as Invitation;
	return { setupUrl: i.delivery === 'manual' ? (i.setup_url ?? null) : null, setupFailed: i.delivery_failed === true };
}
