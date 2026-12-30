<script lang="ts">
	import { date, dateTime, rupiah, weight } from '#lib/format/index';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import ChillerCard from '#lib/penjualan/ChillerCard.svelte';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import DetailLayout from '#lib/penjualan/DetailLayout.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import DocumentFlow from '#lib/penjualan/DocumentFlow.svelte';
	import FeeWarning from '#lib/penjualan/FeeWarning.svelte';
	import { feeName, lowFeeMessages } from '#lib/penjualan/fees';
	import InfoList from '#lib/penjualan/InfoList.svelte';
	import { ITEM_TYPE, label, PRICE_BASIS, qtyText, SALE_TYPE, SALES_ORDER_STATUS } from '#lib/penjualan/labels';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { page as pg } from '$app/state';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const o = $derived(data.order);
	// Ubah: izin + status draft; bila server mengirim allowed_actions, harus memuat edit (kontrak §5.2).
	const canEdit = $derived(data.canManage && !data.sample && o.status === 'draft' && (o.allowed_actions.length === 0 || o.allowed_actions.includes('edit')));
	const allowed = (a: string) => data.canManage && o.allowed_actions.includes(a);
	const invoiceId = $derived(o.document_flow.invoice?.id);
	const createDeliveryHref = $derived(!data.sample && invoiceId && allowed('create_delivery_note') ? `/delivery-notes/new?invoice_id=${encodeURIComponent(invoiceId)}` : undefined);
	// Batal/Hapus draft belum ada di allowed_actions GET detail → digate izin sales.void + status dokumen; server tetap memvalidasi.
	const canCancel = $derived(data.canVoid && !data.sample && ['draft', 'proposed', 'processing'].includes(o.status));
	const canDelete = $derived(data.canVoid && !data.sample && o.status === 'draft' && !o.has_documents);

	const money = $derived(o.items.some((i) => i.subtotal_amount !== undefined || i.unit_price !== undefined));
	const columns = $derived<Column[]>([
		{ key: 'item', label: 'Item', min: '200px' },
		{ key: 'type', label: 'Jenis', hideOnMobile: true },
		{ key: 'qty', label: 'Qty', align: 'right' },
		{ key: 'weight', label: 'Bobot', align: 'right' },
		...(money ? [{ key: 'price', label: 'Harga', align: 'right' as const }, { key: 'subtotal', label: 'Subtotal', align: 'right' as const }] : [])
	]);

	// Biaya di bawah Rp 1.000 hanya diingatkan selama masih bisa diperbaiki di sales order ini.
	const lowFees = $derived(['draft', 'proposed'].includes(o.status) ? lowFeeMessages(o.extra_costs, data.chiller) : []);

	const info = $derived([
		{ label: 'Customer', ref: { base: '/customers', number: o.customer.name, id: o.customer.id, canOpen: o.customer.can_open } },
		{ label: 'Tanggal Order', text: date(o.order_date) },
		{ label: 'Jenis Penjualan', text: label(SALE_TYPE, o.sale_type) },
		{ label: 'PO Customer', text: o.customer_po },
		{ label: 'Batch Penjualan', text: o.sales_batch_number },
		{ label: 'Catatan', text: o.note },
		{ label: 'Dibuat oleh', text: o.created_by?.name ?? '—' },
		{ label: 'Dibuat', text: dateTime(o.created_at) },
		{ label: 'Diubah', text: dateTime(o.updated_at) },
		{ label: 'Dibatalkan', text: o.cancelled_at ? dateTime(o.cancelled_at) : undefined }
	]);
</script>

{#snippet feeWarnings()}
	{#each lowFees as m (m)}<FeeWarning message={m} />{/each}
{/snippet}

<PageHeader title={o.number} subtitle="Sales Order">
	{#snippet actions()}
		<StatusBadge map={SALES_ORDER_STATUS} value={o.status} />
		{#if canEdit}
			<Button variant="secondary" href="/sales-orders/{o.id}/edit">Ubah</Button>
		{/if}
		{#if createDeliveryHref}<Button href={createDeliveryHref}>Buat Surat Jalan</Button>{/if}
		{#if allowed('propose')}
			<ActionDialog
				name="propose"
				label="Ajukan"
				triggerVariant="secondary"
				title="Ajukan sales order?"
				description="Status berubah menjadi Diajukan. Belum ada dokumen yang dibuat."
				action="?/propose"
				confirmLabel="Ajukan"
			/>
		{/if}
		{#if allowed('submit')}
			<!-- TODO(design): teks dialog Submit disesuaikan dengan aturan kwitansi per pembayaran (05 §3); kalimat persisnya belum ada di DESIGN.md. -->
			<ActionDialog
				name="submit"
				label="Submit Sales Order"
				title="Submit sales order?"
				description="Nota Timbang dan Invoice akan dibuat otomatis; Kwitansi terbit saat pembayaran dicatat. Setelah di-submit, sales order tidak dapat diubah."
				action="?/submit"
				confirmLabel="Submit Sales Order"
				children={lowFees.length ? feeWarnings : undefined}
			/>
		{/if}
		{#if canCancel}
			<!-- TODO(design): teks dialog Batalkan Sales Order mengikuti kontrak 07 §6.13.1; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="cancel"
				label="Batalkan Sales Order"
				triggerVariant="secondary"
				title="Batalkan sales order?"
				description={o.status === 'processing'
					? 'Nota Timbang, Invoice, Kwitansi, dan Surat Jalan turunannya ikut dibatalkan; stok, ternak, dan pendapatan dipulihkan oleh server.'
					: 'Kunci ternak/karkas dan reservasi stok dilepas. Dokumen dibatalkan, tidak dihapus.'}
				action="?/cancel"
				confirmLabel="Batalkan Sales Order"
				version={o.version}
			/>
		{/if}
		{#if canDelete}
			<ActionDialog
				name="delete"
				label="Hapus Draft"
				triggerVariant="ghost"
				variant="danger"
				title="Hapus draft sales order?"
				description="Draft dihapus; nomornya tidak dipakai ulang. Hanya sales order draft yang belum punya dokumen yang dapat dihapus."
				action="?/delete"
				confirmLabel="Hapus Draft"
				hidden={{ version: String(o.version) }}
			/>
		{/if}
		{#if allowed('complete')}
			<ActionDialog
				name="complete"
				label="Selesaikan Sales Order"
				title="Selesaikan sales order?"
				description="Semua invoice lunas dan barang terkirim. Status berubah menjadi Selesai."
				action="?/complete"
				confirmLabel="Selesaikan Sales Order"
			/>
		{/if}
		<a class="back" href="/sales-orders">Kembali ke daftar</a>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Sales Order" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}
{#if pg.url.searchParams.get('disimpan')}
	<!-- TODO(design): teks sukses simpan sales order belum ada di DESIGN.md. -->
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{pg.url.searchParams.get('disimpan') === 'submit' ? 'Sales order di-submit. Nota Timbang dan Invoice dibuat otomatis.' : pg.url.searchParams.get('disimpan') === 'propose' ? 'Sales order disimpan dan diajukan.' : 'Sales order disimpan.'}</span></p>
{/if}
{#if o.submitted_at}
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Dokumen dibuat otomatis pada {dateTime(o.submitted_at)}.</span></p>
{/if}

<DetailLayout>
	{#snippet stats()}
		<StatCard label="Jumlah Ekor/Qty" value={qtyText(o.total_qty, o.qty_unit)} />
		<StatCard label="Total Bobot" value={o.total_weight_g > 0 ? weight(o.total_weight_g) : '—'} sub={o.has_weight_override ? 'bobot saat transaksi' : undefined} />
		<StatCard
			label="Harga"
			value={label(PRICE_BASIS, o.price_basis)}
			sub={o.base_price === undefined ? undefined : o.base_price === null ? 'Harga bawaan' : rupiah(o.base_price)}
		/>
		{#if o.total_amount !== undefined}<StatCard label="Total Order" value={rupiah(o.total_amount)} />{/if}
	{/snippet}
	{#snippet left()}
		<Card>
			<h2 class="h">Informasi</h2>
			<InfoList rows={info} />
		</Card>
		<Card>
			<h2 class="h">Alur Dokumen</h2>
			<DocumentFlow order={o} flow={o.document_flow} {createDeliveryHref} />
		</Card>
		{#if !data.sample}
			<ChillerCard chiller={data.chiller} loadError={data.chillerError} canEdit={data.canEditChiller} version={o.version} hasInvoice={Boolean(o.document_flow.invoice)} />
		{/if}
	{/snippet}
	{#snippet right()}
		<Card pad={false}>
			<h2 class="h padded">Item Pesanan</h2>
			<DataTable {columns} rows={o.items} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'item'}
						{#if r.livestock}
							<DocLink base="/animals" number={r.title} id={r.livestock.id} canOpen={r.livestock.can_open} />
						{:else}
							<strong>{r.title}</strong>
						{/if}
						{#if r.subtitle}<div class="muted">{r.subtitle}</div>{/if}
						{#if r.expires_on}<div class="muted">Kedaluwarsa {date(r.expires_on)}</div>{/if}
					{:else if c.key === 'type'}
						{label(ITEM_TYPE, r.type)}
					{:else if c.key === 'qty'}
						{r.qty} {r.unit}
					{:else if c.key === 'weight'}
						{#if r.weight_g === null}—{:else}{weight(r.weight_g)}{/if}
						{#if r.is_weight_overridden && r.last_weight_g !== null}<div class="muted">terakhir {weight(r.last_weight_g)}</div>{/if}
					{:else if c.key === 'price'}
						{#if r.unit_price === undefined}—{:else}{rupiah(r.unit_price)} / {r.price_unit}{/if}
					{:else}
						{r.subtotal_amount === undefined ? '—' : rupiah(r.subtotal_amount)}
					{/if}
				{/snippet}
			</DataTable>
			{#if o.subtotal_amount !== undefined}
				<dl class="totals">
					<div><dt>Subtotal produk</dt><dd>{rupiah(o.subtotal_amount)}</dd></div>
					{#each o.extra_costs ?? [] as x (x.kind)}
						<div>
							<dt>{feeName(x.kind, x.note)}</dt>
							<dd>{x.amount === undefined ? '—' : rupiah(x.amount)}</dd>
						</div>
					{/each}
					{#if o.total_amount !== undefined}<div class="grand"><dt>Total</dt><dd>{rupiah(o.total_amount)}</dd></div>{/if}
				</dl>
				{#if lowFees.length}<div class="fee-warn">{@render feeWarnings()}</div>{/if}
			{/if}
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
	.totals {
		display: grid;
		gap: 6px;
		margin: 0;
		padding: 12px 16px;
		justify-items: end;
	}
	.totals div {
		display: flex;
		gap: 24px;
		justify-content: space-between;
		width: min(100%, 360px);
	}
	.totals dt {
		color: var(--color-text-secondary);
	}
	.totals dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	.fee-warn {
		display: grid;
		gap: 6px;
		justify-items: end;
		padding: 0 16px 12px;
	}
	.grand {
		padding-top: 6px;
		border-top: var(--border-width) solid var(--color-border);
		font-weight: 700;
	}
	.grand dt {
		color: var(--color-text);
	}
</style>
