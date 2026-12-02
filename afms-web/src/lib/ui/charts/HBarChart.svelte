<script lang="ts">
	let {
		rows,
		color,
		trackLabel,
		valueLabel,
		caption
	}: {
		rows: { label: string; value: number; max: number }[];
		color: string;
		/** Nama ukuran penuh (mis. Kapasitas) dan terisi (mis. Populasi) untuk legenda/tabel. */
		trackLabel: string;
		valueLabel: string;
		caption: string;
	} = $props();
</script>

<figure>
	<ul class="rows" aria-label={caption}>
		{#each rows as r (r.label)}
			{@const pct = r.max > 0 ? Math.min(100, (r.value / r.max) * 100) : 0}
			<li>
				<div class="head">
					<span>{r.label}</span>
					<span class="num">{r.value} / {r.max} ({Math.round(pct)}%)</span>
				</div>
				<div class="track" role="img" aria-label="{r.label}: {valueLabel} {r.value} dari {trackLabel} {r.max}">
					<div class="fill" style="width:{pct}%; background:{color}"></div>
				</div>
			</li>
		{/each}
	</ul>
	<p class="legend"><i style="background:{color}"></i>{valueLabel} <span class="sep">·</span> Bilah penuh = {trackLabel}</p>
</figure>

<style>
	figure {
		margin: 0;
	}
	.rows {
		display: grid;
		gap: 14px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.head {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font: 500 14px/20px var(--font-sans);
	}
	.num {
		color: var(--color-text-secondary);
		font-weight: 400;
		font-variant-numeric: tabular-nums;
	}
	.track {
		height: 10px;
		margin-top: 6px;
		border-radius: 5px;
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.fill {
		height: 100%;
		border-radius: 5px;
	}
	.legend {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.legend i {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 6px;
		border-radius: 2px;
	}
	.sep {
		color: var(--color-text-secondary);
	}
</style>
