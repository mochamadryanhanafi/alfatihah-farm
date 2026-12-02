import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { api } from '#lib/server/api';
import { firstHref, isNotImplemented, nextHref, type PageInfo } from '#lib/server/list';
import { sampleNotifications } from '#lib/umum/sample';
import type { AppNotification } from '#lib/umum/types';

const NOT_READY = 'Belum tersedia: endpoint notifikasi belum diimplementasikan di API, jadi status baca belum dapat diubah.';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	// Notifikasi tidak punya izin khusus: server menyaring per jenis menurut izin pengguna (01 §5.14).
	const filter = url.searchParams.get('filter') === 'unread' ? 'unread' : 'all';
	const cursor = url.searchParams.get('cursor') ?? undefined;

	const r = await api<AppNotification[]>(event, '/v1/notifications', { query: { filter, cursor } });
	let items: AppNotification[] = [];
	let page: PageInfo = {};
	let unread = 0;
	let sample = false;
	let loadError: string | null = null;

	if (r.ok) {
		items = r.data;
		page = (r.page as PageInfo) ?? {};
		unread = ((r.summary as { unread_count?: number } | undefined)?.unread_count) ?? 0;
	} else if (isNotImplemented(r)) {
		const s = sampleNotifications(permissions, { filter, cursor });
		items = s.items;
		page = s.page;
		unread = s.unread;
		sample = true;
	} else loadError = r.error.message;

	return {
		items,
		unread,
		filter,
		sample,
		loadError,
		hasMore: Boolean(page.has_more && page.next_cursor),
		total: page.total,
		next: page.has_more && page.next_cursor ? nextHref(url, page.next_cursor) : null,
		first: cursor ? firstHref(url) : null
	};
};

/** Hanya jalur relatif di situs ini (cegah open redirect). */
function safeHref(v: FormDataEntryValue | null): string | null {
	const s = typeof v === 'string' ? v : '';
	return s.startsWith('/') && !s.startsWith('//') && !s.includes('\\') ? s : null;
}

export const actions: Actions = {
	read: async (event) => {
		const id = String((await event.request.formData()).get('id') ?? '');
		if (!id) return fail(400, { message: 'Notifikasi tidak ditemukan.' });
		const r = await api<void>(event, `/v1/notifications/${encodeURIComponent(id)}/read`, { method: 'POST' });
		if (r.ok) return { ok: 'Notifikasi ditandai dibaca.' };
		return fail(r.error.status || 500, { message: isNotImplemented(r) ? NOT_READY : r.error.message });
	},
	readAll: async (event) => {
		const r = await api<{ marked_count: number; unread_count: number }>(event, '/v1/notifications/read-all', { method: 'POST' });
		if (r.ok) return { ok: 'Semua notifikasi ditandai dibaca.' };
		return fail(r.error.status || 500, { message: isNotImplemented(r) ? NOT_READY : r.error.message });
	},
	/** Buka: tandai dibaca dulu; kegagalannya tidak menghalangi navigasi (01 §5.16). */
	open: async (event) => {
		const fd = await event.request.formData();
		const id = String(fd.get('id') ?? '');
		const href = safeHref(fd.get('href'));
		if (id) await api<void>(event, `/v1/notifications/${encodeURIComponent(id)}/read`, { method: 'POST' });
		if (!href) return fail(400, { message: 'Tujuan notifikasi tidak dapat dibuka.' });
		redirect(303, href);
	}
};
