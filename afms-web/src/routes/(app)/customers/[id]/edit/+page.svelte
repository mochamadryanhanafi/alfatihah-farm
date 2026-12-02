<script lang="ts">
	import CustomerForm from '#lib/penjualan/so/CustomerForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Ubah Customer" subtitle={data.name} />

<CustomerForm values={data.values} result={form} version={data.version} cancelHref="/customers/{data.id}" />
