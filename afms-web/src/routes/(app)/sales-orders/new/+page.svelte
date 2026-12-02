<script lang="ts">
	import SalesOrderForm from '#lib/penjualan/so/SalesOrderForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<PageHeader title="Buat Sales Order" subtitle="Nomor dokumen, total, dan terbilang dibuat oleh server." />

<SalesOrderForm mode="create" today={data.today} canMoney={data.canMoney} initialCustomer={data.customer} idem={data.idem} result={form} />
