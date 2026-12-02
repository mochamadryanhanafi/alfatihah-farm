// Pemilih bertingkat untuk formulir Kandang (Catat Pemberian, Buat Mutasi, Serah Terima): blok per kandang dan kandidat ternak.
// Hanya meneruskan GET ke API dengan parameter berdaftar putih; izin tetap ditegakkan API (farm.view / transfer.manage).
import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { api } from '#lib/server/api';
import { pickQuery } from '#lib/server/list';

export const GET: RequestHandler = async (event) => {
	const { url } = event;
	const kind = url.searchParams.get('kind');
	let path: string;
	let query: Record<string, string>;
	if (kind === 'blocks') {
		path = '/v1/lookups/blocks';
		query = { limit: '100', ...pickQuery(url, ['pen_id', 'with_occupancy', 'exclude_block_id', 'q']) };
	} else if (kind === 'candidates') {
		path = '/v1/transfers/candidates';
		query = { limit: '100', ...pickQuery(url, ['type', 'source_pen_id', 'source_block_id', 'scope', 'q', 'cursor']) };
	} else {
		return json({ ok: false, message: 'Jenis pemilih tidak dikenal.' }, { status: 400 });
	}
	const r = await api<unknown[]>(event, path, { query });
	if (!r.ok) return json({ ok: false, message: r.error.message }, { status: r.error.status >= 400 && r.error.status <= 599 ? r.error.status : 503 });
	return json({ ok: true, data: r.data, page: r.page ?? {}, summary: r.summary ?? null });
};
