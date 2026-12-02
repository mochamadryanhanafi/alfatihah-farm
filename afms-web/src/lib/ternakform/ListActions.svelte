<script lang="ts">
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import Button from '#lib/ui/Button.svelte';

	// Aksi header daftar Ternak (DESIGN.md §5): Export Excel · Export CSV · Import Massal · [Primary] Catat …
	// Elemen tanpa izin dihilangkan (bukan dinonaktifkan): pemanggil mengirim null/false.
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
</script>

<div class="row">
	{#if exportAction}
		<ExportButtons formats={formats.map((f) => ({ format: f, label: LABEL[f], action: exportAction }))} formError={exportError} />
	{/if}
	{#if importHref}<Button variant="secondary" href={importHref}>{importLabel}</Button>{/if}
	{#if createHref}<Button href={createHref}>{createLabel}</Button>{/if}
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: flex-start;
	}
</style>
