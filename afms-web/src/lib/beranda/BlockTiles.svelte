<script lang="ts">
	import { groupBlocksIntoLines } from '#lib/kandang/helpers';
	import { FILL_STATE_LABEL, label } from '#lib/kandang/labels';
	import type { Block } from '#lib/kandang/types';

	/** Denah blok ringkas (Beranda): satu petak kecil per blok, warna = isian, titik merah = jumlah sakit. */
	let { blocks }: { blocks: readonly Block[] } = $props();

	const lines = $derived(groupBlocksIntoLines(blocks));
	const nf = (n: number) => n.toLocaleString('id-ID');
	const aria = (b: Block) =>
		`Blok ${b.code}, ${label(FILL_STATE_LABEL, b.fill_state)}, ${b.population} dari ${b.capacity} ekor${b.sick_count > 0 ? `, ${b.sick_count} sakit` : ''}${b.is_quarantine ? ', karantina' : ''}`;
</script>

<div class="lines">
	{#each lines as line (line.key)}
		<section class="line" aria-label={line.title}>
			<h3>{line.title}</h3>
			<ul>
				{#each line.blocks as b (b.id)}
					<li>
						<a class="tile {b.fill_state}" class:q={b.is_quarantine} href="/barns/blocks/{b.id}" aria-label={aria(b)}>
							<span class="nm">{b.name}</span>
							<span class="ct">{nf(b.population)}<span class="cap">/{nf(b.capacity)}</span></span>
							<span class="stt" aria-hidden="true">{b.is_quarantine ? 'Karantina' : label(FILL_STATE_LABEL, b.fill_state)}</span>
							{#if b.sick_count > 0}<span class="sick" aria-hidden="true">{nf(b.sick_count)}</span>{/if}
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</div>
<ul class="legend" aria-label="Legenda">
	<li><span class="sw empty"></span>Kosong</li>
	<li><span class="sw filled"></span>Terisi</li>
	<li><span class="sw almost_full"></span>Hampir penuh</li>
	<li><span class="sw full"></span>Penuh</li>
	<li><span class="sw sickdot"></span>Jumlah sakit</li>
	<li><span class="sw qline"></span>Karantina</li>
</ul>

<style>
	.lines {
		display: grid;
		gap: 16px;
	}
	h3 {
		margin: 0 0 8px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.line ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.tile {
		position: relative;
		display: grid;
		align-content: center;
		gap: 2px;
		min-height: 56px;
		padding: 8px 10px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		color: var(--color-text);
		text-decoration: none;
		transition: border-color 150ms ease-out;
	}
	.tile:hover {
		border-color: var(--color-brand-600);
	}
	.tile:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}
	.tile.empty {
		background: var(--color-surface-muted);
	}
	.tile.filled {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
	}
	.tile.almost_full {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
	}
	.tile.full {
		background: var(--color-danger-bg);
		border-color: var(--color-danger-border);
	}
	.tile.q {
		border: 2px dashed var(--color-warning);
	}
	.stt {
		display: none;
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	/* Teks sekunder di petak berwarna mengambil rona isiannya. */
	.tile.filled :is(.cap, .stt) {
		color: var(--color-success);
	}
	.tile.almost_full :is(.cap, .stt),
	.tile.q .stt {
		color: var(--color-warning);
	}
	.tile.full :is(.cap, .stt) {
		color: var(--color-danger);
	}
	.nm {
		font: 600 13px/18px var(--font-sans);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.ct {
		font: 600 15px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.cap {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.sick {
		position: absolute;
		top: 6px;
		right: 6px;
		display: inline-grid;
		place-items: center;
		min-width: 20px;
		height: 20px;
		padding: 0 5px;
		border-radius: 999px;
		background: var(--color-danger-solid);
		color: var(--color-on-brand);
		font: 700 11px/1 var(--font-sans);
		font-variant-numeric: tabular-nums;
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
	.sw.qline {
		background: var(--color-surface);
		border: 2px dashed var(--color-warning);
	}
	.sw.sickdot {
		background: var(--color-danger);
		border-color: var(--color-danger);
		border-radius: 50%;
	}
	/* Desktop: denah jadi titik fokus kolom kiri — petak lebih besar + kata keadaan seperti BlockMap. */
	@media (min-width: 1100px) {
		.line ul {
			grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
			gap: 8px;
		}
		.tile {
			min-height: 76px;
			padding: 10px 12px;
		}
		.nm {
			font-size: 14px;
			line-height: 20px;
		}
		.ct {
			font-size: 18px;
			line-height: 24px;
		}
		.stt {
			display: block;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.tile {
			transition: none;
		}
	}
</style>
