import { describe, expect, it } from 'vitest';
import { TERRACE_LAYERS, TERRACE_VIEWBOX } from './terraces';

const count = (kind: string) => TERRACE_LAYERS.filter((l) => l.kind === kind).length;

describe('pola terasering halaman login', () => {
	it('15 teras: tiga nada pijakan per teras + baris tanam di teras lebar (dua baris di tiga terlebar)', () => {
		expect(count('tread-3')).toBe(15);
		expect(count('tread-2')).toBe(15);
		expect(count('tread-1')).toBe(15);
		// 7 teras lebar (indeks ganjil) → 4 × satu baris + 3 × dua baris.
		expect(count('row')).toBe(10);
		expect(TERRACE_LAYERS).toHaveLength(55);
	});

	it('tiap teras dilukis berurutan: bibir (tread-3) → tread-2 → tread-1', () => {
		const treads = TERRACE_LAYERS.filter((l) => l.kind !== 'row').map((l) => l.kind);
		for (let i = 0; i < treads.length; i += 3) {
			expect(treads.slice(i, i + 3)).toEqual(['tread-3', 'tread-2', 'tread-1']);
		}
	});

	it('path valid: hanya bilangan bulat, bidang tertutup, baris tanam terbuka', () => {
		for (const layer of TERRACE_LAYERS) {
			// segmen pembuka (kiri-jauh) + dua segmen Bézier kurva
			expect(layer.d).toMatch(/^M-1600 -?\d+C[-\d ]+C[-\d ]+C[-\d ]+/);
			expect(layer.d).not.toMatch(/NaN|undefined|Infinity|\./);
			expect(layer.d.endsWith('H3000V3000H-1600Z')).toBe(layer.kind !== 'row');
		}
	});

	it('deterministik dan tanpa lapis kembar', () => {
		const paths = TERRACE_LAYERS.map((l) => l.d);
		expect(new Set(paths).size).toBe(paths.length);
	});

	it('segmen pembuka menyambung mulus: titik kendali terakhirnya segaris dengan awal kurva', () => {
		for (const layer of TERRACE_LAYERS) {
			const n = layer.d.match(/-?\d+/g)!.map(Number);
			// M x y C c1x c1y c2x c2y p0x p0y C k1x k1y …
			const [c2, p0, k1] = [n.slice(4, 6), n.slice(6, 8), n.slice(8, 10)];
			const cross = (p0[0] - c2[0]) * (k1[1] - p0[1]) - (p0[1] - c2[1]) * (k1[0] - p0[0]);
			// toleransi pembulatan ke bilangan bulat (lengan ± 480 dan ± 270–500 satuan)
			expect(Math.abs(cross)).toBeLessThanOrEqual(520);
			expect(c2[0]).toBeLessThan(p0[0]);
			expect(p0[0]).toBeLessThan(k1[0]);
		}
	});

	it('kurva terjauh (dilukis pertama) tetap kurva kunci t = 1: "lutut" (640, 402) dipakai tata letak pita', () => {
		// Halaman login menjangkarkan pola ke blok sapaan lewat titik (640, 402) kurva ini (0.64 dan 0.402 × lebar).
		expect(TERRACE_LAYERS[0].kind).toBe('tread-3');
		expect(TERRACE_LAYERS[0].d).toContain('-120 478C150 494 420 482 640 402C790 347 955 150 1180 -300');
		expect(TERRACE_VIEWBOX).toBe(1000);
	});
});
