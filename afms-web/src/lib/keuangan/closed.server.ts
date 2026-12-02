import type { RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import type { AccountingPeriod } from './types';

/**
 * Bulan (YYYY-MM) yang berstatus `closed`, untuk menawarkan "Ajukan Adjustment".
 * Kontrak 07 §6.15 menyebut `adjust` di `allowed_actions` Biaya/Pendapatan, tetapi API belum mengirimnya
 * (lihat laporan) — sementara dipakai daftar periode dari server. Kosong bila tanpa izin lihat/ajukan.
 */
export async function closedPeriods(event: Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>, permissions: readonly string[]): Promise<string[]> {
	if (!can(permissions, 'period.adjust') || !can(permissions, 'period.view') || !can(permissions, 'finance.view')) return [];
	const r = await api<AccountingPeriod[]>(event, '/v1/accounting-periods', { query: { status: 'closed', limit: 100 } });
	return r.ok ? r.data.filter((p) => p.status === 'closed').map((p) => p.period) : [];
}
