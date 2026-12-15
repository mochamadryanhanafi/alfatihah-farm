import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery } from '#lib/server/list';
import { loadDetail, requirePermission } from '#lib/ternak/load.server';
import { canAction } from '#lib/ternakform/forms';
import { sampleLivestockDetail, sampleLivestockTab } from '#lib/ternak/sample';
import type { HealthRecord, LivestockDetail, LivestockDocument, Movement, PageInfo, TabData, Weighing, WeighingsSummary } from '#lib/ternak/types';

/** Tab yang datanya ada di kontrak 02 §5.3–5.8. Tab lain di DESIGN.md §5.1 (Pertumbuhan, Treatment, Pakan, Biaya, …) belum punya endpoint. */
const TABS = ['ringkasan', 'bobot', 'kesehatan', 'mutasi', 'dokumen'] as const;
type Tab = (typeof TABS)[number];

const TAB_PATH: Record<Exclude<Tab, 'ringkasan'>, string> = {
	bobot: 'weighings',
	kesehatan: 'health-records',
	mutasi: 'movements',
	dokumen: 'documents'
};

function emptyTab(tab: Exclude<Tab, 'ringkasan'>): TabData {
	switch (tab) {
		case 'bobot':
			return { tab, rows: [], summary: null, page: null };
		case 'kesehatan':
			return { tab, rows: [], episodes: null, page: null };
		case 'mutasi':
			return { tab, rows: [], page: null };
		case 'dokumen':
			return { tab, rows: [], page: null };
	}
}

export const load: PageServerLoad = async (event) => {
	const { params, url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'livestock.view');

	const rawTab = url.searchParams.get('tab');
	const tab: Tab = (TABS as readonly string[]).includes(rawTab ?? '') ? (rawTab as Tab) : 'ringkasan';
	const id = params.id;

	const { item, sample } = await loadDetail<LivestockDetail>(event, `/v1/livestock/${encodeURIComponent(id)}`, () => sampleLivestockDetail(id, permissions));

	let tabData: TabData = { tab: 'ringkasan' };
	let tabError: string | null = null;
	let tabSample = sample;
	if (tab !== 'ringkasan') {
		if (sample) {
			tabData = sampleLivestockTab(id, tab);
		} else {
			const query = pickQuery(url, ['cursor']);
			const r = await api<unknown[]>(event, `/v1/livestock/${encodeURIComponent(id)}/${TAB_PATH[tab]}`, { query });
			if (r.ok) {
				const page = (r.page ?? null) as PageInfo | null;
				const rows = r.data ?? [];
				switch (tab) {
					case 'bobot':
						tabData = { tab, rows: rows as Weighing[], summary: (r.summary ?? null) as WeighingsSummary | null, page };
						break;
					case 'kesehatan':
						tabData = { tab, rows: rows as HealthRecord[], episodes: ((r.summary as { quarantine_episode_count?: number } | undefined)?.quarantine_episode_count ?? null), page };
						break;
					case 'mutasi':
						tabData = { tab, rows: rows as Movement[], page };
						break;
					case 'dokumen':
						tabData = { tab, rows: rows as LivestockDocument[], page };
						break;
				}
			} else if (isNotImplemented(r)) {
				tabData = sampleLivestockTab(id, tab);
				tabSample = true;
			} else {
				tabError = r.error.message;
				tabData = emptyTab(tab);
			}
		}
	}

	return {
		animal: item,
		sample,
		tab,
		tabData,
		tabError,
		tabSample,
		// Tombol aksi hanya bila izin + status mengizinkan; `allowed_actions` dibaca bila server mengirimnya (kontrak 02 §5.3).
		actions: {
			edit: canAction('edit', item.allowed_actions, item.status === 'active' && can(permissions, 'livestock.manage')),
			health: canAction('record_health', item.allowed_actions, item.status === 'active' && can(permissions, 'health.manage')),
			mortality: canAction('record_mortality', item.allowed_actions, item.status === 'active' && can(permissions, 'mortality.manage'))
		},
		canExit: can(permissions, 'exit.view'),
		canHealth: can(permissions, 'health.view'),
		canWeigh: can(permissions, 'weighing.view'),
		canMovement: can(permissions, 'transfer.view')
	};
};
