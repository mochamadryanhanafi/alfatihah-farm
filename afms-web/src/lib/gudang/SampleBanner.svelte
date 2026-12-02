<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	let { what }: { /** Nama endpoint/halaman untuk kalimat, mis. "pemotongan". */ what: string } = $props();
</script>

<p class="banner info" role="status">
	<Icon name="circle-alert" size={20} />
	<span><strong>Data contoh.</strong> Endpoint {what} belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
</p>

<style>
	.banner {
		margin: 0 0 12px;
	}
</style>
