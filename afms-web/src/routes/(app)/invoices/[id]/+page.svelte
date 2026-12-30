<script lang="ts">
	import { date, dateTime, rupiah, weight } from '#lib/format/index';
	import FeeWarning from '#lib/penjualan/FeeWarning.svelte';
	import { feeName, lowFeeMessages } from '#lib/penjualan/fees';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import DocLink from '#lib/sales-docs/DocLink.svelte';
	import InfoList from '#lib/sales-docs/InfoList.svelte';
	import ReviseDialog from '#lib/sales-docs/ReviseDialog.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import {
		docHref,
		docStatusTone,
		INVOICE_STATUS_LABEL,
		label,
		PAYMENT_METHOD_LABEL,
		RECEIPT_STATUS_LABEL,
		SALE_TYPE_LABEL
	} from '#lib/sales-docs/labels';
	import type { InvoiceItem, InvoicePayment } from '#lib/sales-docs/types';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const inv = $derived(data.invoice);
	const acts = $derived(inv.allowed_actions ?? []);
	// Revisi/Void belum ada di allowed_actions GET detail → izin + status dokumen; server tetap memvalidasi.
	const canRevise = $derived(data.canRevise && !data.sample && ['unpaid', 'partially_paid', 'overdue'].includes(inv.status));
	// Biaya di bawah Rp 1.000 hanya diingatkan bila masih bisa diperbaiki lewat Revisi Invoice.
	const lowFees = $derived(canRevise ? lowFeeMessages(inv.extra_costs) : []);
	// Barang belum punya surat jalan terbit (yang batal boleh diganti); server tetap memvalidasi.
	const canDeliver = $derived(
		data.canDeliver && !data.sample && inv.status !== 'cancelled' && (!inv.delivery_note || inv.delivery_note.status === 'void') && !['aqiqah_service', 'fertilizer'].includes(inv.sale_type)
	);
	const canVoid = $derived(data.canVoid && !data.sample && inv.status !== 'cancelled' && inv.payments.length === 0);
	// Harga satuan baris hanya dapat direvisi bila API mengirim id baris (belum di kontrak 05 §4.6).
	const reviseKey = $derived(JSON.stringify([inv.due_date, inv.customer_po, inv.ship_date, inv.ship_address, inv.extra_costs, inv.items.map((i) => [i.id, i.unit_price]), inv.version]));

	const info = $derived([
		{ label: 'Customer', value: inv.customer.name, href: inv.customer.can_open ? docHref('customer', inv.customer.id) : null },
		{ label: 'Tanggal Invoice', value: date(inv.invoice_date) },
		{ label: 'Jatuh Tempo', value: date(inv.due_date) },
		{ label: 'Termin', value: `${inv.term_days} hari` },
		{ label: 'PO Customer', value: inv.customer_po },
		{ label: 'Jenis Penjualan', value: label(SALE_TYPE_LABEL, inv.sale_type) },
		{ label: 'Tanggal Kirim', value: inv.ship_date ? date(inv.ship_date) : null },
		{ label: 'Alamat Kirim', value: inv.ship_address },
		{ label: 'Diterbitkan', value: dateTime(inv.issued_at) },
		{ label: 'Dibuat oleh', value: inv.created_by?.name ?? '—' }
	]);

	const related = $derived(
		[
			{ title: 'Sales Order', ref: inv.sales_order, kind: 'sales-order' },
			{ title: 'Nota Timbang', ref: inv.weigh_note, kind: 'weigh-note' },
			{ title: 'Kwitansi', ref: inv.receipt, kind: 'receipt' },
			{ title: 'Surat Jalan', ref: inv.delivery_note, kind: 'delivery-note' },
			{ title: 'Pengiriman', ref: inv.shipment, kind: 'shipment' }
		] as const
	);

	const itemCols = $derived<Column[]>([
		{ key: 'seq', label: 'No.' },
		{ key: 'item', label: 'Item' },
		{ key: 'qty', label: 'Jumlah', align: 'right' },
		{ key: 'weight', label: 'Bobot', align: 'right', hideOnMobile: true },
		...(data.money
			? ([
					{ key: 'price', label: 'Harga', align: 'right', hideOnMobile: true },
					{ key: 'subtotal', label: 'Subtotal', align: 'right' }
				] as Column[])
			: [])
	]);
	const payCols: Column[] = [
		{ key: 'number', label: 'No. Pembayaran' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'method', label: 'Metode' },
		{ key: 'ref', label: 'Referensi', hideOnMobile: true },
		{ key: 'amount', label: 'Nominal', align: 'right' },
		{ key: 'receipt', label: 'Kwitansi' }
	];
	const payColsShown = $derived(data.money ? payCols : payCols.filter((c) => c.key !== 'amount'));
</script>

<PageHeader title={inv.number} subtitle="Invoice · {inv.customer.name}">
	{#snippet actions()}
		<Badge tone={docStatusTone(inv.status)}>{label(INVOICE_STATUS_LABEL, inv.status)}</Badge>
		{#if acts.includes('record_payment')}<Button href="/payments/new?invoice_id={inv.id}">Catat Pembayaran</Button>{/if}
		{#if canDeliver}<Button variant="secondary" href="/delivery-notes/new?invoice_id={inv.id}">Buat Surat Jalan</Button>{/if}
		{#if acts.includes('view_pdf')}<Button variant="secondary" file href="/invoices/{inv.id}/pdf">Cetak / PDF</Button>{/if}
		{#if canRevise}
			{#key reviseKey}<ReviseDialog {inv} canEditPrices={data.money} />{/key}
		{/if}
		{#if canVoid}
			<!-- TODO(design): teks modal Void Invoice mengikuti kontrak 07 §6.13.3; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="void"
				label="Batalkan Invoice"
				triggerVariant="secondary"
				title="Batalkan invoice?"
				description="Invoice dibatalkan dan kwitansinya ikut dibatalkan; pendapatan sumber dibalik dan piutang customer dihitung ulang oleh server. Sales order, nota timbang, surat jalan, dan pengiriman tidak ikut dibatalkan."
				action="?/void"
				confirmLabel="Batalkan Invoice"
				version={inv.version}
			/>
		{/if}
		<Button variant="ghost" href="/invoices">Kembali</Button>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="invoice" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}

{#if inv.cancellation}
	<!-- TODO(design): teks banner pembatalan invoice -->
	<p class="banner danger" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Invoice dibatalkan</strong> oleh {inv.cancellation.by.name} pada {dateTime(inv.cancellation.at)}. Alasan: {inv.cancellation.reason}</span>
	</p>
{/if}

<div class="stats">
	{#if inv.total_amount !== undefined}<StatCard label="Total Invoice" value={rupiah(inv.total_amount)} />{/if}
	{#if inv.paid_amount !== undefined}<StatCard label="Terbayar" value={rupiah(inv.paid_amount)} tone="success" />{/if}
	{#if inv.outstanding_amount !== undefined}
		<StatCard label="Sisa Tagihan" value={rupiah(inv.outstanding_amount)} tone={inv.outstanding_amount > 0 ? 'warning' : 'neutral'} />
	{/if}
	<StatCard
		label="Jatuh Tempo"
		value={date(inv.due_date)}
		sub={inv.overdue_days > 0 ? `Terlambat ${inv.overdue_days} hari` : `Termin ${inv.term_days} hari`}
		tone={inv.overdue_days > 0 ? 'danger' : 'neutral'}
	/>
</div>

<div class="cols">
	<div class="left">
		<Card>
			<h2>Informasi</h2>
			<InfoList rows={info} />
		</Card>
		<Card>
			<h2>Dokumen Terkait</h2>
			<ul class="refs">
				{#each related as r (r.title)}
					{#if r.ref}
						<li>
							<span class="rl">{r.title}</span>
							<DocLink href={r.ref.can_open ? docHref(r.kind, r.ref.id) : null} text={r.ref.number} />
							{#if r.ref.status && r.kind === 'receipt'}<Badge tone={docStatusTone(r.ref.status)}>{label(RECEIPT_STATUS_LABEL, r.ref.status)}</Badge>{/if}
						</li>
					{/if}
				{/each}
			</ul>
		</Card>
	</div>

	<div class="right">
		<Card pad={false}>
			<h2 class="pad">Item</h2>
			<DataTable columns={itemCols} rows={inv.items} rowKey={(i: InvoiceItem) => String(i.seq)}>
				{#snippet cell(i: InvoiceItem, c)}
					{#if c.key === 'seq'}{i.seq}
					{:else if c.key === 'item'}<strong>{i.title}</strong>{#if i.subtitle}<br /><span class="muted">{i.subtitle}</span>{/if}
					{:else if c.key === 'qty'}{i.qty} {i.unit}
					{:else if c.key === 'weight'}{i.weight_g !== null ? weight(i.weight_g) : '—'}
					{:else if c.key === 'price'}{#if i.unit_price !== undefined}{rupiah(i.unit_price)}{#if i.price_unit} / {i.price_unit}{/if}{/if}
					{:else if c.key === 'subtotal'}{#if i.subtotal_amount !== undefined}{rupiah(i.subtotal_amount)}{/if}
					{/if}
				{/snippet}
			</DataTable>
			{#if inv.total_amount !== undefined}
				<dl class="totals">
					{#if inv.subtotal_amount !== undefined}<div><dt>Subtotal</dt><dd>{rupiah(inv.subtotal_amount)}</dd></div>{/if}
					{#each inv.extra_costs ?? [] as x, idx (idx)}
						<div><dt>{feeName(x.kind, x.note)}</dt><dd>{rupiah(x.amount)}</dd></div>
					{/each}
					<div class="grand"><dt>Total</dt><dd>{rupiah(inv.total_amount)}</dd></div>
					{#if inv.overpaid_amount}<div><dt>Kelebihan bayar</dt><dd>{rupiah(inv.overpaid_amount)}</dd></div>{/if}
				</dl>
				{#if lowFees.length}<div class="fee-warn">{#each lowFees as m (m)}<FeeWarning message={m} />{/each}</div>{/if}
				{#if inv.amount_in_words}<p class="words"><span class="muted">Terbilang:</span> <em>{inv.amount_in_words}</em></p>{/if}
			{/if}
		</Card>

		<Card pad={false}>
			<h2 class="pad">Riwayat Pembayaran</h2>
			{#if inv.payments.length === 0}
				<p class="none">Belum ada pembayaran.</p>
			{:else}
				<DataTable columns={payColsShown} rows={inv.payments} rowKey={(p: InvoicePayment) => p.number}>
					{#snippet cell(p: InvoicePayment, c)}
						{#if c.key === 'number'}<DocLink href={p.can_open ? docHref('payment', p.id) : null} text={p.number} />
						{:else if c.key === 'date'}{date(p.payment_date)}
						{:else if c.key === 'method'}{label(PAYMENT_METHOD_LABEL, p.method)}
						{:else if c.key === 'ref'}{p.reference_number ?? '—'}
						{:else if c.key === 'amount'}{#if p.amount !== undefined}{rupiah(p.amount)}{/if}
						{:else if c.key === 'receipt'}{#if p.receipt}<DocLink href={p.receipt.can_open ? docHref('receipt', p.receipt.id) : null} text={p.receipt.number} />{/if}
						{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
	</div>
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	.cols {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	.left,
	.right {
		display: grid;
		gap: 16px;
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	h2.pad {
		margin: 0;
		padding: 16px 20px 12px;
	}
	.refs {
		display: grid;
		gap: 10px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.refs li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
	}
	.rl {
		min-width: 100px;
		color: var(--color-text-secondary);
	}
	.muted {
		color: var(--color-text-secondary);
	}
	.none {
		margin: 0;
		padding: 0 20px 20px;
		color: var(--color-text-secondary);
	}
	.totals {
		display: grid;
		gap: 6px;
		margin: 0;
		padding: 16px 20px 8px;
		font: 400 14px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.totals div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
	}
	.totals dd {
		margin: 0;
	}
	.grand {
		padding-top: 8px;
		border-top: var(--border-width) solid var(--color-border);
		font-weight: 700;
	}
	.fee-warn {
		display: grid;
		gap: 6px;
		padding: 0 20px 8px;
	}
	.words {
		margin: 0;
		padding: 0 20px 16px;
		font: 400 14px/20px var(--font-sans);
	}
	.words em {
		font-style: normal;
	}
	@media (min-width: 960px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.cols {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
</style>
