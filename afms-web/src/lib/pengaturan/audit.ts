// Pembantu tampilan Audit Trail (murni, diuji).
import type { AuditLog } from './types';

/** Nilai perubahan → teks. `null`/kosong → "—"; boolean → Ya/Tidak; objek → JSON ringkas. */
export function formatChangeValue(v: unknown): string {
	if (v === null || v === undefined || v === '') return '—';
	if (typeof v === 'boolean') return v ? 'Ya' : 'Tidak';
	if (typeof v === 'number') return v.toLocaleString('id-ID');
	if (typeof v === 'string') return v;
	return JSON.stringify(v);
}

/** Untuk daftar: maksimal 4 field (kontrak `changes_preview`). */
export function previewChanges(log: Pick<AuditLog, 'changes_preview' | 'changes'>, max = 4) {
	return (log.changes_preview ?? log.changes ?? []).slice(0, max);
}

/** Pemilik perubahan: `null` = sistem. */
export function actorName(log: Pick<AuditLog, 'actor'>): string {
	return log.actor?.name ?? 'Sistem';
}
