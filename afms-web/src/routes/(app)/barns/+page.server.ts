import type { PageServerLoad } from './$types';
import { loadList, requirePermission } from '#lib/kandang/load.server';
import { samplePens, sampleBlocks } from '#lib/kandang/sample';
import type { Block, BlocksSummary, Pen, PensSummary } from '#lib/kandang/types';

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	requirePermission(permissions, 'farm.view');

	// Tab Denah Blok: "Semua blok" | "Blok kosong (n)".
	const view: 'all' | 'empty' = url.searchParams.get('view') === 'empty' ? 'empty' : 'all';
	const blockQuery: Record<string, string> = view === 'empty' ? { is_empty: 'true', limit: '100' } : { limit: '100' };

	const [pens, blocks] = await Promise.all([
		loadList<Pen, PensSummary>(event, '/v1/pens', { limit: '100' }, () => samplePens(permissions, {})),
		loadList<Block, BlocksSummary>(event, '/v1/blocks', blockQuery, () => sampleBlocks(permissions, blockQuery))
	]);

	return {
		view,
		pens: pens.rows,
		pensSummary: pens.summary,
		pensError: pens.loadError,
		blocks: blocks.rows,
		blocksError: blocks.loadError,
		sample: pens.sample || blocks.sample
	};
};
