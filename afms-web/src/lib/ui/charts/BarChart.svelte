<script module lang="ts">
	export interface Series {
		name: string;
		color: string;
		values: number[];
	}
</script>

<script lang="ts">
	import { niceMax, ticks } from '#lib/dashboard/chart';

	let {
		labels,
		bars,
		line,
		format,
		axisFormat = format,
		caption,
		height = 220
	}: {
		/** Label sumbu X, satu per kelompok. */
		labels: string[];
		/** Seri batang (dikelompokkan per label). */
		bars: Series[];
		/** Seri garis di atas batang (mis. Laba); boleh bernilai negatif. */
		line?: Series;
		format: (n: number) => string;
		axisFormat?: (n: number) => string;
		/** Ringkasan teks untuk pembaca layar. */
		caption: string;
		height?: number;
	} = $props();

	// Digambar pada lebar wadah sebenarnya agar teks sumbu tetap 12px (tidak menyusut di HP).
	let cw = $state(560);
	const W = $derived(Math.max(280, Math.round(cw || 560)));
	const PL = 52;
	const PR = 8;
	const PT = 8;
	const PB = 28;

	const all = $derived([...bars.flatMap((s) => s.values), ...(line?.values ?? [])]);
	const top = $derived(niceMax(Math.max(0, ...all)));
	const bottom = $derived(Math.min(0, ...all) < 0 ? -niceMax(-Math.min(...all)) : 0);
	const span = $derived(top - bottom);
	const ih = $derived(height - PT - PB);
	const iw = $derived(W - PL - PR);
	const y = (v: number) => PT + ih - ((v - bottom) / span) * ih;
	const groupW = $derived(labels.length ? iw / labels.length : iw);
	const barW = $derived(Math.max(4, (groupW * 0.7) / Math.max(bars.length, 1)));
	const gx = (i: number) => PL + groupW * i + groupW / 2;
	const yTicks = $derived(
		bottom < 0 ? [bottom, 0, top / 2, top] : ticks(top, 4)
	);
	// Jarangkan label sumbu X bila berdesakan (perkiraan lebar ±7px per karakter + jarak 10px).
	const labelEvery = $derived(Math.max(1, Math.ceil(((Math.max(0, ...labels.map((l) => l.length)) * 7 + 10) * labels.length) / Math.max(iw, 1))));
	const linePoints = $derived(line ? line.values.map((v, i) => `${gx(i)},${y(v)}`).join(' ') : '');
</script>

<figure bind:clientWidth={cw}>
	<svg viewBox="0 0 {W} {height}" role="img" aria-label={caption} preserveAspectRatio="xMidYMid meet">
		{#each yTicks as t (t)}
			<line x1={PL} x2={W - PR} y1={y(t)} y2={y(t)} class="grid" class:zero={t === 0} />
			<text x={PL - 6} y={y(t) + 4} class="tick" text-anchor="end">{axisFormat(t)}</text>
		{/each}
		{#each labels as l, i (l + i)}
			{#if i % labelEvery === 0}<text x={gx(i)} y={height - 8} class="tick" text-anchor="middle">{l}</text>{/if}
		{/each}
		{#each labels as l, i (l + i)}
			{#each bars as s, k (s.name)}
				{@const x = gx(i) - (barW * bars.length) / 2 + barW * k}
				{@const v = s.values[i] ?? 0}
				<rect x={x + 1} y={v >= 0 ? y(v) : y(0)} width={Math.max(barW - 2, 1)} height={Math.max(Math.abs(y(v) - y(0)), 0)} fill={s.color} rx="2">
					<title>{s.name} · {l}: {format(v)}</title>
				</rect>
			{/each}
		{/each}
		{#if line}
			<polyline points={linePoints} fill="none" stroke={line.color} stroke-width="2.5" stroke-linejoin="round" />
			{#each line.values as v, i (i)}
				<circle cx={gx(i)} cy={y(v)} r="3.5" fill={line.color} stroke="var(--color-surface)" stroke-width="1.5">
					<title>{line.name} · {labels[i]}: {format(v)}</title>
				</circle>
			{/each}
		{/if}
	</svg>
	<ul class="legend">
		{#each bars as s (s.name)}<li><i style="background:{s.color}"></i>{s.name}</li>{/each}
		{#if line}<li><i class="ln" style="background:{line.color}"></i>{line.name}</li>{/if}
	</ul>
	<table class="sr-only">
		<caption>{caption}</caption>
		<thead>
			<tr><th>Periode</th>{#each bars as s (s.name)}<th>{s.name}</th>{/each}{#if line}<th>{line.name}</th>{/if}</tr>
		</thead>
		<tbody>
			{#each labels as l, i (l + i)}
				<tr><th>{l}</th>{#each bars as s (s.name)}<td>{format(s.values[i] ?? 0)}</td>{/each}{#if line}<td>{format(line.values[i] ?? 0)}</td>{/if}</tr>
			{/each}
		</tbody>
	</table>
</figure>

<style>
	figure {
		margin: 0;
	}
	svg {
		width: 100%;
		height: auto;
		display: block;
	}
	.grid {
		stroke: var(--color-border);
		stroke-width: 1;
	}
	.zero {
		stroke: var(--color-input-border);
	}
	.tick {
		font: 400 12px var(--font-sans);
		fill: var(--color-text-secondary);
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		margin: 8px 0 0;
		padding: 0;
		list-style: none;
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
	.legend i.ln {
		height: 3px;
		vertical-align: middle;
	}
</style>
