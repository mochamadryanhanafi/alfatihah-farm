import type { RequestEvent } from '@sveltejs/kit';

export interface ServerConfig {
	/** Alamat dasar API Go (tanpa garis miring akhir), mis. http://api:8080 */
	apiBase: string;
	/** Rahasia bersama dengan API (AFMS_EDGE_SECRET) agar IP klien dipercaya. */
	edgeSecret: string;
}

/**
 * Konfigurasi dibaca dari env Worker (`platform.env`: `vars` di wrangler.jsonc, rahasia dari
 * `wrangler secret` atau .dev.vars). Bila tidak ada platform (mis. dijalankan di Node), jatuh ke
 * `process.env`. Sengaja tidak memakai modul env SvelteKit: di SvelteKit 3 modul itu berganti bentuk
 * (`$app/env/private` + `src/env.ts`), sedangkan `platform.env` stabil untuk adapter Cloudflare.
 * Nilai ini tidak pernah dikirim ke browser.
 */
export function serverConfig(event: Pick<RequestEvent, 'platform'>): ServerConfig {
	const proc = (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env ?? {};
	const pe = event.platform?.env ?? {};
	const get = (k: string) => pe[k] ?? proc[k] ?? '';
	return {
		apiBase: get('AFMS_API_BASE_URL').replace(/\/+$/, ''),
		edgeSecret: get('AFMS_EDGE_SECRET')
	};
}
