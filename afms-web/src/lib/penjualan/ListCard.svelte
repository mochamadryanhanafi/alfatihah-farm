<script lang="ts">
	import type { Snippet } from 'svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';

	// Empat state daftar: memuat (konten diredupkan oleh halaman), galat, kosong (belum ada data ≠ kosong karena saringan), terisi.
	let {
		loadError,
		retryHref,
		count,
		filtered,
		icon,
		emptyTitle,
		emptyDescription,
		filteredTitle,
		filteredDescription,
		resetHref,
		children
	}: {
		loadError: string | null;
		retryHref: string;
		count: number;
		filtered: boolean;
		icon: string;
		emptyTitle: string;
		emptyDescription?: string;
		filteredTitle: string;
		filteredDescription?: string;
		resetHref: string;
		children: Snippet;
	} = $props();
</script>

<Card pad={false}>
	{#if loadError}
		<EmptyState icon="circle-alert" title="Data tidak dapat dimuat" description={loadError}>
			<a class="act" href={retryHref}>Coba lagi</a>
		</EmptyState>
	{:else if count === 0 && filtered}
		<EmptyState {icon} title={filteredTitle} description={filteredDescription}>
			<a class="act" href={resetHref}>Reset saringan</a>
		</EmptyState>
	{:else if count === 0}
		<EmptyState {icon} title={emptyTitle} description={emptyDescription} />
	{:else}
		{@render children()}
	{/if}
</Card>

<style>
	.act {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
