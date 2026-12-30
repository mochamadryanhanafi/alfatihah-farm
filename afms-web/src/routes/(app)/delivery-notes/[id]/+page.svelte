<script lang="ts">
	import { page } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import DetailLayout from '#lib/penjualan/DetailLayout.svelte';
	import InfoList from '#lib/penjualan/InfoList.svelte';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import { DELIVERY_NOTE_STATUS, DELIVERY_NOTE_TYPE, label, SHIPMENT_STATUS } from '#lib/penjualan/labels';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const d = $derived(data.note);
	// Server menolak bila pengiriman sudah berangkat; tombol hanya untuk surat jalan terbit yang pengirimannya belum berangkat.
	const canVoid = $derived(data.canVoid && !data.sample && d.status === 'issued' && d.shipment_status === 'not_departed');
	const canDepart = $derived(data.canShip && d.allowed_actions.includes('depart'));

	const columns: Column[] = [
		{ key: 'seq', label: 'No.' },
		{ key: 'item', label: 'Item', min: '200px' },
		{ key: 'qty', label: 'Jumlah', align: 'right' },
		{ key: 'weight', label: 'Bobot', align: 'right' },
		{ key: 'note', label: 'Keterangan' }
	];

	const info = $derived([
		{ label: 'Jenis', text: label(DELIVERY_NOTE_TYPE, d.type) },
		{ label: 'Tanggal', text: date(d.date) },
		{ label: 'Customer', ref: { base: '/customers', number: d.customer.name, id: d.customer.id, canOpen: d.customer.can_open } },
		{ label: 'Tujuan / Alamat Kirim', text: d.destination },
		{ label: 'Keperluan', text: d.purpose },
		{ label: 'Unit Asal', text: d.origin_unit },
		{ label: 'Unit Tujuan', text: d.destination_unit },
		{ label: 'Driver', text: d.driver_name },
		{ label: 'Akomodasi', text: d.vehicle },
		{ label: 'Nomor Polisi', text: d.plate_number },
		{ label: 'Invoice', ref: d.invoice ? { base: '/invoices', number: d.invoice.number, id: d.invoice.id, canOpen: d.invoice.can_open } : { base: '', number: null } },
		{ label: 'Sales Order', ref: d.sales_order ? { base: '/sales-orders', number: d.sales_order.number, id: d.sales_order.id, canOpen: d.sales_order.can_open } : { base: '', number: null } },
		{ label: 'Pengiriman', ref: d.shipment ? { base: '/shipments', number: d.shipment.number ?? 'Belum berangkat', id: d.shipment.number ? d.shipment.id : undefined, canOpen: d.shipment.can_open } : { base: '', number: null } },
		{ label: 'Dibuat oleh', text: d.created_by?.name ?? '—' },
		{ label: 'Catatan', text: d.note }
	]);
</script>

<PageHeader title={d.number} subtitle="Surat Jalan">
	{#snippet actions()}
		<StatusBadge map={DELIVERY_NOTE_STATUS} value={d.status} />
		{#if d.shipment_status}<StatusBadge map={SHIPMENT_STATUS} value={d.shipment_status} />{/if}
		{#if !data.sample && d.allowed_actions.includes('view_pdf')}<Button variant="secondary" file href="/delivery-notes/{d.id}/pdf">Cetak / PDF</Button>{/if}
		{#if !data.sample && d.allowed_actions.includes('edit')}<Button variant="secondary" href="/delivery-notes/{d.id}/edit">Ubah</Button>{/if}
		{#if canDepart}
			<ActionDialog
				name="depart"
				label="Berangkat"
				title="Tandai berangkat?"
				description="Stok cold storage dan ternak yang ada di surat jalan ini akan dikeluarkan. Tindakan ini tidak dapat dibatalkan dari aplikasi."
				action="?/depart"
				confirmLabel="Tandai Berangkat"
			/>
		{/if}
		{#if canVoid}
			<!-- TODO(design): teks dialog Void Surat Jalan mengikuti kontrak 07 §6.13.6; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="void"
				label="Batalkan Surat Jalan"
				triggerVariant="secondary"
				title="Batalkan surat jalan?"
				description="Pengiriman dibatalkan dan barang dilepas sehingga dapat dimasukkan ke surat jalan baru."
				action="?/void"
				confirmLabel="Batalkan Surat Jalan"
			/>
		{/if}
		<a class="back" href="/delivery-notes">Kembali ke daftar</a>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Surat Jalan" />{/if}
{#if page.url.searchParams.get('dibuat') === '1'}
	<!-- TODO(design): kalimat sukses belum ada di DESIGN.md §9.7. -->
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Surat jalan {d.number} dibuat. Pengiriman berstatus Belum Berangkat.</span></p>
{/if}
{#if page.url.searchParams.get('diubah') === '1'}
	<!-- TODO(design): kalimat sukses belum ada di DESIGN.md §9.7. -->
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Surat jalan {d.number} diperbarui. Cetak ulang bila sudah pernah dicetak.</span></p>
{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}
{#if d.status === 'void'}
	<p class="banner danger" role="status"><Icon name="circle-alert" size={20} /><span><strong>Surat jalan dibatalkan.</strong> {d.void_reason ?? ''}</span></p>
{/if}

<DetailLayout>
	{#snippet stats()}
		<StatCard label="Jumlah Baris" value={String(d.line_count)} />
		<StatCard label="Jumlah Total" value={d.total_qty} />
		<StatCard label="Total Bobot" value={d.total_weight_g > 0 ? weight(d.total_weight_g) : '—'} />
	{/snippet}
	{#snippet left()}
		<Card>
			<h2 class="h">Informasi</h2>
			<InfoList rows={info} />
		</Card>
	{/snippet}
	{#snippet right()}
		<Card pad={false}>
			<h2 class="h padded">Item Barang</h2>
			<DataTable {columns} rows={d.items} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'seq'}
						{r.seq}
					{:else if c.key === 'item'}
						<strong>{r.title}</strong>
						{#if r.subtitle}<div class="muted">{r.subtitle}</div>{/if}
					{:else if c.key === 'qty'}
						{r.qty} {r.unit}
					{:else if c.key === 'weight'}
						{r.weight_g === null ? '—' : weight(r.weight_g)}
					{:else}
						{r.note ?? '—'}
					{/if}
				{/snippet}
			</DataTable>
		</Card>
	{/snippet}
</DetailLayout>

<style>
	.h {
		font: 600 16px/24px var(--font-sans);
		margin-bottom: 12px;
	}
	.h.padded {
		padding: 16px 16px 0;
	}
	.back {
		font: 500 14px/20px var(--font-sans);
		align-self: center;
	}
	.banner {
		margin: 0 0 12px;
	}
	.muted {
		color: var(--color-text-secondary);
		font-size: 13px;
		line-height: 18px;
	}
</style>
