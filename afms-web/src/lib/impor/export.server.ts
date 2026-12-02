// Memulai ekspor di API dan memetakan hasilnya ke hasil form action.
//  - 201 → berkas siap: alihkan (303) ke URL bertanda tangan (≤ 5 menit) — sama dengan ekspor laporan yang ada.
//  - 202 → pekerjaan latar `Job` (07 §5.2): dikembalikan ke halaman, yang polling lewat /jobs/{id}.
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { isHttpUrl } from './helpers';
import type { ExportFile, Job } from './types';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export async function startExport(event: Ev, path: string, body: Record<string, unknown>) {
	const r = await api<ExportFile | Job>(event, path, { method: 'POST', body });
	if (!r.ok) return fail(r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503, { exportError: r.error.message });
	if (r.status === 202) return { exportJob: r.data as Job };
	const url = (r.data as ExportFile | undefined)?.url;
	if (!isHttpUrl(url)) return fail(502, { exportError: 'Berkas ekspor tidak dapat dibuka. Coba lagi.' }); // TODO(design)
	redirect(303, url, { external: true });
}

/** Format ekspor daftar yang didukung `POST /v1/exports` (xlsx|csv; pdf hanya profitability). */
export const parseListFormat = (v: FormDataEntryValue | null): 'xlsx' | 'csv' | null => (v === 'xlsx' || v === 'csv' ? v : null);
