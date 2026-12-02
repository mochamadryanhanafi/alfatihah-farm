// Aksi POST dokumen pengiriman yang membawa `warnings` dari API (mis. `shipment_variance` pada penerimaan dengan selisih).
// Server sumber kebenaran: pesan peringatan dan nomor dokumen SELISIH diteruskan APA ADANYA; tidak dihitung ulang di klien.
import type { RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { toFailure, type ActionResult } from '#lib/penjualan/actions.server';

interface WithVariance {
	variance?: { number?: string | null } | null;
}

/** Gabungkan pesan sukses + peringatan API (+ nomor dokumen SELISIH bila ada). Murni. */
export function successMessage(okMessage: string, warnings: unknown[] | undefined, variance?: WithVariance['variance']): string {
	const parts = [okMessage];
	for (const w of warnings ?? []) {
		const m = (w as { message?: unknown } | null)?.message;
		if (typeof m === 'string' && m.trim() !== '') parts.push(m.trim());
	}
	// TODO(design): kalimat "Dokumen selisih: …" belum ada di DESIGN.md §9.9 (nomor SELISIH-… dari respons server).
	if (variance?.number) parts.push(`Dokumen selisih: ${variance.number}.`);
	return parts.join(' ');
}

export async function runPostWarn(event: RequestEvent, path: string, body: unknown, okMessage: string, idempotencyKey?: string) {
	const r = await api<WithVariance | null>(event, path, { method: 'POST', body, idempotencyKey });
	if (!r.ok) return toFailure(r.error);
	return { ok: true, message: successMessage(okMessage, r.warnings, r.data?.variance) } satisfies ActionResult;
}
