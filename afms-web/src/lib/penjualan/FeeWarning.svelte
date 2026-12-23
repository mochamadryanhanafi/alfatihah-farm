<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	// Peringatan biaya terlalu kecil (05 §5.2): tidak memblokir, jadi warna peringatan (bukan galat) + ikon + teks.
	let { message, id }: { message: string; id?: string } = $props();
</script>

<p class="fw" {id} role="status"><Icon name="circle-alert" size={16} /><span>{message}</span></p>

<style>
	.fw {
		display: flex;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-warning);
	}
	.fw > :global(svg) {
		flex: none;
		margin-top: 1px;
	}
</style>
