<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	let {
		sample = false,
		sampleText = 'Endpoint ini belum tersedia di API, jadi data di bawah bukan data sebenarnya dan perubahan tidak dapat disimpan.',
		loadError = null,
		formError = null,
		success = null
	}: {
		sample?: boolean;
		sampleText?: string;
		loadError?: string | null;
		/** Galat server pada aksi tulis (banner merah di atas form). */
		formError?: string | null;
		success?: string | null;
	} = $props();
</script>

{#if sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> {sampleText}</span>
	</p>
{/if}
{#if loadError}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{loadError}</span></p>
{/if}
{#if formError}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{formError}</span></p>
{/if}
{#if success}
	<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>{success}</span></p>
{/if}

<style>
	p {
		margin: 0 0 16px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
</style>
