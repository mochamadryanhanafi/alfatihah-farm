import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import BlockMap from './BlockMap.svelte';
import type { Block } from './types';

const blocks = (names: string[]) =>
	names.map((name) => ({ id: name, name, code: name, capacity: 25, population: 0, fill_state: 'empty', total_weight_g: 0, sick_count: 0, is_quarantine: false })) as unknown as Block[];
const isGrid = (names: string[]) => /class="map[^"]*\bgrid\b/.test(render(BlockMap, { props: { blocks: blocks(names) } }).body);

describe('susunan denah blok', () => {
	it('satu kelompok (Portable P1–P21, Bondowoso A–J) → petak menyamping', () => {
		expect(isGrid(Array.from({ length: 21 }, (_, i) => `P${i + 1}`))).toBe(true);
		expect(isGrid([...'ABCDEFGHIJ'])).toBe(true);
	});
	it('beberapa huruf (Kandang 1 dan 2) → tetap satu kolom per huruf', () => expect(isGrid(['A1', 'A2', 'B1', 'B2'])).toBe(false));
});
