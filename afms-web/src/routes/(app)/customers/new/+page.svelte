<script lang="ts">
	import CustomerForm from '#lib/penjualan/so/CustomerForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Tambah Customer" subtitle="Data pelanggan dan piutang berjalan." />

<CustomerForm values={data.values} result={form} idem={data.idem} cancelHref="/customers" />
