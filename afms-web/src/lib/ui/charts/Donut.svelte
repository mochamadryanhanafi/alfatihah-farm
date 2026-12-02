<script lang="ts">
	import { arcPath, donutArcs } from '#lib/dashboard/chart';

	let {
		slices,
		centerValue,
		centerLabel,
		caption
	}: {
		slices: { label: string; value: number; color: string }[];
		centerValue?: string;
		centerLabel?: string;
		caption: string;
	} = $props();

	const arcs = $derived(donutArcs(slices.map((s) => s.value)));
	const total = $derived(slices.reduce((a, s) => a + s.value, 0));
</script>

<figure>
	<div class="wrap">
		<svg viewBox="0 0 120 120" role="img" aria-label={caption}>
			{#if arcs.length}
				{#each slices as s, i (s.label)}
					{#if s.value > 0}
						<path d={arcPath(60, 60, 54, 34, arcs[i])} fill={s.color}>
							<title>{s.label}: {s.value} ({Math.round((s.value / total) * 100)}%)</title>
						</path>
					{/if}
				{/each}
			{:else}
				<circle cx="60" cy="60" r="44" fill="none" stroke="var(--color-surface-muted)" stroke-width="20" />
			{/if}
			{#if centerValue}
				<text x="60" y="58" text-anchor="middle" class="cv">{centerValue}</text>
				{#if centerLabel}<text x="60" y="74" text-anchor="middle" class="cl">{centerLabel}</text>{/if}
			{/if}
		</svg>
		<ul class="legend">
			{#each slices as s (s.label)}
				<li><i style="background:{s.color}"></i><span>{s.label}</span><b>{s.value}</b></li>
			{/each}
		</ul>
	</div>
</figure>

<style>
	figure {
		margin: 0;
	}
	.wrap {
		display: flex;
		align-items: center;
		gap: 20px;
		flex-wrap: wrap;
	}
	svg {
		width: 160px;
		height: 160px;
		flex: none;
	}
	.cv {
		font: 700 20px var(--font-sans);
		fill: var(--color-text);
	}
	.cl {
		font: 400 9px var(--font-sans);
		fill: var(--color-text-secondary);
	}
	.legend {
		display: grid;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
		flex: 1;
		min-width: 160px;
		font: 400 14px/20px var(--font-sans);
	}
	.legend li {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.legend i {
		width: 10px;
		height: 10px;
		border-radius: 2px;
		flex: none;
	}
	.legend span {
		flex: 1;
	}
	.legend b {
		font-variant-numeric: tabular-nums;
	}
</style>
