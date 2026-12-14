<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	let { what }: { what: string } = $props();
</script>

<p class="banner info" role="status">
	<Icon name="circle-alert" size={20} />
	<span><strong>Data dummy.</strong> Data asli {what} belum ada, jadi data di bawah bukan data sebenarnya.</span>
</p>

<style>
	p {
		margin: 0 0 12px;
	}
</style>
