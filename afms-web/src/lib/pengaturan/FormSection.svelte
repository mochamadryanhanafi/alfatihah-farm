<script lang="ts">
	import type { Snippet } from 'svelte';
	import Card from '#lib/ui/Card.svelte';

	let {
		title,
		cols = 2,
		children
	}: {
		title: string;
		/** Jumlah kolom pada layar lebar (HP selalu 1). */
		cols?: 1 | 2 | 3 | 4;
		children: Snippet;
	} = $props();
</script>

<Card>
	<h2>{title}</h2>
	<div class="grid c{cols}">{@render children()}</div>
</Card>

<style>
	h2 {
		margin: 0 0 16px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: 1fr;
	}
	@media (min-width: 760px) {
		.c2 {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.c3 {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.c4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.grid :global(.span) {
		grid-column: 1 / -1;
	}
</style>
