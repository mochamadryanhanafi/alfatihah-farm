import type { Handle } from '@sveltejs/kit/hooks';
import { COOKIE } from '#lib/server/session';
import { THEME_COOKIE, applyThemeToHtml, parseTheme } from '#lib/theme';

export const handle: Handle = async ({ event, resolve }) => {
	event.locals.farmId = event.cookies.get(COOKIE.farm);

	const theme = parseTheme(event.cookies.get(THEME_COOKIE));
	event.locals.theme = theme;

	// Tema dari cookie langsung ke <html data-theme> (tanpa kedip putih di tema gelap).
	let response = await resolve(event, { transformPageChunk: ({ html }) => applyThemeToHtml(html, theme) });

	// Header keamanan dasar. TODO(security): CSP ketat dengan nonce (kit.csp) setelah komponen UI stabil.
	const apply = (r: Response) => {
		r.headers.set('X-Content-Type-Options', 'nosniff');
		r.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
		r.headers.set('X-Frame-Options', 'DENY');
		r.headers.set('Permissions-Policy', 'camera=(self), microphone=(), geolocation=()');
		// Halaman berisi data pribadi/finansial: jangan disimpan cache bersama.
		if (!event.url.pathname.startsWith('/_app/') && !r.headers.has('Cache-Control')) {
			r.headers.set('Cache-Control', 'private, no-store');
		}
	};
	try {
		apply(response);
	} catch {
		// Di Workers, Response dari fetch/redirect bisa punya header immutable (TypeError) → salin lalu ulangi.
		response = new Response(response.body, response);
		apply(response);
	}
	return response;
};
