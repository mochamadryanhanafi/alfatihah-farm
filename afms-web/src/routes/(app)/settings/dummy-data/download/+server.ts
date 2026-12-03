import { error } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { can } from '#lib/auth/can';
import { FORBIDDEN_MESSAGE } from '#lib/pengaturan/guard.server';
import { api } from '#lib/server/api';
import { collectDummy, listDummy } from '#lib/server/dummy';
import { hasSession } from '#lib/server/session';
import { buildZip } from '#lib/server/zip';
import type { Me } from '#lib/types';

// GET /settings/dummy-data/download[?folder=<nama>] — ZIP folder data contoh. Butuh sesi + izin `system.view` di farm aktif
// (izin diperiksa ulang di sini karena rute +server tidak melewati layout). `folder` hanya diterima bila ada di daftar.
export const GET: RequestHandler = async (event) => {
	if (!hasSession(event.cookies)) error(401, 'Sesi berakhir. Masuk kembali.', { code: 'unauthenticated' });
	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	const farm = me.data.farms.find((f) => f.id === event.locals.farmId) ?? me.data.farms[0];
	if (!farm || !can(farm.permissions, 'system.view')) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });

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
