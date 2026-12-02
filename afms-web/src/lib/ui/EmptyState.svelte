<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		icon = 'circle-alert',
		title,
		description,
		children
	}: { icon?: string; title: string; description?: string; children?: Snippet } = $props();
</script>

<div class="empty">
	<span class="ico"><Icon name={icon} size={40} /></span>
	<h2>{title}</h2>
	{#if description}<p>{description}</p>{/if}
	{#if children}<div class="slot">{@render children()}</div>{/if}
</div>

<style>
	.empty {
		display: grid;
		justify-items: center;
		gap: 8px;
		padding: 48px 16px;
		text-align: center;
	}
	.ico {
		color: var(--color-text-secondary);
	}
	h2 {
		margin: 0;
		font: 600 18px/24px var(--font-sans);
	}
	p {
		margin: 0;
		max-width: 420px;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.slot {
		margin-top: 8px;
	}
</style>
