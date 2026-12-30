<script lang="ts">
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { StatusItem } from './activities';

	let { items }: { items: StatusItem[] } = $props();
</script>

{#snippet body(it: StatusItem)}
	<span class="text">
		<span class="title">{it.title}</span>
		<span class="value">{it.value}</span>
	</span>
	{#if it.badge}<Badge tone={it.badge.tone}>{it.badge.label}</Badge>{/if}
{/snippet}

{#if items.length}
	<Card>
		<!-- TODO(design): "Status Sekarang" permintaan pemilik 30 Des 2026; belum ada di DESIGN.md. -->
		<h2>Status Sekarang</h2>
		<ul>
			{#each items as it (it.key)}
				<li>
					{#if it.href}
						<a class="item" href={it.href}>{@render body(it)}<span class="go"><Icon name="chevron-right" size={18} /></span></a>
					{:else}
						<div class="item">{@render body(it)}</div>
					{/if}
				</li>
			{/each}
		</ul>
	</Card>
{/if}

<style>
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 1fr));
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.item {
		display: flex;
		align-items: center;
		gap: 12px;
		height: 100%;
		min-height: 60px;
		padding: 8px 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		color: var(--color-text);
		text-decoration: none;
	}
	a.item:hover {
		border-color: var(--color-brand-600);
		background: var(--color-bg);
	}
	.text {
		display: grid;
		flex: 1;
		min-width: 0;
	}
	.title {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.value {
		font: 600 14px/20px var(--font-sans);
		overflow-wrap: anywhere;
	}
	.go {
		display: inline-flex;
		color: var(--color-brand-700);
	}
</style>
