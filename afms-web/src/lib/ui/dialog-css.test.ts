import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

// Penjaga regresi: `display` pada <dialog> TERTUTUP menimpa aturan UA (`dialog:not([open]) { display: none }`),
// sehingga dialog konfirmasi tampil di halaman dan tombol submit-nya bisa ditekan tanpa langkah pratinjau
// (bug Buat Sales Order, Des 2026). Aturan `display` untuk dialog wajib memakai `dialog[open]`.

function svelteFiles(dir: string, out: string[] = []): string[] {
	for (const name of readdirSync(dir)) {
		const p = join(dir, name);
		if (statSync(p).isDirectory()) svelteFiles(p, out);
		else if (name.endsWith('.svelte')) out.push(p);
	}
	return out;
}

/** Selector yang mengenai elemen dialog tanpa `[open]` dan blok aturannya menyetel `display`. */
export function offendingDialogRules(css: string): string[] {
	const bad: string[] = [];
	for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
		const body = m[2];
		if (!/(^|;|\s)display\s*:/.test(body)) continue;
		for (const sel of m[1].split(',').map((s) => s.trim())) {
			const last = sel.split(/\s+|>|\+|~/).filter(Boolean).pop() ?? '';
			if (/^dialog(?![\w-])/.test(last) && !last.includes('[open]') && !last.includes('::')) bad.push(sel);
		}
	}
	return bad;
}

describe('CSS dialog', () => {
	it('mendeteksi pola salah', () => {
		expect(offendingDialogRules('dialog { padding: 20px; display: grid; }')).toEqual(['dialog']);
		expect(offendingDialogRules('dialog[open] { display: grid; }')).toEqual([]);
		expect(offendingDialogRules('dialog::backdrop { display: block; }')).toEqual([]);
		expect(offendingDialogRules('dialog h2 { display: flex; }')).toEqual([]);
	});

	it('tidak ada <dialog> tertutup yang dipaksa tampil', () => {
		const offenders: string[] = [];
		for (const f of svelteFiles(join(process.cwd(), 'src'))) {
			const styles = [...readFileSync(f, 'utf8').matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((s) => s[1]).join('\n');
			for (const sel of offendingDialogRules(styles)) offenders.push(`${f}: ${sel}`);
		}
		expect(offenders).toEqual([]);
	});
});
