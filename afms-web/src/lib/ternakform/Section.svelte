<script lang="ts">
	import type { Snippet } from 'svelte';
	import Card from '#lib/ui/Card.svelte';

	let { title, optional = false, children }: { title: string; optional?: boolean; children: Snippet } = $props();
</script>

<Card>
	<h2 class="sec">{title}{#if optional}{' '}<span class="opt">(opsional)</span>{/if}</h2>
	<div class="grid">{@render children()}</div>
</Card>

<style>
	.sec {
		margin: 0 0 16px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.opt {
		font-weight: 400;
		letter-spacing: 0;
		text-transform: none;
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
