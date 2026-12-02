// Pemuatan katalog & pilihan rujukan untuk halaman Master Data generik.
import { error } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import { fromResult } from './guard.server';
import { sampleDatasets, sampleRecords } from './sample';
import type { Dataset } from './types';

type Ev = Parameters<typeof api>[0];

/** Katalog dataset (skema field). 404 bila kunci tak ada di katalog atau tak boleh dibaca (kontrak §6.2.2). */
export async function loadDataset(event: Ev, key: string, permissions: string[]): Promise<{ dataset: Dataset; sample: boolean }> {
	const r = await api<Dataset[]>(event, '/v1/master-data');
	const l = fromResult(r, () => sampleDatasets(permissions));
	if (l.loadError) error(503, l.loadError, { code: 'unavailable' });
	const dataset = (l.data ?? []).find((d) => d.key === key);
	if (!dataset) error(404, 'Data tidak ditemukan.', { code: 'not_found' });
	return { dataset, sample: l.sample };
}

export interface RefOption {
	value: string;
	label: string;
}

/** Pilihan untuk field `ref` via GET /v1/lookups/{name} (kontrak §6.2.1 / 01 §5.20). Gagal → daftar kosong. */
export async function loadRefOptions(event: Ev, dataset: Dataset, sample: boolean, permissions: string[]): Promise<Record<string, RefOption[]>> {
	const out: Record<string, RefOption[]> = {};
	for (const f of dataset.fields) {
		if (f.type !== 'ref' || !f.ref || f.read_only) continue;
		if (sample) {
			out[f.key] = sampleRecords(f.ref, permissions).map((r) => ({ value: r.id, label: r.name }));
			continue;
		}
		const r = await api<{ id: string; label: string; sublabel?: string }[]>(event, `/v1/lookups/${encodeURIComponent(f.ref)}`, { query: { limit: 100 } });
		out[f.key] = r.ok ? r.data.map((x) => ({ value: x.id, label: x.sublabel ? `${x.label} · ${x.sublabel}` : x.label })) : [];
	}
	return out;
}
