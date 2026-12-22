// Tipe global SvelteKit untuk AFMS Web.
declare global {
	namespace App {
		interface Error {
			message: string;
			/** Kode galat API (mis. forbidden), bila ada. */
			code?: string;
		}
		interface Locals {
			/** Farm aktif dari cookie (belum tentu valid; divalidasi di layout (app)). */
			farmId: string | undefined;
			/** Tema tampilan dari cookie (lib/theme.ts). */
			theme: import('./lib/theme').Theme;
		}
		interface Platform {
			env?: Record<string, string | undefined>;
		}
	}
}

export {};
