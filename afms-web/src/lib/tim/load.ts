// Pembantu pemuatan data modul Tim Kandang (server). Pola: API dulu; 501 → data contoh (ditandai); galat lain tidak disamarkan.
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isMissing, isNotImplemented, withoutActions, type PageInfo } from '#lib/server/list';
import { showDummy } from '#lib/server/empty-domain';
import type { FarmAccess } from '#lib/types';
import type { Viewer } from './sample';

export const FORBIDDEN_MESSAGE = 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.';

/** Tolak 403 bila tanpa izin lihat; kembalikan konteks peminta. */
export async function requireView(parent: () => Promise<{ permissions: string[]; farm: FarmAccess }>, permission: string): Promise<{ permissions: string[]; viewer: Viewer }> {
	const { permissions, farm } = await parent();
	if (!can(permissions, permission)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
	return { permissions, viewer: { permissions, selfEmployeeId: farm.employee?.id ?? null } };
}

export interface Loaded<T, S> {
	items: T[];
	page: PageInfo;
	summary: S | null;
	sample: boolean;
	loadError: string | null;
}

export async function loadList<T, S>(
	event: RequestEvent,
	path: string,
	query: Record<string, string>,
	fallback: () => { items: T[]; page: PageInfo; summary: S | null }
): Promise<Loaded<T, S>> {
	const r = await api<T[]>(event, path, { query });
	const dummy = await showDummy(event, r, query, path);
	if (r.ok && !dummy) return { items: r.data, page: (r.page as PageInfo) ?? {}, summary: (r.summary as S) ?? null, sample: false, loadError: null };
	// 501, atau daftar asli kosong tanpa saringan → data dummy (bertanda di UI).
	if (r.ok || isNotImplemented(r)) {
		const f = fallback();
		return { ...f, items: f.items.map(withoutActions), sample: true, loadError: null };
	}
	if (r.error.status === 403) error(403, r.error.message, { code: r.error.code });
	return { items: [], page: {}, summary: null, sample: false, loadError: r.error.message };
}

export interface LoadedOne<T> {
	item: T | null;
	sample: boolean;
	loadError: string | null;
}

export async function loadOne<T>(event: RequestEvent, path: string, query: Record<string, string>, fallback: () => T | null): Promise<LoadedOne<T>> {
	const r = await api<T>(event, path, { query });
	if (r.ok) return { item: r.data, sample: false, loadError: null };
	if (isMissing(r) && fallback()) return { item: withoutActions(fallback()), sample: true, loadError: null };
	if (isNotImplemented(r)) {
		const item = fallback();
		if (!item) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
		return { item: withoutActions(item), sample: true, loadError: null };
	}
	if (r.error.status === 404 || r.error.status === 403) error(r.error.status, r.error.message, { code: r.error.code });
	return { item: null, sample: false, loadError: r.error.message };
}
