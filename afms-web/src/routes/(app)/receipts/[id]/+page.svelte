<script lang="ts">
	import { date, rupiah } from '#lib/format/index';
	import DocLink from '#lib/sales-docs/DocLink.svelte';
	import InfoList from '#lib/sales-docs/InfoList.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import { docHref, docStatusTone, label, PAYMENT_METHOD_LABEL, RECEIPT_KIND_LABEL, RECEIPT_STATUS_LABEL } from '#lib/sales-docs/labels';
	import type { InvoicePayment } from '#lib/sales-docs/types';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const kw = $derived(data.receipt);
	const acts = $derived(kw.allowed_actions ?? []);

	const detail = $derived([
		{ label: 'Diterima Dari', value: kw.payer_name },
		{ label: 'Tanggal', value: date(kw.date) },
		{ label: 'Untuk Pembayaran', value: kw.purpose },
		{ label: 'Jenis', value: label(RECEIPT_KIND_LABEL, kw.kind) },
		{ label: 'Diterima oleh', value: kw.receiver.name }
	]);
	const refs = $derived([
		// Kwitansi per pembayaran (05 §3): tautan ke pembayaran penerbitnya. TODO(design): label baru.
		...(kw.payment ? [{ label: 'Pembayaran', value: kw.payment.number, href: kw.payment.can_open ? docHref('payment', kw.payment.id) : null }] : []),
		{ label: 'Invoice', value: kw.invoice.number, href: kw.invoice.can_open ? docHref('invoice', kw.invoice.id) : null },
		{ label: 'Sales Order', value: kw.sales_order?.number ?? null, href: kw.sales_order?.can_open ? docHref('sales-order', kw.sales_order.id) : null },
		{ label: 'Jatuh Tempo Invoice', value: date(kw.due_date) },
		...(kw.invoice_total_amount !== undefined ? [{ label: 'Total Invoice', value: rupiah(kw.invoice_total_amount) }] : []),
		...(kw.invoice_shipping_amount ? [{ label: 'Ongkir', value: rupiah(kw.invoice_shipping_amount) }] : [])
	]);

	const payCols = $derived<Column[]>([
		{ key: 'number', label: 'No. Pembayaran' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'method', label: 'Metode' },
		...(data.money ? ([{ key: 'amount', label: 'Nominal', align: 'right' }] as Column[]) : [])
	]);
</script>

<PageHeader title={kw.number} subtitle="Kwitansi · {kw.payer_name}">
	{#snippet actions()}
		<Badge tone={docStatusTone(kw.status)}>{label(RECEIPT_STATUS_LABEL, kw.status)}</Badge>
		{#if acts.includes('record_payment') && kw.invoice.id}<Button href="/payments/new?invoice_id={kw.invoice.id}">Catat Pembayaran</Button>{/if}
		{#if data.canDeliver}<Button href="/delivery-notes/new?invoice_id={kw.invoice.id}">Buat Surat Jalan</Button>{/if}
		{#if acts.includes('view_pdf')}<Button variant="secondary" file href="/receipts/{kw.id}/pdf">Cetak / PDF</Button>{/if}
		<Button variant="ghost" href="/receipts">Kembali</Button>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="kwitansi" />{/if}

<div class="stats">
	{#if kw.amount !== undefined}<StatCard label="Nominal Kwitansi" value={rupiah(kw.amount)} />{/if}
	<!-- Dua angka ini milik invoice (semua pembayaran), bukan kwitansi ini. TODO(design): label baru sejak kwitansi per pembayaran. -->
	{#if kw.paid_amount !== undefined}<StatCard label="Terbayar (Invoice)" value={rupiah(kw.paid_amount)} tone="success" />{/if}
	{#if kw.outstanding_amount !== undefined}
		<StatCard label="Sisa Tagihan Invoice" value={rupiah(kw.outstanding_amount)} tone={kw.outstanding_amount > 0 ? 'warning' : 'neutral'} />
	{/if}
	<StatCard label="Dicetak" value="{kw.print_count}×" />
</div>

<div class="two">
	<Card>
		<h2>Detail Kwitansi</h2>
		<InfoList rows={detail} />
	</Card>
	<Card>
		<h2>Referensi</h2>
		<InfoList rows={refs} />
	</Card>
</div>

<div class="gap">
	<Card pad={false}>
		<h2 class="pad">Riwayat Pembayaran</h2>
		{#if kw.payments.length === 0}
			<p class="none">Belum ada pembayaran.</p>
		{:else}
			<DataTable columns={payCols} rows={kw.payments} rowKey={(p: InvoicePayment) => p.number}>
				{#snippet cell(p: InvoicePayment, c)}
					{#if c.key === 'number'}<DocLink href={p.can_open ? docHref('payment', p.id) : null} text={p.number} />
					{:else if c.key === 'date'}{date(p.payment_date)}
					{:else if c.key === 'method'}{label(PAYMENT_METHOD_LABEL, p.method)}
					{:else if c.key === 'amount'}{#if p.amount !== undefined}{rupiah(p.amount)}{/if}
					{/if}
				{/snippet}
			</DataTable>
		{/if}
	</Card>
</div>

<div class="gap">
	<Card>
		<h2>Pratinjau Kwitansi</h2>
		<!-- TODO(design): pratinjau dokumen E-KWITANSI penuh (kop + kontak, 3 tanda tangan) menunggu data kop farm & templat; ini ringkasan dari field respons. -->
		<div class="preview" role="group" aria-label="Pratinjau kwitansi {kw.number}">
			<div class="ph"><strong>KWITANSI</strong><span>{kw.number} · {date(kw.date)}</span></div>
			<dl>
				<div><dt>Telah diterima dari</dt><dd>{kw.payer_name}</dd></div>
				<div><dt>Untuk pembayaran</dt><dd>{kw.purpose}</dd></div>
				{#if kw.amount !== undefined}<div><dt>Sejumlah</dt><dd class="amt">{rupiah(kw.amount)}</dd></div>{/if}
				{#if kw.amount_in_words}<div><dt>Terbilang</dt><dd><em>{kw.amount_in_words}</em></dd></div>{/if}
			</dl>
		</div>
	</Card>
</div>

<style>
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	.two {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	.gap {
		margin-top: 16px;
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	h2.pad {
		margin: 0;
		padding: 16px 20px 12px;
	}
	.none {
		margin: 0;
		padding: 0 20px 20px;
		color: var(--color-text-secondary);
	}
	.preview {
		display: grid;
		gap: 16px;
		padding: 20px;
		border: var(--border-width) dashed var(--color-warm-border);
		border-radius: var(--radius-control);
		background: var(--color-warm);
	}
	.ph {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
	}
	.ph strong {
		font: 700 18px/24px var(--font-sans);
		letter-spacing: 0.08em;
	}
	.preview dl {
		display: grid;
		gap: 12px;
		margin: 0;
	}
	.preview dt {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.preview dd {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	.preview em {
		font-style: normal;
	}
	.amt {
		font: 700 20px/28px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	@media (min-width: 960px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.two {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
