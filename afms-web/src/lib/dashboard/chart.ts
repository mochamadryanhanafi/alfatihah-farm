// Matematika grafik SVG (tanpa pustaka). Dipisah agar bisa diuji.

/** Batas atas sumbu "bulat": 1, 2, 2.5, 5, 10 × 10^n yang ≥ max. Max ≤ 0 → 1. */
export function niceMax(max: number): number {
	if (!(max > 0)) return 1;
	const exp = Math.floor(Math.log10(max));
	const base = 10 ** exp;
	for (const f of [1, 2, 2.5, 5, 10]) if (f * base >= max) return f * base;
	return 10 * base;
}

/** Posisi tick sumbu Y: 0..top dalam `count` bagian sama. */
export function ticks(top: number, count = 4): number[] {
	return Array.from({ length: count + 1 }, (_, i) => (top / count) * i);
}

/** Sudut donat: tiap irisan sebagai [mulai, akhir] dalam radian (mulai dari atas, searah jarum jam). Total 0 → []. */
export function donutArcs(values: number[]): [number, number][] {
	const total = values.reduce((a, b) => a + Math.max(b, 0), 0);
	if (total <= 0) return [];
	let acc = 0;
	return values.map((v) => {
		const start = (acc / total) * Math.PI * 2;
		acc += Math.max(v, 0);
		return [start, (acc / total) * Math.PI * 2] as [number, number];
	});
}

/** Path SVG busur donat (pusat cx,cy; radius luar r, dalam ri). Irisan penuh digambar dua separuh. */
export function arcPath(cx: number, cy: number, r: number, ri: number, [a0, a1]: [number, number]): string {
	const full = a1 - a0 >= Math.PI * 2 - 1e-6;
	const end = full ? a1 - 1e-4 : a1;
	const pt = (rad: number, rr: number) => [cx + rr * Math.sin(rad), cy - rr * Math.cos(rad)] as const;
	const [x0, y0] = pt(a0, r);
	const [x1, y1] = pt(end, r);
	const [x2, y2] = pt(end, ri);
	const [x3, y3] = pt(a0, ri);
	const large = end - a0 > Math.PI ? 1 : 0;
	return `M${x0},${y0} A${r},${r} 0 ${large} 1 ${x1},${y1} L${x2},${y2} A${ri},${ri} 0 ${large} 0 ${x3},${y3} Z`;
}

/** Ringkas angka rupiah untuk label sumbu: 136000000 → "136 jt", 1250000000 → "1,25 M". */
export function compactRupiah(n: number): string {
	const abs = Math.abs(n);
	const sign = n < 0 ? '-' : '';
	const f = (v: number) => String(Math.round(v * 100) / 100).replace('.', ',');
	if (abs >= 1e9) return `${sign}${f(abs / 1e9)} M`;
	if (abs >= 1e6) return `${sign}${f(abs / 1e6)} jt`;
	if (abs >= 1e3) return `${sign}${f(abs / 1e3)} rb`;
	return `${sign}${abs}`;
}
