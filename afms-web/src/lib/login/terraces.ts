/*
 * Pola "Terasering" untuk panel identitas halaman login (DESIGN.md §13.5) — dekoratif, tanpa gambar raster.
 *
 * Sapuan alur ladang di logo diperbanyak menjadi satu keluarga kurva: tiga kurva kunci (dekat, tengah, jauh)
 * diinterpolasi, lalu tiap teras dilukis dari yang terjauh sebagai bidang yang menutup semua yang lebih dekat.
 * Tiap teras = bibir terang (garis kontur) + tiga nada pijakan; teras lebar diberi satu baris tanam (titik-titik).
 *
 * Hasilnya deterministik (tanpa acak, tanpa waktu), jadi render server dan klien selalu sama.
 * Warna TIDAK ditentukan di sini: tiap lapis hanya membawa `kind`, yang diwarnai lewat token di halaman login.
 */

type Pt = [number, number];
/** [awal, k1, k2, tengah, k3, k4, akhir] = dua segmen Bézier kubik. */
type Curve = Pt[];

export type TerraceKind = 'tread-1' | 'tread-2' | 'tread-3' | 'row';
export type TerraceLayer = { kind: TerraceKind; d: string };

/** Sisi kotak gambar (viewBox persegi). Kotak berjangkar di sudut kanan-bawah panel; kurva boleh melampauinya. */
export const TERRACE_VIEWBOX = 1000;

// Kurva jauh sengaja lewat di bawah lalu di kanan blok sapaan (x ≤ 620 → y ≥ 430) supaya sapaan selalu
// berada di ruang tenang pada tata letak dua kolom.
const KEYS: [Curve, Curve, Curve] = [
	[[-120, 1300], [380, 1310], [740, 1240], [900, 1070], [970, 996], [1050, 950], [1180, 930]], // t = 0, sudut terang
	[[-120, 880], [160, 897], [430, 872], [620, 725], [755, 620], [900, 455], [1180, 345]], // t = 0,5
	[[-120, 478], [150, 494], [420, 482], [640, 402], [790, 347], [955, 150], [1180, -300]] // t = 1, tepi ruang sapaan
];
/** Tiap kurva diteruskan jauh ke kiri (untuk panel lebar-pendek) dengan lengkung landai, bukan garis lurus. */
const FAR_LEFT = -1600;
/** Turunnya ujung kiri-jauh terhadap garis singgung: memberi lembah landai supaya bacaan lereng tetap ada. */
const LEAD_DIP = 64;

/** Jumlah teras · pertumbuhan lebar menjauhi sudut terang · ayunan sempit–lebar berselang. */
const [COUNT, GROW, SWING] = [15, 1.1, 0.22];
/** Jumlah teras terlebar yang mendapat dua baris tanam (teras lebar lainnya satu baris). */
const DOUBLE_ROWS = 3;

/** Kurva pada posisi t (0 = sudut terang, 1 = terjauh): interpolasi kuadratik antar tiga kurva kunci. */
function curveAt(t: number): Curve {
	const [a, b, c] = [2 * (t - 0.5) * (t - 1), -4 * t * (t - 1), 2 * t * (t - 0.5)];
	return KEYS[0].map((_, i) => [0, 1].map((k) => Math.round(KEYS[0][i][k] * a + KEYS[1][i][k] * b + KEYS[2][i][k] * c)) as Pt);
}

/**
 * Garis terbuka sepanjang kurva, diawali segmen pembuka dari jauh di kiri. Segmen pembuka menyambung mulus
 * (garis singgungnya sama dengan awal kurva) dan melandai turun ke kiri sejauh LEAD_DIP.
 */
function line([p0, k1, ...rest]: Curve): string {
	const slope = (k1[1] - p0[1]) / (k1[0] - p0[0]);
	const onTangent = (x: number) => Math.round(p0[1] + slope * (x - p0[0]));
	const lead: Pt[] = [
		[FAR_LEFT, onTangent(FAR_LEFT) + LEAD_DIP],
		[FAR_LEFT + 560, onTangent(FAR_LEFT + 560) + LEAD_DIP],
		[p0[0] - 480, onTangent(p0[0] - 480)]
	];
	return `M${lead[0].join(' ')}C${[...lead.slice(1), p0].flat().join(' ')}C${[k1, ...rest.slice(0, 2)].flat().join(' ')}C${rest.slice(2).flat().join(' ')}`;
}

/** Bidang tertutup "semua yang lebih dekat ke sudut terang": kurva + penutup lewat luar kanvas. */
function field(c: Curve): string {
	return `${line(c)}H3000V3000H${FAR_LEFT}Z`;
}

function buildLayers(): TerraceLayer[] {
	// Lebar teras: makin lebar menjauhi sudut terang, berselang sempit–lebar.
	const widths = Array.from({ length: COUNT }, (_, i) => GROW ** i * (i % 2 ? 1 + SWING : 1 - SWING));
	const total = widths.reduce((sum, w) => sum + w, 0);
	const out: TerraceLayer[] = [];
	let far = 1;
	for (let i = COUNT - 1; i >= 0; i--) {
		const w = widths[i] / total;
		out.push({ kind: 'tread-3', d: field(curveAt(far)) });
		out.push({ kind: 'tread-2', d: field(curveAt(far - 0.22 * w)) });
		out.push({ kind: 'tread-1', d: field(curveAt(far - 0.5 * w)) });
		// Baris tanam hanya di teras lebar (indeks ganjil); tiga teras terlebar mendapat dua baris.
		if (i % 2) {
			const rows = i >= COUNT - 2 * DOUBLE_ROWS ? [0.66, 0.84] : [0.75];
			for (const at of rows) out.push({ kind: 'row', d: line(curveAt(far - at * w)) });
		}
		far -= w;
	}
	return out;
}

/** Lapis pola berurutan dari yang terjauh (dilukis lebih dulu) ke yang terdekat. */
export const TERRACE_LAYERS: readonly TerraceLayer[] = buildLayers();
