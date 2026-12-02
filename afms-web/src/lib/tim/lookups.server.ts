// Pilihan formulir Tim Kandang (GET /v1/lookups/{name}, kontrak 06 §5.11). Hanya server; galat lookup tidak
// menggagalkan halaman — daftar kosong + pesan di formulir.
import type { RequestEvent } from '@sveltejs/kit';
import { api } from '#lib/server/api';

type Ev = Pick<RequestEvent, 'cookies' | 'platform' | 'getClientAddress' | 'locals' | 'fetch'>;

export interface LookupItem {
	id: string;
	label: string;
	sublabel?: string | null;
	disabled?: boolean;
}

export interface BlockItem extends LookupItem {
	pen_id: string;
}

async function lookup(event: Ev, name: string, query: Record<string, string> = {}): Promise<{ items: LookupItem[]; failed: boolean }> {
	const r = await api<LookupItem[]>(event, `/v1/lookups/${name}`, { query: { limit: 100, ...query } });
	return r.ok ? { items: r.data, failed: false } : { items: [], failed: true };
}

/** Jabatan + kandang + blok per kandang (untuk pilihan penempatan). */
export async function loadPlacementLookups(event: Ev, withPositions = true) {
	const [positions, pens] = await Promise.all([withPositions ? lookup(event, 'positions') : Promise.resolve({ items: [], failed: false }), lookup(event, 'pens')]);
	const blockSets = await Promise.all(pens.items.map((p) => lookup(event, 'blocks', { pen_id: p.id })));
	const blocks: BlockItem[] = blockSets.flatMap((b, i) => b.items.map((x) => ({ ...x, pen_id: pens.items[i].id })));
	return {
		positions: positions.items,
		pens: pens.items,
		blocks,
		lookupFailed: positions.failed || pens.failed || blockSets.some((b) => b.failed)
	};
}

/** Form tugas: master tugas, kategori, ABK aktif, kandang + blok. */
export async function loadTaskLookups(event: Ev) {
	const [templates, categories, employees, place] = await Promise.all([
		lookup(event, 'task-templates'),
		lookup(event, 'task-categories'),
		lookup(event, 'employees'),
		loadPlacementLookups(event, false)
	]);
	return {
		templates: templates.items,
		categories: categories.items,
		employees: employees.items,
		pens: place.pens,
		blocks: place.blocks,
		lookupFailed: templates.failed || categories.failed || employees.failed || place.lookupFailed
	};
}

/** ABK (termasuk nonaktif — gaji terakhir) untuk mode "Satu ABK" slip gaji. */
export async function loadEmployeeLookup(event: Ev, includeInactive: boolean) {
	const r = await lookup(event, 'employees', includeInactive ? { include_inactive: 'true' } : {});
	return { employees: r.items, lookupFailed: r.failed };
}

/** Role untuk undangan akun (hanya bila pengguna boleh membaca role); gagal → null (role bawaan ABK dipakai server). */
export async function loadRoleOptions(event: Ev): Promise<LookupItem[] | null> {
	const r = await api<{ id: string; name: string }[]>(event, '/v1/roles');
	return r.ok ? r.data.map((x) => ({ id: x.id, label: x.name })) : null;
}
