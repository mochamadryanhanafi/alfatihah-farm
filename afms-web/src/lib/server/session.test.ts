import { describe, expect, it } from 'vitest';
import { hasSession, rememberChosen, safeNext, setTokens } from './session';
import type { Cookies } from '@sveltejs/kit';

/** Cookies palsu: hanya rekam set/get/delete (cukup utk menguji setTokens; bukan tiruan penuh SvelteKit). */
function fakeCookies(): Cookies & { calls: Record<string, { value: string; opts: { maxAge?: number } }> } {
	const store: Record<string, { value: string; opts: { maxAge?: number } }> = {};
	return {
		calls: store,
		set: (name: string, value: string, opts: { maxAge?: number } = {}) => {
			store[name] = { value, opts };
		},
		get: (name: string) => store[name]?.value,
		delete: (name: string) => {
			delete store[name];
		}
	} as unknown as Cookies & { calls: typeof store };
}

const TOKENS = { access_token: 'a', refresh_token: 'r', expires_in: 900, token_type: 'Bearer', refresh_expires_at: '2026-12-14T00:00:00Z' };

describe('setTokens — sesi selalu bertahan melewati penutupan browser (2026-12-07)', () => {
	it('tanpa "Ingat saya": refresh token tetap bertahan 7 hari (bukan cookie sesi)', () => {
		const c = fakeCookies();
		setTokens(c, TOKENS, false);
		expect(c.calls.afms_rt.opts.maxAge).toBe(7 * 24 * 60 * 60);
		expect(rememberChosen(c)).toBe(false);
	});
	it('dengan "Ingat saya": refresh token bertahan 30 hari', () => {
		const c = fakeCookies();
		setTokens(c, TOKENS, true);
		expect(c.calls.afms_rt.opts.maxAge).toBe(30 * 24 * 60 * 60);
		expect(rememberChosen(c)).toBe(true);
	});
	it('hasSession benar setelah setTokens', () => {
		const c = fakeCookies();
		setTokens(c, TOKENS, false);
		expect(hasSession(c)).toBe(true);
	});
});

describe('safeNext', () => {
	it('menerima path internal', () => expect(safeNext('/invoices?status=overdue')).toBe('/invoices?status=overdue'));
	it('menolak URL luar & protocol-relative', () => {
		expect(safeNext('https://evil.example')).toBe('/dashboard');
		expect(safeNext('//evil.example')).toBe('/dashboard');
		expect(safeNext('/\\evil.example')).toBe('/dashboard');
	});
	it('menolak kosong dan loop login/logout', () => {
		expect(safeNext(null)).toBe('/dashboard');
		expect(safeNext('/login')).toBe('/dashboard');
		expect(safeNext('/logout')).toBe('/dashboard');
	});
});
