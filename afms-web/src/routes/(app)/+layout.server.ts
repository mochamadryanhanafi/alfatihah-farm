import { error, redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import { api } from '#lib/server/api';
import { clearSession, hasSession, setFarm } from '#lib/server/session';
import { NAV_MINI_COOKIE, NAV_WIDE_VALUE } from '#lib/nav';
import type { Me } from '#lib/types';

/** Semua halaman di (app) butuh sesi. Memuat profil, farm aktif, izin, dan jumlah notifikasi belum dibaca. */
export const load: LayoutServerLoad = async (event) => {
	const { cookies, url, locals } = event;
	const toLogin = () => redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);

	if (!hasSession(cookies)) toLogin();

	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) {
		if (me.error.status === 401) {
			clearSession(cookies);
			toLogin();
		}
		error(me.error.status || 503, me.error.message, { code: me.error.code });
	}

	if (me.data.must_change_password) redirect(303, '/verifikasi-akun');

	const farms = me.data.farms;
	const farm = farms.find((f) => f.id === locals.farmId) ?? farms[0];
	if (!farm) error(403, 'Akun Anda belum terdaftar di farm mana pun. Hubungi admin farm.', { code: 'account_inactive' });
	if (farm.id !== locals.farmId) {
		setFarm(cookies, farm.id);
		locals.farmId = farm.id;
	}

	// Lencana notifikasi: kegagalan tidak boleh menjatuhkan halaman.
	const unread = await api<{ unread_count: number }>(event, '/v1/notifications/unread-count');

	return {
		me: me.data,
		farm,
		farms,
		permissions: farm.permissions,
		unread: unread.ok ? unread.data.unread_count : 0,
		// Bawaan menu kecil; hanya lebar bila pengguna memilih melebarkannya.
		navMini: cookies.get(NAV_MINI_COOKIE) !== NAV_WIDE_VALUE,
		// Tema dari cookie (dibaca di hooks.server.ts) untuk ikon tombol tema saat render server.
		theme: event.locals.theme
	};
};
