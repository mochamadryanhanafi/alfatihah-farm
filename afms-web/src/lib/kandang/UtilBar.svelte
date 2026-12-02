<script lang="ts">
	import { percent } from '#lib/format/index';
	import { utilTone } from './helpers';

	let { pct, label = 'Utilisasi', showText = false }: { pct: number; label?: string; showText?: boolean } = $props();

	const tone = $derived(utilTone(pct));
	const width = $derived(Math.max(0, Math.min(100, pct)));
</script>

<div class="wrap">
	<div class="bar" role="progressbar" aria-label={label} aria-valuemin="0" aria-valuemax="100" aria-valuenow={Math.round(width)} aria-valuetext={percent(pct)}>
		<span class="fill {tone}" style:width="{width}%"></span>
	</div>
	{#if showText}<span class="txt">{percent(pct)}</span>{/if}
</div>

<style>
	.wrap {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.bar {
		flex: 1;
		height: 8px;
		border-radius: 999px;
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: 999px;
	}
	.success {
		background: var(--color-success);
	}
	.warning {
		background: var(--color-warning);
	}
	.danger {
		background: var(--color-danger);
	}
	.txt {
		font: 600 13px/18px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
</style>
