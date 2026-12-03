import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// Skrip pengganti crypto.randomUUID di app.html (konteks tidak aman: http://IP).
const html = readFileSync(new URL('./app.html', import.meta.url), 'utf8');
const script = /<script>([\s\S]*?)<\/script>/.exec(html)?.[1] ?? '';
const run = (fake: Record<string, unknown>) => new Function('crypto', script)(fake);

describe('polyfill crypto.randomUUID (app.html)', () => {
	it('ada skripnya', () => expect(script).toContain('randomUUID'));

	it('menyediakan UUID v4 sah dan unik bila randomUUID tidak ada', () => {
		const fake: { getRandomValues: (a: Uint8Array) => Uint8Array; randomUUID?: () => string } = {
			getRandomValues: (a) => {
				for (let i = 0; i < a.length; i++) a[i] = Math.floor(Math.random() * 256);
				return a;
			}
		};
		run(fake);
		expect(typeof fake.randomUUID).toBe('function');
		const seen = new Set<string>();
		for (let i = 0; i < 500; i++) {
			const id = fake.randomUUID!();
			expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
			seen.add(id);
		}
		expect(seen.size).toBe(500);
	});

	it('tidak menimpa randomUUID bawaan (HTTPS)', () => {
		const native = () => 'asli';
		const fake = { getRandomValues: (a: Uint8Array) => a, randomUUID: native };
		run(fake);
		expect(fake.randomUUID).toBe(native);
	});
});
