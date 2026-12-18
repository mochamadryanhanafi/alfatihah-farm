<script lang="ts">
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Aksi header daftar Ternak (DESIGN.md §5): Export Excel · Export CSV · Import Massal · [Primary] Catat …
	// Elemen tanpa izin dihilangkan (bukan dinonaktifkan): pemanggil mengirim null/false.
	// HP (≤720px): aksi kantor (export/import) dilipat ke satu menu agar aksi utama tetap di area jempol.
	let {
		exportAction = null,
		exportError = null,
		formats = ['xlsx', 'csv'],
		importHref = null,
		importLabel = 'Import Massal',
		createHref = null,
		createLabel = ''
	}: {
		exportAction?: string | null;
		exportError?: string | null;
		formats?: ('xlsx' | 'csv')[];
		importHref?: string | null;
		importLabel?: string;
		createHref?: string | null;
		createLabel?: string;
	} = $props();

	const LABEL = { xlsx: 'Export Excel', csv: 'Export CSV' } as const;
	const hasOffice = $derived(Boolean(exportAction || importHref));
	const menuLabel = $derived(exportAction && importHref ? 'Export & Import' : exportAction ? 'Export' : importLabel);
</script>

{#snippet office()}
	{#if exportAction}
		<ExportButtons formats={formats.map((f) => ({ format: f, label: LABEL[f], action: exportAction }))} formError={exportError} />
	{/if}
	{#if importHref}<Button variant="secondary" href={importHref}>{importLabel}</Button>{/if}
{/snippet}

<div class="row">
	{#if hasOffice}
		<div class="wide">{@render office()}</div>
		<details class="narrow">
			<summary><Icon name="download" size={18} /> {menuLabel} <Icon name="chevron-down" size={16} /></summary>
			<div class="menu">{@render office()}</div>
		</details>
	{/if}
	{#if createHref}<Button href={createHref}>{createLabel}</Button>{/if}
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: flex-start;
	}
	.wide {
		display: contents;
	}
	.narrow {
		display: none;
	}
	@media (max-width: 720px) {
		.wide {
			display: none;
		}
		.narrow {
			display: block;
			position: relative;
		}
		summary {
			display: inline-flex;
			align-items: center;
			gap: 6px;
			min-height: var(--size-control);
			padding: 0 12px;
			border: var(--border-width) solid var(--color-input-border);
			border-radius: var(--radius-control);
			background: var(--color-surface);
			font: 600 14px/20px var(--font-sans);
			color: var(--color-text);
			cursor: pointer;
			list-style: none;
		}
		summary::-webkit-details-marker {
			display: none;
		}
		summary:focus-visible {
			outline: 2px solid var(--color-brand-600);
			outline-offset: 2px;
		}
		.menu {
			position: absolute;
			z-index: 20;
			top: calc(100% + 4px);
			left: 0;
			display: grid;
			gap: 8px;
			min-width: 200px;
			padding: 8px;
			border: var(--border-width) solid var(--color-border);
			border-radius: var(--radius-card);
			background: var(--color-surface);
		}
	}
</style>
