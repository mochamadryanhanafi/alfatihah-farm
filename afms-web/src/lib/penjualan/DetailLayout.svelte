<script lang="ts">
	import type { Snippet } from 'svelte';
	// Kerangka detail (DESIGN.md §3): stat di atas, lalu kartu kiri (1/3) + kanan (2/3); di HP bertumpuk.
	let { stats, left, right, below }: { stats?: Snippet; left: Snippet; right: Snippet; below?: Snippet } = $props();
</script>

{#if stats}<div class="stats">{@render stats()}</div>{/if}
<div class="cols">
	<div class="col">{@render left()}</div>
	<div class="col">{@render right()}</div>
</div>
{#if below}<div class="below">{@render below()}</div>{/if}

<style>
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	.cols {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	.col {
		display: grid;
		gap: 16px;
		min-width: 0;
	}
	.below {
		margin-top: 16px;
	}
	@media (min-width: 1000px) {
		.stats {
			grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
		}
		.cols {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
</style>
