<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Pembungkus field form modul Penjualan: label + kontrol + galat per field (ikon + teks, bukan hanya warna).
	let {
		label,
		id,
		error,
		hint,
		children
	}: { label: string; id: string; error?: string; hint?: string; children: Snippet } = $props();
</script>

<div class="pf">
	<label for={id}>{label}</label>
	{@render children()}
	{#if hint && !error}<p class="hint">{hint}</p>{/if}
	{#if error}<p class="err" id="{id}-err" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.pf {
		display: grid;
		gap: 6px;
		align-content: start;
		min-width: 0;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.pf :global(input),
	.pf :global(select),
	.pf :global(textarea) {
		min-height: var(--size-control);
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
		width: 100%;
		min-width: 0;
	}
	.pf :global(textarea) {
		padding: 8px 12px;
		resize: vertical;
	}
	.pf :global([aria-invalid='true']) {
		border: 2px solid var(--color-danger);
	}
	.pf :global(input:focus-visible),
	.pf :global(select:focus-visible),
	.pf :global(textarea:focus-visible) {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 0;
	}
	.hint {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
</style>
