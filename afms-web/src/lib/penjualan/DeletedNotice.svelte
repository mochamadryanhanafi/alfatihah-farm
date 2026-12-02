<script lang="ts">
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';

	// Penanda sukses hapus (draft/customer): aksi hapus mengalihkan ke daftar dengan `?dihapus=1`.
	let { what }: { what: string } = $props();
</script>

{#if page.url.searchParams.get('dihapus') === '1'}
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{what} dihapus.</span></p>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
</style>
