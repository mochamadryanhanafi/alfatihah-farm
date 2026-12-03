// Pembuat berkas ZIP minimal (tanpa dependensi): entri dikompres DEFLATE, CRC-32 dari node:zlib.
// Hanya untuk sisi server Node. Batas ZIP32 (4 GiB / 65.535 entri) dijaga: melebihinya melempar galat.
import { deflateRawSync } from 'node:zlib';

const TABLE = new Uint32Array(256).map((_, n) => {
	let c = n;
	for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
	return c >>> 0;
});

/** CRC-32 (IEEE) — sendiri agar tidak bergantung pada versi Node. */
export function crc32(data: Uint8Array): number {
	let c = 0xffffffff;
	for (let i = 0; i < data.length; i++) c = TABLE[(c ^ data[i]) & 0xff] ^ (c >>> 8);
	return (c ^ 0xffffffff) >>> 0;
}

export interface ZipEntry {
	/** Jalur di dalam arsip, pemisah `/`, tanpa awalan `/` atau `..`. */
	name: string;
	data: Uint8Array;
	/** Waktu ubah; bawaan sekarang. */
	mtime?: Date;
}

const LIMIT_ENTRIES = 0xffff;
const LIMIT_BYTES = 0xffffffff;

/** Waktu DOS: [jam, tanggal]. Tahun < 1980 dipaksa 1980. */
function dosTime(d: Date): { time: number; date: number } {
	const y = Math.max(d.getFullYear(), 1980);
	return {
		time: (d.getHours() << 11) | (d.getMinutes() << 5) | (d.getSeconds() >> 1),
		date: ((y - 1980) << 9) | ((d.getMonth() + 1) << 5) | d.getDate()
	};
}

export function safeZipName(name: string): string {
	const parts = name.replace(/\\/g, '/').split('/').filter((p) => p && p !== '.');
	if (parts.length === 0 || parts.includes('..')) throw new Error(`Nama entri ZIP tidak sah: ${name}`);
	return parts.join('/');
}

export function buildZip(entries: readonly ZipEntry[]): Uint8Array {
	if (entries.length > LIMIT_ENTRIES) throw new Error('Terlalu banyak berkas untuk satu ZIP.');
	const enc = new TextEncoder();
	const locals: Uint8Array[] = [];
	const central: Uint8Array[] = [];
	let offset = 0;

	for (const e of entries) {
		const name = enc.encode(safeZipName(e.name));
		const raw = e.data;
		const packed = deflateRawSync(raw);
		const useDeflate = packed.length < raw.length;
		const body = useDeflate ? packed : raw;
		const method = useDeflate ? 8 : 0;
		const crc = crc32(raw);
		const { time, date } = dosTime(e.mtime ?? new Date());
		if (offset + body.length > LIMIT_BYTES) throw new Error('Ukuran ZIP melebihi batas 4 GiB.');

		// Header lokal (30 byte) + nama. Bendera 0x0800 = nama UTF-8.
		const lh = new DataView(new ArrayBuffer(30));
		lh.setUint32(0, 0x04034b50, true);
		lh.setUint16(4, 20, true);
		lh.setUint16(6, 0x0800, true);
		lh.setUint16(8, method, true);
		lh.setUint16(10, time, true);
		lh.setUint16(12, date, true);
		lh.setUint32(14, crc, true);
		lh.setUint32(18, body.length, true);
		lh.setUint32(22, raw.length, true);
		lh.setUint16(26, name.length, true);
		lh.setUint16(28, 0, true);
		locals.push(new Uint8Array(lh.buffer), name, body);

		// Direktori pusat (46 byte) + nama.
		const ch = new DataView(new ArrayBuffer(46));
		ch.setUint32(0, 0x02014b50, true);
		ch.setUint16(4, 20, true);
		ch.setUint16(6, 20, true);
		ch.setUint16(8, 0x0800, true);
		ch.setUint16(10, method, true);
		ch.setUint16(12, time, true);
		ch.setUint16(14, date, true);
		ch.setUint32(16, crc, true);
		ch.setUint32(20, body.length, true);
		ch.setUint32(24, raw.length, true);
		ch.setUint16(28, name.length, true);
		ch.setUint32(42, offset, true);
		central.push(new Uint8Array(ch.buffer), name);

		offset += 30 + name.length + body.length;
	}

	const centralSize = central.reduce((n, c) => n + c.length, 0);
	if (offset + centralSize > LIMIT_BYTES) throw new Error('Ukuran ZIP melebihi batas 4 GiB.');
	const end = new DataView(new ArrayBuffer(22));
	end.setUint32(0, 0x06054b50, true);
	end.setUint16(8, entries.length, true);
	end.setUint16(10, entries.length, true);
	end.setUint32(12, centralSize, true);
	end.setUint32(16, offset, true);

	const parts = [...locals, ...central, new Uint8Array(end.buffer)];
	const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
	let pos = 0;
	for (const p of parts) {
		out.set(p, pos);
		pos += p.length;
	}
	return out;
}
