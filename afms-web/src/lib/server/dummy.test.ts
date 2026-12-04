import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { inflateRawSync } from 'node:zlib';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { collectDummy, listDummy, summarize } from './dummy';
import { buildZip, crc32, safeZipName } from './zip';

/** Pembaca ZIP minimal untuk menguji keluaran: baca direktori pusat, kembalikan nama → isi. */
function readZip(z: Uint8Array): Record<string, string> {
	const v = new DataView(z.buffer, z.byteOffset, z.byteLength);
	let end = z.length - 22;
	while (end >= 0 && v.getUint32(end, true) !== 0x06054b50) end--;
	expect(end).toBeGreaterThanOrEqual(0);
	const count = v.getUint16(end + 10, true);
	let p = v.getUint32(end + 16, true);
	const out: Record<string, string> = {};
	for (let i = 0; i < count; i++) {
		expect(v.getUint32(p, true)).toBe(0x02014b50);
		const method = v.getUint16(p + 10, true);
		const csize = v.getUint32(p + 20, true);
		const nlen = v.getUint16(p + 28, true);
		const lho = v.getUint32(p + 42, true);
		const name = new TextDecoder().decode(z.subarray(p + 46, p + 46 + nlen));
		const lnlen = v.getUint16(lho + 26, true);
		const data = z.subarray(lho + 30 + lnlen, lho + 30 + lnlen + csize);
		out[name] = new TextDecoder().decode(method === 8 ? inflateRawSync(data) : data);
		p += 46 + nlen;
	}
	return out;
}

describe('zip', () => {
	it('crc32 sesuai nilai baku', () => {
		expect(crc32(new TextEncoder().encode('123456789'))).toBe(0xcbf43926);
		expect(crc32(new Uint8Array(0))).toBe(0);
	});
	it('bulat-pulang: isi, nama UTF-8, berkas kosong, data tak termampatkan', () => {
		const e = new TextEncoder();
		const z = buildZip([
			{ name: 'a/b.json', data: e.encode('{"x":' + '1,'.repeat(500) + '2}') },
			{ name: 'kosong.txt', data: new Uint8Array(0) },
			{ name: 'ü-é.txt', data: e.encode('k') }
		]);
		const r = readZip(z);
		expect(Object.keys(r)).toEqual(['a/b.json', 'kosong.txt', 'ü-é.txt']);
		expect(r['a/b.json'].startsWith('{"x":1,1,')).toBe(true);
		expect(r['kosong.txt']).toBe('');
		expect(r['ü-é.txt']).toBe('k');
	});
	it('menolak nama berbahaya', () => {
		expect(() => safeZipName('../x')).toThrow();
		expect(() => safeZipName('a/../../x')).toThrow();
		expect(safeZipName(String.raw`/a//b\c`)).toBe('a/b/c');
	});
});

describe('data contoh', () => {
	let dir = '';
	const ev = () => ({ platform: { env: { AFMS_DUMMY_DATA_DIR: dir } } }) as never;
	beforeAll(() => {
		dir = mkdtempSync(join(tmpdir(), 'afms-dummy-'));
		mkdirSync(join(dir, '02-ternak'));
		mkdirSync(join(dir, '01-inti'));
		writeFileSync(join(dir, '02-ternak', 'a.json'), '{"a":1}');
		writeFileSync(join(dir, '02-ternak', 'b.json'), '{"b":2}');
		writeFileSync(join(dir, '01-inti', 'c.json'), '{"c":3}');
		writeFileSync(join(dir, 'README.md'), '# r');
	});
	afterAll(() => rmSync(dir, { recursive: true, force: true }));

	it('daftar: folder domain urut nama, berkas akar terakhir', async () => {
		const l = await listDummy(ev());
		expect(l.available).toBe(true);
		expect(l.folders.map((f) => f.name)).toEqual(['01-inti', '02-ternak', '_root']);
		expect(l.files).toBe(4);
		expect(l.folders[1]).toMatchObject({ files: 2, bytes: 14 });
	});
	it('semua / per folder; jalur diawali dummy-data/', async () => {
		const all = readZip(buildZip((await collectDummy(ev(), null))!));
		expect(Object.keys(all).sort()).toEqual(['dummy-data/01-inti/c.json', 'dummy-data/02-ternak/a.json', 'dummy-data/02-ternak/b.json', 'dummy-data/README.md']);
		const one = readZip(buildZip((await collectDummy(ev(), '02-ternak'))!));
		expect(Object.keys(one)).toHaveLength(2);
		const root = readZip(buildZip((await collectDummy(ev(), '_root'))!));
		expect(root['dummy-data/README.md']).toBe('# r');
	});
	it('folder tak dikenal / tak ada → tidak tersedia', async () => {
		expect(await collectDummy(ev(), '../etc')).toBeNull();
		expect(await collectDummy(ev(), 'tidak-ada')).toBeNull();
		const none = { platform: { env: { AFMS_DUMMY_DATA_DIR: join(dir, 'tidak-ada') } } } as never;
		expect((await listDummy(none)).available).toBe(false);
	});
	it('summarize kosong → tidak tersedia', () => expect(summarize([]).available).toBe(false));
});

import { readFileSync } from 'node:fs';
import { normalizeUpload, replaceDummy, UPLOAD_LIMITS, UploadError } from './dummy';
import { readZip as parseZip, ZipError } from './zip';

describe('unggah ZIP', () => {
	const enc = new TextEncoder();
	const L = UPLOAD_LIMITS;

	it('readZip bulat-pulang dengan buildZip', () => {
		const z = buildZip([{ name: 'dummy-data/a.json', data: enc.encode('{"k":"' + 'x'.repeat(2000) + '"}') }, { name: 'dummy-data/b.md', data: enc.encode('hai') }]);
		const r = parseZip(z, L);
		expect(r.map((e) => e.name)).toEqual(['dummy-data/a.json', 'dummy-data/b.md']);
		expect(new TextDecoder().decode(r[1].data)).toBe('hai');
	});
	it('menolak: bukan ZIP, terlalu banyak entri, terlalu besar, CRC rusak', () => {
		expect(() => parseZip(enc.encode('bukan zip sama sekali, hanya teks biasa'), L)).toThrow(ZipError);
		const z = buildZip([{ name: 'a.json', data: enc.encode('{}') }, { name: 'b.json', data: enc.encode('{}') }]);
		expect(() => parseZip(z, { ...L, maxEntries: 1 })).toThrow(/banyak/);
		const big = buildZip([{ name: 'a.json', data: new Uint8Array(5000) }]);
		expect(() => parseZip(big, { ...L, maxEntryBytes: 1000 })).toThrow(/besar/);
		expect(() => parseZip(big, { ...L, maxTotalBytes: 1000 })).toThrow(/besar/);
		// ubah satu byte isi (data tak termampatkan → metode simpan) → CRC tidak cocok
		const raw = buildZip([{ name: 'a.json', data: enc.encode('{"a":1}') }]);
		raw[30 + 'a.json'.length + 2] ^= 0xff;
		expect(() => parseZip(raw, L)).toThrow(/CRC/);
	});
	it('zip-bomb: ukuran dideklarasikan kecil tetapi isi besar → ditolak', () => {
		const z = buildZip([{ name: 'a.json', data: new Uint8Array(200000) }]);
		const v = new DataView(z.buffer, z.byteOffset, z.byteLength);
		// kecilkan ukuran asli di header lokal & direktori pusat
		v.setUint32(22, 10, true);
		let end = z.length - 22;
		while (v.getUint32(end, true) !== 0x06054b50) end--;
		v.setUint32(v.getUint32(end + 16, true) + 24, 10, true);
		expect(() => parseZip(z, L)).toThrow(ZipError);
	});
	it('normalizeUpload: buang awalan, tolak jalur & jenis berbahaya, ganda, tanpa json', () => {
		const e = (name: string) => ({ name, data: enc.encode('{}') });
		expect(normalizeUpload([e('dummy-data/01/a.json'), e('dummy-data/README.md')]).map((x) => x.name)).toEqual(['01/a.json', 'README.md']);
		expect(normalizeUpload([e('01/a.json'), e('__MACOSX/01/._a.json')]).map((x) => x.name)).toEqual(['01/a.json']);
		for (const bad of ['../x.json', 'a/../../x.json', 'C:/x.json', '.git/x.json', 'a/.env.json', 'run.sh', 'a.exe', 'noext'])
			expect(() => normalizeUpload([e('ok.json'), e(bad)])).toThrow(UploadError);
		// jalur absolut dinormalkan jadi relatif (tetap di dalam folder)
		expect(normalizeUpload([e('/etc/x.json')]).map((x) => x.name)).toEqual(['etc/x.json']);
		expect(() => normalizeUpload([e('A.json'), e('a.JSON')])).toThrow(/ganda/);
		expect(() => normalizeUpload([e('r.md')])).toThrow(/json/);
		// CSV (mis. PENJUALAN HEWAN ... .csv di akar) diizinkan agar ZIP hasil ekspor bisa diunggah ulang.
		expect(normalizeUpload([e('dummy-data/a.json'), e('dummy-data/PENJUALAN HEWAN - Sumber Data.csv')]).map((x) => x.name)).toEqual(['a.json', 'PENJUALAN HEWAN - Sumber Data.csv']);
		expect(() => normalizeUpload([])).toThrow(UploadError);
	});
	it('replaceDummy: mengganti seluruh isi, folder induk tetap ada', async () => {
		const d = mkdtempSync(join(tmpdir(), 'afms-up-'));
		try {
			mkdirSync(join(d, 'lama'));
			writeFileSync(join(d, 'lama', 'x.json'), '{}');
			writeFileSync(join(d, 'sisa.json'), '{}');
			const ev = { platform: { env: { AFMS_DUMMY_DATA_DIR: d } } } as never;
			const n = await replaceDummy(ev, normalizeUpload([{ name: 'dummy-data/02/baru.json', data: enc.encode('{"ok":true}') }, { name: 'dummy-data/README.md', data: enc.encode('r') }]));
			expect(n).toBe(2);
			expect(readFileSync(join(d, '02', 'baru.json'), 'utf8')).toBe('{"ok":true}');
			const l = await listDummy(ev);
			expect(l.folders.map((f) => f.name)).toEqual(['02', '_root']);
		} finally {
			rmSync(d, { recursive: true, force: true });
		}
	});
});
