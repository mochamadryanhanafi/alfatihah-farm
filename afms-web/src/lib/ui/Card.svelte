<script lang="ts">
	import type { Snippet } from 'svelte';

	let { pad = true, children }: { pad?: boolean; children: Snippet } = $props();
</script>

<section class="card" class:pad>{@render children()}</section>

<style>
	.card {
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
	}
	.pad {
		padding: 20px;
	}
</style>
