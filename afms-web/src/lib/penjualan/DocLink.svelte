<script lang="ts">
	// Rujukan dokumen (DocRef/CustomerRef): tautan hanya bila can_open && id; selain itu teks biasa tanpa chevron (kontrak §2.2).
	let {
		base,
		number,
		id,
		canOpen = true
	}: {
		/** Awalan rute tujuan, mis. "/sales-orders". */
		base: string;
		number: string | null | undefined;
		id?: string;
		canOpen?: boolean;
	} = $props();
</script>

{#if number}
	{#if canOpen && id}
		<a class="doc" href="{base}/{id}">{number}</a>
	{:else}
		<span class="plain">{number}</span>
	{/if}
{:else}
	<span class="plain">—</span>
{/if}

<style>
	.doc {
		font-weight: 600;
		white-space: nowrap;
	}
	.plain {
		white-space: nowrap;
	}
</style>
