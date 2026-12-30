<script lang="ts">
	import { date, dateTime, weight } from '#lib/format/index';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import DetailLayout from '#lib/penjualan/DetailLayout.svelte';
	import InfoList from '#lib/penjualan/InfoList.svelte';
	import { DELIVERY_NOTE_TYPE, label, SHIPMENT_STATUS, signed } from '#lib/penjualan/labels';
	import ReceiveForm from '#lib/penjualan/ReceiveForm.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import ShipmentStepper from '#lib/penjualan/ShipmentStepper.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const s = $derived(data.shipment);
	// Server menolak status lain; tombol hanya untuk belum berangkat / dalam perjalanan.
	const canCancel = $derived(data.canCancel && !data.sample && ['not_departed', 'in_transit'].includes(s.status));
	const allowed = (a: string) => data.canManage && s.allowed_actions.includes(a);
	const received = $derived(s.status === 'received' || s.status === 'completed');
	const sw = (g: number | null) => (g === null ? '—' : g > 0 ? `+${weight(g)}` : weight(g));
	const diffTone = (g: number | null) => (g === null || g === 0 ? 'neutral' : 'warning');

	const columns: Column[] = [
		{ key: 'item', label: 'Item', min: '200px' },
		{ key: 'shipped', label: 'Dikirim', align: 'right' },
		{ key: 'received', label: 'Diterima', align: 'right' }
	];

	const info = $derived([
		{ label: 'Surat Jalan', ref: { base: '/delivery-notes', number: s.delivery_note.number, id: s.delivery_note.id, canOpen: s.delivery_note.can_open } },
		{ label: 'Jenis', text: label(DELIVERY_NOTE_TYPE, s.type) },
		{ label: 'Customer', text: s.customer_name },
		{ label: 'Tanggal Surat Jalan', text: date(s.date) },
		{ label: 'Tujuan', text: s.destination },
		{ label: 'Driver', text: s.driver_name },
		{ label: 'Kendaraan', text: s.vehicle },
		{ label: 'Nomor Polisi', text: s.plate_number },
		{ label: 'Invoice', ref: s.invoice ? { base: '/invoices', number: s.invoice.number, id: s.invoice.id, canOpen: s.invoice.can_open } : { base: '', number: null } },
		{ label: 'Sales Order', ref: s.sales_order ? { base: '/sales-orders', number: s.sales_order.number, id: s.sales_order.id, canOpen: s.sales_order.can_open } : { base: '', number: null } },
		{ label: 'Berangkat', text: s.departed_at ? dateTime(s.departed_at) : null },
		{ label: 'Diterima', text: s.received_at ? dateTime(s.received_at) : null },
		{ label: 'Penerima', text: s.recipient_name },
		{ label: 'Catatan Penerimaan', text: s.receive_note },
		{ label: 'Dibuat oleh', text: s.created_by?.name ?? '—' },
		{ label: 'Catatan', text: s.note }
	]);
</script>

<PageHeader title={s.number ?? s.delivery_note.number} subtitle={s.number ? `Pengiriman · Surat Jalan ${s.delivery_note.number}` : 'Pengiriman · belum berangkat'}>
	{#snippet actions()}
		<StatusBadge map={SHIPMENT_STATUS} value={s.status} />
		{#if data.canEditNote && s.delivery_note.id}<Button variant="secondary" href="/delivery-notes/{s.delivery_note.id}/edit">Ubah Surat Jalan</Button>{/if}
		{#if allowed('depart')}
			<ActionDialog
				name="depart"
				label="Berangkat"
				title="Tandai berangkat?"
				description="Stok cold storage dan ternak pada surat jalan ini akan dikeluarkan. Tindakan ini tidak dapat dibatalkan dari aplikasi."
				action="?/depart"
				confirmLabel="Tandai Berangkat"
			/>
		{/if}
		{#if allowed('receive')}
			<ActionDialog
				name="receive"
				label="Konfirmasi Diterima"
				title="Konfirmasi Diterima Customer"
				description="Isi penerimaan barang. Selisih tidak memblokir penyimpanan; server mencatatnya otomatis untuk ditindaklanjuti."
				action="?/receive"
				confirmLabel="Simpan Penerimaan"
				openInitially={data.openReceive}
			>
				{#snippet children({ errors })}
					<ReceiveForm items={s.items} {errors} />
				{/snippet}
			</ActionDialog>
		{/if}
		{#if allowed('complete')}
			<ActionDialog
				name="complete"
				label="Selesai"
				title="Selesaikan pengiriman?"
				description="Pengiriman ditutup. Tindakan ini tidak mengubah sales order."
				action="?/complete"
				confirmLabel="Selesai"
			/>
		{/if}
		{#if canCancel}
			<!-- TODO(design): teks modal Batalkan Pengiriman mengikuti kontrak 07 §6.13.6; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="cancel"
				label="Batalkan Pengiriman"
				triggerVariant="secondary"
				title="Batalkan pengiriman?"
				description={s.status === 'in_transit'
					? 'Surat jalan dibatalkan. Karena sudah berangkat, ternak, karkas, dan stok produk dikembalikan oleh server.'
					: 'Surat jalan dibatalkan.'}
				action="?/cancel"
				confirmLabel="Batalkan Pengiriman"
			/>
		{/if}
		<a class="back" href="/shipments">Kembali ke daftar</a>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Pengiriman" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}
{#if s.status === 'cancelled'}
	<p class="banner danger" role="status"><Icon name="circle-alert" size={20} /><span><strong>Pengiriman dibatalkan.</strong></span></p>
{/if}

<ShipmentStepper status={s.status} departedAt={s.departed_at} receivedAt={s.received_at} />

<DetailLayout>
	{#snippet left()}
		<Card>
			<h2 class="h">Informasi</h2>
			<InfoList rows={info} />
		</Card>
	{/snippet}
	{#snippet right()}
		<Card>
			<h2 class="h">Dikirim vs Diterima</h2>
			<div class="cmp">
				<div class="col">
					<h3>Dikirim</h3>
					<dl>
						<div><dt>Qty</dt><dd>{s.shipped_qty}</dd></div>
						<div><dt>Bobot</dt><dd>{weight(s.shipped_weight_g)}</dd></div>
					</dl>
				</div>
				<div class="col">
					<h3>Diterima</h3>
					{#if received}
						<dl>
							<div><dt>Qty</dt><dd>{s.received_qty ?? '—'}</dd></div>
							<div><dt>Bobot</dt><dd>{s.received_weight_g === null ? '—' : weight(s.received_weight_g)}</dd></div>
						</dl>
					{:else}
						<p class="muted">Belum diterima customer.</p>
					{/if}
				</div>
			</div>
			{#if received}
				<div class="diff">
					<strong>Selisih</strong>
					<Badge tone={diffTone(s.weight_diff_g)}>Qty {signed(s.qty_diff)}</Badge>
					<Badge tone={diffTone(s.weight_diff_g)}>Bobot {sw(s.weight_diff_g)}</Badge>
					{#if s.variance}<span class="muted">Dicatat sebagai {s.variance.number} untuk ditindaklanjuti.</span>{/if}
				</div>
			{/if}
		</Card>
		<Card pad={false}>
			<h2 class="h padded">Item Pengiriman</h2>
			<DataTable {columns} rows={s.items} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'item'}
						<strong>{r.title}</strong>
						{#if r.subtitle}<div class="muted">{r.subtitle}</div>{/if}
					{:else if c.key === 'shipped'}
						{r.shipped_qty} {r.unit} · {weight(r.shipped_weight_g)}
					{:else if r.received_qty === null}
						<span class="muted">—</span>
					{:else}
						<span class:diff-cell={r.is_different}>{r.received_qty} {r.unit} · {r.received_weight_g === null ? '—' : weight(r.received_weight_g)}</span>
						{#if r.is_different}<Badge tone="warning">berbeda</Badge>{/if}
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
	h3 {
		font: 600 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
		margin-bottom: 6px;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	.back {
		font: 500 14px/20px var(--font-sans);
		align-self: center;
	}
	.banner {
		margin: 0 0 12px;
	}
	.muted {
		margin: 0;
		color: var(--color-text-secondary);
		font-size: 13px;
		line-height: 18px;
	}
	.cmp {
		display: grid;
		gap: 16px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	dl {
		display: grid;
		gap: 8px;
		margin: 0;
	}
	dl div {
		display: flex;
		justify-content: space-between;
		gap: 12px;
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.diff {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px;
		margin-top: 16px;
		padding-top: 12px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.diff-cell {
		color: var(--color-warning);
		font-weight: 600;
	}
</style>
