import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { applyThemeToHtml, otherTheme, parseTheme, themeToggleLabel } from './theme';

// Penjaga kontras tema terang & gelap: baca tokens.css, hitung warna turunan (var() & color-mix in srgb),
// lalu periksa rasio kontras WCAG 2.x untuk pasangan teks/latar yang dipakai komponen.

type RGB = [number, number, number];
const css = readFileSync(join(process.cwd(), 'src/lib/tokens.css'), 'utf8');

function block(selector: RegExp): Record<string, string> {
	const m = css.match(selector);
	if (!m) throw new Error(`blok tidak ditemukan: ${selector}`);
	const out: Record<string, string> = {};
	for (const d of m[1].replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) out[d[1]] = d[2].trim();
	return out;
}
const light = block(/:root\s*\{([\s\S]*?)\n\}/);
const dark = { ...light, ...block(/:root\[data-theme='dark'\]\s*\{([\s\S]*?)\n\}/) };

function hex(h: string): RGB {
	const s = h.slice(1);
	const f = s.length === 3 ? s.split('').map((c) => c + c) : (s.match(/../g) as string[]);
	return [parseInt(f[0], 16), parseInt(f[1], 16), parseInt(f[2], 16)];
}

function evalColor(v: string, vars: Record<string, string>): RGB {
	v = v.trim();
	if (v.startsWith('#')) return hex(v);
	const ref = v.match(/^var\((--[\w-]+)\)$/);
	if (ref) return color(ref[1], vars);
	const mix = v.match(/^color-mix\(in srgb,\s*(.+?)\s+(\d+(?:\.\d+)?)%,\s*(.+?)(?:\s+(\d+(?:\.\d+)?)%)?\)$/);
	if (mix) {
		const p = Number(mix[2]) / 100;
		const a = evalColor(mix[1], vars);
		const b = evalColor(mix[3], vars);
		return a.map((c, i) => c * p + b[i] * (1 - p)) as RGB;
	}
	throw new Error(`warna tidak dapat dihitung: ${v}`);
}
const color = (name: string, vars: Record<string, string>): RGB => {
	const v = vars[name];
	if (!v) throw new Error(`token tidak ada: ${name}`);
	return evalColor(v, vars);
};

const lum = ([r, g, b]: RGB) => {
	const f = (c: number) => {
		const s = c / 255;
		return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
	};
	return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
};
function ratio(a: RGB, b: RGB): number {
	const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m);
	return (x + 0.05) / (y + 0.05);
}

const TEXT = 4.5; // teks biasa (AA)
const UI = 3; // garis kontrol, ikon, fokus, isi grafik (AA non-teks)

// [teks/depan, latar, minimum, keterangan]
const PAIRS: [string, string, number, string][] = [
	// Teks dasar
	...['--color-bg', '--color-surface', '--color-surface-muted', '--color-brand-tint', '--color-warm'].flatMap((bg) => [
		['--color-text', bg, TEXT, 'teks utama'] as [string, string, number, string],
		['--color-text-strong', bg, TEXT, 'teks tegas / judul kolom'] as [string, string, number, string],
		['--color-text-secondary', bg, TEXT, 'teks sekunder'] as [string, string, number, string]
	]),
	// Aksen / tautan
	['--color-brand-700', '--color-surface', TEXT, 'tautan'],
	['--color-brand-700', '--color-bg', TEXT, 'tautan di latar halaman'],
	['--color-brand-700', '--color-brand-tint', TEXT, 'tautan di kepala tabel / kartu utama'],
	['--color-brand-700', '--color-brand-100', TEXT, 'chip / menu aktif'],
	['--color-text', '--color-brand-100', TEXT, 'teks di latar brand lembut'],
	// Teks putih di latar pekat
	['--color-on-brand', '--color-brand-600', TEXT, 'tombol utama'],
	['--color-on-brand', '--color-brand-deep', TEXT, 'tombol utama (hover)'],
	['--color-on-brand', '--color-danger-solid', TEXT, 'tombol bahaya / lencana'],
	// Status: teks di latar status sendiri, dan di permukaan
	...(['danger', 'warning', 'success', 'info'] as const).flatMap((s) => [
		[`--color-${s}`, `--color-${s}-bg`, TEXT, `banner/lencana ${s}`] as [string, string, number, string],
		[`--color-${s}`, '--color-surface', TEXT, `teks ${s} di kartu`] as [string, string, number, string],
		[`--color-${s}-border`, `--color-${s}-bg`, 1.15, `garis ${s} terlihat (hiasan; arti dibawa warna teks)`] as [string, string, number, string]
	]),
	// Non-teks
	['--color-input-border', '--color-surface', UI, 'garis kotak isian'],
	['--color-input-border', '--color-bg', UI, 'garis kotak isian di latar halaman'],
	['--color-brand-600', '--color-surface', UI, 'garis fokus / batang grafik merek'],
	['--chart-2', '--color-surface', UI, 'grafik 2'],
	['--chart-3', '--color-surface', UI, 'grafik 3'],
	['--chart-4', '--color-surface', UI, 'grafik 4'],
	['--chart-5', '--color-surface', UI, 'grafik 5'],
	['--color-border', '--color-surface', 1.2, 'garis pemisah terlihat'],
	['--color-surface', '--color-bg', 1.05, 'kartu terbedakan dari latar']
];

describe.each([
	['terang', light],
	['gelap', dark]
])('kontras tema %s', (_name, vars) => {
	it.each(PAIRS)('%s di atas %s ≥ %s (%s)', (fg, bg, min) => {
		const r = ratio(color(fg, vars), color(bg, vars));
		expect(Number(r.toFixed(2)), `${fg} / ${bg} = ${r.toFixed(2)}`).toBeGreaterThanOrEqual(min);
	});
});

describe('tema gelap', () => {
	it('panel login & latar pekat tidak ikut tema', () => {
		for (const t of ['--color-brand-600', '--color-brand-deep', '--color-danger-solid', '--color-on-brand', '--color-ink-fixed', '--color-warm-fixed']) {
			expect(dark[t], t).toBe(light[t]);
		}
	});
	it('setiap token dasar yang diganti juga ada di tema terang', () => {
		for (const k of Object.keys(block(/:root\[data-theme='dark'\]\s*\{([\s\S]*?)\n\}/))) expect(light[k], k).toBeDefined();
	});
});

describe('pilihan tema', () => {
	it('cookie → tema', () => {
		expect(parseTheme('dark')).toBe('dark');
		expect(parseTheme('light')).toBe('light');
		expect(parseTheme(undefined)).toBe('light');
		expect(parseTheme('"><script>')).toBe('light');
	});
	it('tombol & html', () => {
		expect(otherTheme('light')).toBe('dark');
		expect(themeToggleLabel('light')).toBe('Ganti ke tema gelap');
		expect(applyThemeToHtml('<html data-theme="%afms.theme%">', 'dark')).toBe('<html data-theme="dark">');
	});
});
