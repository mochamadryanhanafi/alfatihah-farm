// Akses baca-saja ke folder data contoh (`dummy-data/`) untuk menu Pengaturan → Data Contoh.
// Hanya berjalan di Node (adapter-node / dev). Di Cloudflare Workers tidak ada folder ini → `available: false`.
import type { RequestEvent } from '@sveltejs/kit';
import { ROOT_GROUP } from '#lib/pengaturan/dummy';
import { safeZipName, type ZipEntry } from './zip';

export interface DummyFolder {
	/** Nama folder tingkat atas (mis. `02-ternak`); `_root` = berkas di akar (README, _shared.json, validate.js). */
	name: string;
	files: number;
	bytes: number;
}

export interface DummyListing {
	available: boolean;
	folders: DummyFolder[];
	files: number;
	bytes: number;
}

export { ROOT_GROUP };
/** Pengaman: folder contoh bukan tempat berkas besar. */
const MAX_TOTAL_BYTES = 200 * 1024 * 1024;
const MAX_FILES = 20_000;

interface Found {
	rel: string;
	abs: string;
	size: number;
	mtime: Date;
}

export const NOT_AVAILABLE: DummyListing = { available: false, folders: [], files: 0, bytes: 0 };

/** Folder data contoh: env `AFMS_DUMMY_DATA_DIR`, bila tidak ada `<cwd>/../dummy-data` (dev) lalu `<cwd>/dummy-data`. */
export async function dummyDir(event: Pick<RequestEvent, 'platform'>): Promise<string | null> {
	const proc = (globalThis as { process?: { env?: Record<string, string | undefined>; cwd?: () => string } }).process;
	if (!proc?.cwd) return null;
	const fromEnv = event.platform?.env?.AFMS_DUMMY_DATA_DIR ?? proc.env?.AFMS_DUMMY_DATA_DIR;
	try {
		const { stat } = await import('node:fs/promises');
		const { resolve } = await import('node:path');
		const candidates = fromEnv ? [resolve(fromEnv)] : [resolve(proc.cwd(), '..', 'dummy-data'), resolve(proc.cwd(), 'dummy-data')];
		for (const c of candidates) {
			try {
				if ((await stat(c)).isDirectory()) return c;
			} catch {
				/* coba kandidat berikutnya */
			}
		}
	} catch {
		/* runtime tanpa node:fs (Workers) */
	}
	return null;
}

/** Semua berkas biasa (symlink dan entri khusus dilewati) di bawah `dir`, urut nama. */
async function walk(dir: string): Promise<Found[]> {
	const { readdir, stat } = await import('node:fs/promises');
	const { join } = await import('node:path');
	const out: Found[] = [];
	const visit = async (abs: string, rel: string): Promise<void> => {
		const items = await readdir(abs, { withFileTypes: true });
		items.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
		for (const it of items) {
			const a = join(abs, it.name);
			const r = rel ? `${rel}/${it.name}` : it.name;
			if (it.isDirectory()) await visit(a, r);
			else if (it.isFile()) {
				const s = await stat(a);
				out.push({ rel: r, abs: a, size: s.size, mtime: s.mtime });
				if (out.length > MAX_FILES) throw new Error('Terlalu banyak berkas di folder data contoh.');
			}
		}
	};
	await visit(dir, '');
	return out;
}

const groupOf = (rel: string) => (rel.includes('/') ? rel.slice(0, rel.indexOf('/')) : ROOT_GROUP);

export function summarize(found: readonly Pick<Found, 'rel' | 'size'>[]): DummyListing {
	const map = new Map<string, DummyFolder>();
	for (const f of found) {
		const g = groupOf(f.rel);
		const cur = map.get(g) ?? { name: g, files: 0, bytes: 0 };
		cur.files += 1;
		cur.bytes += f.size;
		map.set(g, cur);
	}
	// Folder domain dulu (urut nama), berkas akar terakhir.
	const folders = [...map.values()].sort((a, b) => (a.name === ROOT_GROUP ? 1 : b.name === ROOT_GROUP ? -1 : a.name.localeCompare(b.name)));
	return { available: found.length > 0, folders, files: found.length, bytes: found.reduce((n, f) => n + f.size, 0) };
}

export async function listDummy(event: Pick<RequestEvent, 'platform'>): Promise<DummyListing> {
	const dir = await dummyDir(event);
	if (!dir) return NOT_AVAILABLE;
	try {
		return summarize(await walk(dir));
	} catch {
		return NOT_AVAILABLE;
	}
}

/**
 * Isi arsip. `group` harus salah satu nama yang ada di daftar (daftar putih dari hasil `walk`, bukan dari input),
 * sehingga tidak ada lintas direktori. `null` = semua. Jalur di dalam ZIP diawali `dummy-data/`.
 */
export async function collectDummy(event: Pick<RequestEvent, 'platform'>, group: string | null): Promise<ZipEntry[] | null> {
	const dir = await dummyDir(event);
	if (!dir) return null;
	const { readFile } = await import('node:fs/promises');
	const found = await walk(dir);
	const chosen = group === null ? found : found.filter((f) => groupOf(f.rel) === group);
	if (chosen.length === 0) return null;
	if (chosen.reduce((n, f) => n + f.size, 0) > MAX_TOTAL_BYTES) throw new Error('Folder data contoh terlalu besar untuk diunduh.');
	const entries: ZipEntry[] = [];
	for (const f of chosen) entries.push({ name: safeZipName(`dummy-data/${f.rel}`), data: await readFile(f.abs), mtime: f.mtime });
	return entries;
}

export const UPLOAD_LIMITS = { maxEntries: 5000, maxEntryBytes: 10 * 1024 * 1024, maxTotalBytes: 100 * 1024 * 1024 };
export const MAX_UPLOAD_BYTES = 12 * 1024 * 1024;
const ALLOWED_EXT = new Set(['json', 'md', 'txt', 'js', 'csv']);

export class UploadError extends Error {}

/** Normalisasi & validasi nama entri: tanpa `..`, tanpa segmen berawalan titik, ekstensi daftar putih; awalan `dummy-data/` dibuang. */
export function normalizeUpload(entries: readonly ZipEntry[]): ZipEntry[] {
	const files = entries.filter((e) => !e.name.startsWith('__MACOSX/') && !e.name.split('/').pop()!.startsWith('._'));
	const strip = files.length > 0 && files.every((e) => e.name.replace(/\\/g, '/').startsWith('dummy-data/'));
	const seen = new Set<string>();
	const out: ZipEntry[] = [];
	for (const e of files) {
		let name: string;
		try {
			name = safeZipName(strip ? e.name.replace(/\\/g, '/').slice('dummy-data/'.length) : e.name);
		} catch {
			throw new UploadError(`Nama berkas tidak sah: ${e.name}`);
		}
		if (/^[A-Za-z]:/.test(name) || name.split('/').some((s) => s.startsWith('.'))) throw new UploadError(`Nama berkas tidak sah: ${e.name}`);
		const ext = name.includes('.') ? name.slice(name.lastIndexOf('.') + 1).toLowerCase() : '';
		if (!ALLOWED_EXT.has(ext)) throw new UploadError(`Jenis berkas tidak diizinkan (hanya .json .md .txt .js .csv): ${name}`);
		if (seen.has(name.toLowerCase())) throw new UploadError(`Nama berkas ganda: ${name}`);
		seen.add(name.toLowerCase());
		out.push({ name, data: e.data });
	}
	if (out.length === 0) throw new UploadError('ZIP tidak berisi berkas data contoh.');
	if (!out.some((e) => e.name.toLowerCase().endsWith('.json'))) throw new UploadError('ZIP tidak berisi berkas .json.');
	return out;
}

/**
 * Ganti SELURUH isi folder data contoh dengan `entries` (sudah tervalidasi lewat `normalizeUpload`).
 * Folder itu sendiri tidak dihapus (bisa berupa titik mount Docker). Mengembalikan jumlah berkas ditulis.
 */
export async function replaceDummy(event: Pick<RequestEvent, 'platform'>, entries: readonly ZipEntry[]): Promise<number> {
	const dir = await dummyDir(event);
	if (!dir) throw new UploadError('Folder data contoh tidak tersedia di server ini.');
	const { mkdir, readdir, rm, writeFile } = await import('node:fs/promises');
	const { dirname, join, resolve, sep } = await import('node:path');
	const root = resolve(dir);
	const targets = entries.map((e) => {
		const abs = resolve(join(root, e.name));
		if (!abs.startsWith(root + sep)) throw new UploadError(`Nama berkas tidak sah: ${e.name}`);
		return { abs, data: e.data };
	});
	try {
		for (const it of await readdir(root)) await rm(join(root, it), { recursive: true, force: true });
		for (const t of targets) {
			await mkdir(dirname(t.abs), { recursive: true });
			await writeFile(t.abs, t.data);
		}
	} catch (e) {
		const code = (e as { code?: string }).code;
		if (code === 'EACCES' || code === 'EPERM' || code === 'EROFS')
			throw new UploadError('Folder data contoh tidak dapat ditulis oleh server (hanya-baca atau izin folder salah).');
		throw e;
	}
	return targets.length;
}
