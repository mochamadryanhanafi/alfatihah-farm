<script lang="ts" module>
	export interface InfoRow {
		label: string;
		/** Teks biasa; null/'' tampil sebagai tanda hubung, undefined = baris dihilangkan. */
		text?: string | null;
		/** Rujukan dokumen (tautan bila can_open). Bila nomor kosong baris dihilangkan. */
		ref?: { base: string; number: string | null | undefined; id?: string; canOpen?: boolean } | null;
	}
</script>

<script lang="ts">
	import DocLink from './DocLink.svelte';
	let { rows }: { rows: InfoRow[] } = $props();
	const visible = $derived(rows.filter((r) => (r.ref !== undefined ? Boolean(r.ref?.number) : r.text !== undefined)));
</script>

<dl>
	{#each visible as r (r.label)}
		<div class="row">
			<dt>{r.label}</dt>
			<dd>
				{#if r.ref}<DocLink {...r.ref} />{:else if r.text}{r.text}{:else}<span class="none">—</span>{/if}
			</dd>
		</div>
	{/each}
</dl>

<style>
	dl {
		display: grid;
		gap: 12px;
		margin: 0;
	}
	.row {
		display: grid;
		gap: 2px;
	}
	dt {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.none {
		color: var(--color-text-secondary);
	}
</style>
