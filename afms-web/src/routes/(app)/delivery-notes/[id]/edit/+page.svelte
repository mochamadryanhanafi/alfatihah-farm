<script lang="ts">
	import DeliveryForm from '#lib/dokumen/DeliveryForm.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const d = $derived(data.note);
</script>

<PageHeader title="Ubah {d.number}" subtitle="Surat Jalan" />

{#if data.editable}
	{#key data.idem}
		<DeliveryForm
			values={{
				date: d.date,
				type: d.type,
				customer_id: d.customer.id ?? '',
				destination: d.destination,
				purpose: d.purpose ?? '',
				origin_unit: d.origin_unit ?? '',
				destination_unit: d.destination_unit ?? '',
				driver_name: d.driver_name ?? '',
				vehicle: d.vehicle ?? '',
				plate_number: d.plate_number ?? '',
				note: d.note ?? ''
			}}
			initialRows={data.rows}
			invoiceRows={data.invoiceRows}
			invoiceId={data.invoiceId}
			invoiceNumber={d.invoice?.number}
			customer={d.invoice ? { id: d.customer.id ?? '', name: d.customer.name } : null}
			customers={data.customers}
			idem={data.idem}
			version={d.version}
			itemsLocked={data.itemsLocked}
			result={form}
			submitLabel="Simpan Perubahan"
			cancelHref="/delivery-notes/{d.id}"
		/>
	{/key}
{:else}
	<!-- Pesan persis dari kontrak 07 §6.13.6 (PATCH → 409 state_conflict). -->
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{d.status === 'void' ? 'Surat jalan sudah dibatalkan.' : 'Pengiriman sudah selesai, surat jalan tidak dapat diubah.'}</span>
	</p>
	<a href="/delivery-notes/{d.id}">Kembali ke {d.number}</a>
{/if}
