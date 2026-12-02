<script lang="ts">
	import EmptyState from '#lib/ui/EmptyState.svelte';

	let {
		loadError,
		filtered,
		noun,
		emptyHint,
		retryHref,
		resetHref
	}: {
		loadError: string | null;
		filtered: boolean;
		/** Contoh: "invoice". */
		noun: string;
		/** Penjelasan "belum ada data". */
		emptyHint: string;
		retryHref: string;
		resetHref: string;
	} = $props();
</script>

<!-- TODO(design): teks empty state/galat daftar belum ada di DESIGN.md web -->
{#if loadError}
	<EmptyState icon="circle-alert" title="Data tidak dapat dimuat" description={loadError}>
		<a class="act" href={retryHref}>Coba lagi</a>
	</EmptyState>
{:else if filtered}
	<EmptyState icon="search" title="Tidak ada {noun} yang cocok" description="Ubah kata kunci atau saringan, lalu coba lagi.">
		<a class="act" href={resetHref}>Reset saringan</a>
	</EmptyState>
{:else}
	<EmptyState icon="search" title="Belum ada {noun}" description={emptyHint} />
{/if}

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
