import { error } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { collectDummy, listDummy } from '#lib/server/dummy';
import { requireFarmPermission } from '#lib/server/permission';
import { buildZip } from '#lib/server/zip';

// GET /settings/dummy-data/download[?folder=<nama>] — ZIP folder data contoh. Butuh sesi + izin `system.view` di farm aktif
// (izin diperiksa ulang di sini karena rute +server tidak melewati layout). `folder` hanya diterima bila ada di daftar.
export const GET: RequestHandler = async (event) => {
	await requireFarmPermission(event, 'system.view');

	const wanted = event.url.searchParams.get('folder');
	const listing = await listDummy(event);
	if (!listing.available) error(404, 'Folder data contoh tidak tersedia di server ini.', { code: 'not_found' });
	if (wanted !== null && !listing.folders.some((f) => f.name === wanted)) error(404, 'Folder tidak ditemukan.', { code: 'not_found' });

	const entries = await collectDummy(event, wanted);
	if (!entries) error(404, 'Folder data contoh tidak tersedia di server ini.', { code: 'not_found' });
	const zip = buildZip(entries);
	const stamp = new Date().toISOString().slice(0, 10);
	const file = wanted ? `afms-dummy-data-${wanted.replace(/[^A-Za-z0-9_-]/g, '_')}-${stamp}.zip` : `afms-dummy-data-${stamp}.zip`;
	return new Response(zip as BodyInit, {
		headers: {
			'content-type': 'application/zip',
			'content-length': String(zip.length),
			'content-disposition': `attachment; filename="${file}"`,
			'cache-control': 'no-store',
			'x-content-type-options': 'nosniff'
		}
	});
};
