import type { Cookies } from '@sveltejs/kit';
import type { TokenPair } from '#lib/types';

export const COOKIE = {
	access: 'afms_at',
	refresh: 'afms_rt',
	farm: 'afms_farm'
} as const;

const THIRTY_DAYS = 30 * 24 * 60 * 60;
const SEVEN_DAYS = 7 * 24 * 60 * 60;

/**
 * Cookie `Secure` WAJIB di produksi (HTTPS). Hanya untuk uji sementara lewat http://IP, setel
 * AFMS_INSECURE_COOKIES=true — tanpa itu browser membuang cookie Secure dari HTTP dan login tampak berhasil
 * tetapi sesi tidak tersimpan. Jangan dipakai di produksi.
 */
function insecureCookies(): boolean {
	return (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env?.AFMS_INSECURE_COOKIES === 'true';
}

function base(secureHint: boolean) {
	return { path: '/', httpOnly: true, sameSite: 'lax' as const, secure: secureHint && !insecureCookies() };
}

/**
 * Menyimpan token di cookie HttpOnly (browser tidak pernah membaca token lewat JS).
 * Supaya pengguna tidak login ulang tiap kali membuka aplikasi (keputusan 2026-12-07), sesi SELALU bertahan
 * melewati penutupan browser — minimal 7 hari tanpa `remember`, 30 hari (penuh, mengikuti `RefreshTTL` server)
 * bila "Ingat saya" dicentang. Trade-off keamanan yang disadari: di perangkat bersama/publik sesi tetap aktif
 * lebih lama — cocok untuk perangkat pribadi/tim seperti di kandang/kantor.
 */
export function setTokens(cookies: Cookies, tokens: TokenPair, remember: boolean): void {
	const opts = base(true);
	cookies.set(COOKIE.access, tokens.access_token, { ...opts, maxAge: Math.max(tokens.expires_in - 10, 1) });
	cookies.set(COOKIE.refresh, tokens.refresh_token, { ...opts, maxAge: remember ? THIRTY_DAYS : SEVEN_DAYS });
	// Menyimpan pilihan "ingat saya" agar rotasi refresh tidak mengubahnya.
	cookies.set('afms_rm', remember ? '1' : '0', { ...opts, maxAge: remember ? THIRTY_DAYS : SEVEN_DAYS });
}

export function rememberChosen(cookies: Cookies): boolean {
	return cookies.get('afms_rm') === '1';
}

export function setFarm(cookies: Cookies, farmId: string): void {
	cookies.set(COOKIE.farm, farmId, { ...base(true), maxAge: THIRTY_DAYS });
}

export function clearSession(cookies: Cookies): void {
	for (const name of [COOKIE.access, COOKIE.refresh, 'afms_rm']) cookies.delete(name, { path: '/' });
	// Pilihan farm dipertahankan: membantu login berikutnya di perangkat yang sama.
}

export function hasSession(cookies: Cookies): boolean {
	return Boolean(cookies.get(COOKIE.access) || cookies.get(COOKIE.refresh));
}

/** Tujuan setelah login: hanya path internal (cegah open redirect). Bawaan /beranda: Beranda Denah untuk Farm Manager, peran lain diteruskan ke Dashboard. */
export function safeNext(next: string | null | undefined, fallback = '/beranda'): string {
	if (!next || !next.startsWith('/') || next.startsWith('//') || next.startsWith('/\\')) return fallback;
	if (next.startsWith('/login') || next.startsWith('/logout')) return fallback;
	return next;
}
