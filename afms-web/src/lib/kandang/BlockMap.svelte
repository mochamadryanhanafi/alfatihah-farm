<script lang="ts">
	import { weight } from '#lib/format/index';
	import { groupBlocksIntoLines } from './helpers';
	import { FILL_STATE_LABEL, label } from './labels';
	import type { Block } from './types';

	let {
		blocks,
		emptyText = 'Tidak ada blok.',
		legend = true
	}: { blocks: readonly Block[]; emptyText?: string; /** Tampilkan legenda warna (cukup sekali per halaman). */ legend?: boolean } = $props();

	const lines = $derived(groupBlocksIntoLines(blocks));
	// Satu huruf = satu kolom. Bila hanya ada satu kelompok atau ada yang sangat panjang (Portable P1–P21), petak disusun menyamping.
	const grid = $derived(lines.length === 1 || lines.some((l) => l.blocks.length > 10));
</script>

{#if blocks.length === 0}
	<p class="empty">{emptyText}</p>
{:else}
	<div class="map" class:grid>
		{#each lines as line (line.key)}
			<div class="line">
				<h4>{line.title}</h4>
				<ul>
					{#each line.blocks as b (b.id)}
						<li>
							<a class="petak {b.fill_state}" href="/barns/blocks/{b.id}" aria-label="Blok {b.code}, {label(FILL_STATE_LABEL, b.fill_state)}, {b.population} dari {b.capacity} ekor">
								<span class="top">
									<strong>{b.name}</strong>
									<span class="code">{b.code}</span>
								</span>
								<span class="fill">{b.population}/{b.capacity} ekor</span>
								<span class="meta">{weight(b.total_weight_g)}</span>
								<span class="state">{label(FILL_STATE_LABEL, b.fill_state)}{b.is_quarantine ? ' · Karantina' : ''}</span>
								{#if b.sick_count > 0}<span class="sick">{b.sick_count} sakit</span>{/if}
							</a>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	</div>
	{#if legend}<ul class="legend" aria-label="Legenda">
		<li><span class="sw empty"></span>Kosong</li>
		<li><span class="sw filled"></span>Terisi</li>
		<li><span class="sw almost_full"></span>Hampir penuh</li>
		<li><span class="sw full"></span>Penuh</li>
		<li><span class="sw sickdot"></span>Jumlah sakit</li>
	</ul>{/if}
{/if}

<style>
	p.empty {
		margin: 0;
		padding: 16px 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.map {
		display: grid;
		gap: 16px;
		grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
	}
	.map.grid {
		grid-template-columns: minmax(0, 1fr);
	}
	.map.grid ul {
		grid-template-columns: repeat(auto-fill, minmax(132px, 1fr));
	}
	.map.grid .petak {
		box-sizing: border-box;
		height: 100%;
		align-content: start;
	}
	h4 {
		margin: 0 0 8px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.line ul {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.petak {
		display: grid;
		gap: 2px;
		min-height: 44px;
		padding: 10px 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		color: var(--color-text);
		text-decoration: none;
		font: 400 13px/18px var(--font-sans);
	}
	.petak:hover {
		border-color: var(--color-brand-600);
	}
	.petak.empty {
		background: var(--color-surface-muted);
	}
	.petak.filled {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
	}
	.petak.almost_full {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
	}
	.petak.full {
		background: var(--color-danger-bg);
		border-color: var(--color-danger-border);
	}
	.top {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font: 600 14px/20px var(--font-sans);
	}
	.code,
	.meta {
		color: var(--color-text-secondary);
		font-weight: 400;
	}
	.fill {
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.state {
		font-weight: 600;
	}
	.sick {
		color: var(--color-danger);
		font-weight: 600;
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		margin: 16px 0 0;
		padding: 0;
		list-style: none;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.legend li {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.sw {
		width: 14px;
		height: 14px;
		border-radius: 4px;
		border: var(--border-width) solid var(--color-border);
	}
	.sw.empty {
		background: var(--color-surface-muted);
	}
	.sw.filled {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
	}
	.sw.almost_full {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
	}
	.sw.full {
		background: var(--color-danger-bg);
		border-color: var(--color-danger-border);
	}
	.sw.sickdot {
		background: var(--color-danger);
		border-color: var(--color-danger);
		border-radius: 50%;
	}
</style>
