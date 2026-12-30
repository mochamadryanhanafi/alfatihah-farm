<script lang="ts">
	import DeliveryForm from '#lib/dokumen/DeliveryForm.svelte';
	import Field from '#lib/penjualan/Field.svelte';
	import { INVOICE_STATUS_LABEL, label } from '#lib/sales-docs/labels';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const pre = $derived(data.prefill);
	const fromInvoice = $derived(Boolean(data.prefill));
	// Memilih invoice hanya mengganti query, komponennya tetap: samakan pilihan dengan data yang baru dimuat.
	// Isi formulirnya sendiri dibuat ulang oleh {#key data.idem}.
	let invoicePick = $derived(data.invoiceParam);
</script>

<PageHeader title="Buat Surat Jalan" subtitle="Dokumen pengantar barang ke customer. Nomor surat jalan dan pengiriman dibuat otomatis.">
	{#snippet actions()}<Button variant="ghost" href="/delivery-notes">Batal</Button>{/snippet}
</PageHeader>

{#if data.prefillError}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.prefillError}</span></p>
{/if}

<Card>
	<h2 class="sec">Sumber Surat Jalan</h2>
	<!-- TODO(design): bentuk pemilih sumber (mandiri / dari invoice) belum ada di DESIGN.md §9.7; dua mode mengikuti kontrak 05 §5.6. -->
	<form class="src" method="GET" action="/delivery-notes/new">
		{#if data.invoices.length > 0 || fromInvoice}
			<Field label="Invoice" id="f-invoice_pick" hint={fromInvoice ? 'Item dan data customer diambil dari invoice ini.' : 'Pilih invoice: ternak dan barangnya langsung terisi.'}>
				<!-- Langsung dimuat saat dipilih: pilihan yang belum diterapkan dulu tersimpan diam-diam sebagai surat jalan mandiri. -->
				<select id="f-invoice_pick" name="invoice_id" bind:value={invoicePick} onchange={(e) => e.currentTarget.form?.requestSubmit()}>
					<option value="">Pilih invoice</option>
					{#if fromInvoice && pre && !data.invoices.some((i) => i.id === data.invoiceParam)}<option value={data.invoiceParam}>{pre.invoice.number}</option>{/if}
					{#each data.invoices as i (i.id)}<option value={i.id}>{i.label} · {i.customer_name} · {label(INVOICE_STATUS_LABEL, i.status)}</option>{/each}
				</select>
			</Field>
			<noscript><Button type="submit" variant="secondary">Gunakan Invoice</Button></noscript>
		{:else}
			<p class="hint">Tidak ada invoice yang menunggu surat jalan.</p>
		{/if}
	</form>
	{#if !fromInvoice && !data.standalone}
		<div class="alt"><Button variant="ghost" href="/delivery-notes/new?mode=mandiri">Buat tanpa invoice (mandiri)</Button></div>
	{/if}
	{#if data.standalone}
		<!-- TODO(design): peringatan surat jalan mandiri belum ada di DESIGN.md. -->
		<p class="banner info standalone"><Icon name="circle-alert" size={20} /><span><strong>Surat jalan mandiri tidak terhubung ke Sales Order.</strong> Ternak dan stok tidak keluar, dan Sales Order tidak bisa diselesaikan. Kalau barang ini dari penjualan, pilih invoicenya di atas.</span></p>
	{/if}
</Card>

{#if fromInvoice || data.standalone}
{#key data.idem}
<DeliveryForm
	values={{ type: pre?.type ?? '', purpose: pre?.purpose ?? '', destination: pre?.destination ?? '', origin_unit: pre?.origin_unit ?? '', destination_unit: pre?.destination_unit ?? '' }}
	initialRows={data.rows}
	invoiceRows={data.rows}
	invoiceId={data.invoiceParam}
	invoiceNumber={pre?.invoice.number}
	customer={pre?.customer}
	customers={data.customers}
	idem={data.idem}
	result={form}
	submitLabel="Simpan Surat Jalan"
	cancelHref="/delivery-notes"
/>
{/key}
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.sec {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.src {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		align-items: end;
	}
	.src :global(.pf) {
		flex: 1 1 320px;
	}
	.alt {
		margin-top: 8px;
	}
	.standalone {
		margin: 12px 0 0;
	}
	.hint {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
		margin: 0;
	}
</style>
