<script lang="ts">
	import SalesOrderForm from '#lib/penjualan/so/SalesOrderForm.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const o = $derived(data.order);
</script>

<PageHeader title="Ubah {o.number}" subtitle="Sales Order draft" />

{#if data.editable}
	<SalesOrderForm mode="edit" order={o} canMoney={data.canMoney} idem={data.idem} result={form} />
{:else}
	<!-- Pesan persis dari kontrak 05-penjualan.md §5.2 (PATCH → 409 state_conflict). -->
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>Sales order yang sudah diajukan tidak dapat diubah.</span></p>
	<a href="/sales-orders/{o.id}">Kembali ke {o.number}</a>
{/if}
