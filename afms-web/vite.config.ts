import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

// Produksi = Cloudflare Workers. Pengembangan di Docker memakai adapter Node (AFMS_ADAPTER=node):
// `vite dev` dengan adapter Cloudflare menjalankan workerd, yang butuh sertifikat CA sistem dan
// SQLite (state di .wrangler/) — gagal di bind mount Docker Desktop. Konfigurasi server dibaca
// dari platform.env atau process.env (lib/server/config.ts), jadi kedua mode berperilaku sama.
const useNode = process.env.AFMS_ADAPTER === 'node';
const adapter = useNode
	? (await import('@sveltejs/adapter-node')).default()
	: (await import('@sveltejs/adapter-cloudflare')).default();

export default defineConfig({
	plugins: [sveltekit({ adapter })],
	test: {
		include: ['src/**/*.test.ts'],
		passWithNoTests: true
	}
});
