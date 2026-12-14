// Penentu "data asli belum ada sama sekali" untuk tampilan data dummy (hanya server).
import type { RequestEvent } from '@sveltejs/kit';
import { api, type ApiResult } from './api';
import { isEmptyUnfiltered } from './list';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

/**
 * true = endpoint daftar `path` tidak punya SATU baris pun di farm ini, di periode mana pun.
 * Dipakai setelah daftar asli (tanpa saringan) kosong: banyak daftar dibatasi periode bawaan (bulan/hari ini),
 * jadi kosong di periode itu belum tentu berarti data asli belum ada. Bila `period=all` ditolak (endpoint tanpa
 * periode), dicoba tanpa periode. Galat apa pun → false (tidak menampilkan dummy; lebih aman).
 */
export async function domainIsEmpty(event: Ev, path: string): Promise<boolean> {
	const all = await api<unknown[]>(event, path, { query: { period: 'all', limit: 1 } });
	if (all.ok) return Array.isArray(all.data) && all.data.length === 0;
	if (all.error.status !== 400 && all.error.status !== 422) return false;
	const plain = await api<unknown[]>(event, path, { query: { limit: 1 } });
	return plain.ok && Array.isArray(plain.data) && plain.data.length === 0;
}

/**
 * Daftar asli kosong tanpa saringan DAN domainnya belum punya data sama sekali → tampilkan data dummy
 * (bertanda "Data dummy" di UI; aksi dinonaktifkan; tidak pernah dikirim ke API).
 */
export async function showDummy(event: Ev, r: ApiResult<unknown>, query: Record<string, string>, path: string): Promise<boolean> {
	return isEmptyUnfiltered(r, query) && (await domainIsEmpty(event, path));
}
