// Format data selaras docs/spec/DESIGN.md §4 / util/Format.kt (Android).
// Uang = rupiah bulat, bobot = gram bulat, zona Asia/Jakarta.

const BULAN = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agt', 'Sep', 'Okt', 'Nov', 'Des'];

function groupThousands(n: number): string {
	return Math.abs(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

/** 3850000 → "Rp 3.850.000"; negatif → "-Rp 1.000". */
export function rupiah(amount: number): string {
	if (!Number.isSafeInteger(amount)) throw new RangeError('rupiah: nilai harus bilangan bulat aman');
	return `${amount < 0 ? '-' : ''}Rp ${groupThousands(amount)}`;
}

/** 38500 gram → "38,5 kg"; 38000 → "38 kg"; 12118400 → "12.118,4 kg". Satu desimal paling banyak. */
export function weight(grams: number): string {
	if (!Number.isSafeInteger(grams)) throw new RangeError('weight: nilai harus bilangan bulat aman');
	const tenths = Math.round(Math.abs(grams) / 100);
	const whole = groupThousands(Math.floor(tenths / 10));
	const dec = tenths % 10;
	return `${grams < 0 && tenths > 0 ? '-' : ''}${whole}${dec ? `,${dec}` : ''} kg`;
}

function jakartaParts(iso: string): { y: number; m: number; d: number; hh: string; mm: string } {
	const parts = new Intl.DateTimeFormat('en-GB', {
		timeZone: 'Asia/Jakarta',
		year: 'numeric',
		month: 'numeric',
		day: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
		hourCycle: 'h23'
	}).formatToParts(new Date(iso));
	const get = (t: string) => parts.find((p) => p.type === t)?.value ?? '';
	return { y: +get('year'), m: +get('month'), d: +get('day'), hh: get('hour'), mm: get('minute') };
}

/** "2026-11-13" atau ISO → "13 Nov 2026" (tanggal kalender; Agustus = "Agt"). */
export function date(value: string): string {
	if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
		const [y, m, d] = value.split('-').map(Number);
		return `${d} ${BULAN[m - 1]} ${y}`;
	}
	const p = jakartaParts(value);
	return `${p.d} ${BULAN[p.m - 1]} ${p.y}`;
}

/** ISO → "13 Nov 2026 10.42" (Asia/Jakarta). */
export function dateTime(iso: string): string {
	const p = jakartaParts(iso);
	return `${p.d} ${BULAN[p.m - 1]} ${p.y} ${p.hh}.${p.mm}`;
}

/** 48.6 → "48,6%"; 27 → "27%". Satu desimal paling banyak. */
export function percent(value: number): string {
	const v = Math.round(value * 10) / 10;
	return `${String(v).replace('.', ',')}%`;
}

/** Label sumbu waktu dari bucket API: "2026-11" → "Nov 2026"; "2026-11-03" → "3 Nov". */
export function bucketLabel(bucket: string): string {
	if (/^\d{4}-\d{2}$/.test(bucket)) {
		const [y, m] = bucket.split('-').map(Number);
		return `${BULAN[m - 1]} ${y}`;
	}
	const [, m, d] = bucket.split('-').map(Number);
	return `${d} ${BULAN[m - 1]}`;
}
