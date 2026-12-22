<script lang="ts">
	import { date, dateTime, rupiah } from '#lib/format/index';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import InfoList from '#lib/sales-docs/InfoList.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import {
		docHref,
		docStatusTone,
		INVOICE_STATUS_LABEL,
		label,
		PAYMENT_METHOD_LABEL,
		PAYMENT_OUTCOME_LABEL,
		PAYMENT_STATUS_LABEL,
		RECEIPT_STATUS_LABEL
	} from '#lib/sales-docs/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const p = $derived(data.payment);
	const acts = $derived(p.allowed_actions ?? []);

	const detail = $derived([
		{ label: 'Tanggal Bayar', value: date(p.payment_date) },
		{ label: 'Customer', value: p.customer.name, href: p.customer.can_open ? docHref('customer', p.customer.id) : null },
		{ label: 'Metode', value: label(PAYMENT_METHOD_LABEL, p.method) },
		...(p.amount !== undefined ? [{ label: 'Nominal Diterima', value: rupiah(p.amount) }] : []),
		...(p.amount_in_words ? [{ label: 'Terbilang', value: p.amount_in_words }] : []),
		{ label: 'Rekening Tujuan', value: p.bank_account },
		{ label: 'No. Referensi', value: p.reference_number },
		{ label: 'Catatan', value: p.note },
		{ label: 'Diterima oleh', value: p.received_by.name },
		{ label: 'Hasil', value: label(PAYMENT_OUTCOME_LABEL, p.outcome) }
	]);
	const invoiceInfo = $derived([
		{ label: 'No. Invoice', value: p.invoice.number, href: p.invoice.can_open ? docHref('invoice', p.invoice.id) : null },
		...(p.invoice.status ? [{ label: 'Status Invoice', value: label(INVOICE_STATUS_LABEL, p.invoice.status) }] : []),
		...(p.invoice_summary
			? [
					{ label: 'Total Invoice', value: rupiah(p.invoice_summary.total_amount) },
					{ label: 'Sudah Dibayar', value: rupiah(p.invoice_summary.paid_amount) },
					{ label: 'Sisa Tagihan', value: rupiah(p.invoice_summary.outstanding_amount) }
				]
			: []),
		{ label: 'No. Kwitansi', value: p.receipt?.number ?? null, href: p.receipt?.can_open ? docHref('receipt', p.receipt.id) : null },
		...(p.receipt?.status ? [{ label: 'Status Kwitansi', value: label(RECEIPT_STATUS_LABEL, p.receipt.status) }] : [])
	]);
</script>

<PageHeader title={p.number} subtitle="Pembayaran · {p.customer.name}">
	{#snippet actions()}
		{#if p.status !== 'posted'}<Badge tone={docStatusTone(p.status)}>{label(PAYMENT_STATUS_LABEL, p.status)}</Badge>{/if}
		{#if acts.includes('record_next_payment') && p.invoice.id}<Button href="/payments/new?invoice_id={p.invoice.id}">Catat Pembayaran Berikutnya</Button>{/if}
		{#if acts.includes('view_receipt_pdf') && p.receipt?.can_open && p.receipt.id}<Button variant="secondary" file href="/receipts/{p.receipt.id}/pdf">Cetak Kwitansi</Button>{/if}
		{#if data.canVoid && !data.sample && p.status === 'posted'}
			<!-- TODO(design): teks modal Void pembayaran mengikuti kontrak 07 §6.13.5; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="void"
				label="Batalkan Pembayaran"
				triggerVariant="secondary"
				title="Batalkan pembayaran?"
				description="Nominal ini tidak lagi dihitung sebagai terbayar. Status invoice dihitung ulang oleh server dan kwitansi pembayaran ini ikut dibatalkan; bukti bayar tetap tersimpan."
				action="?/void"
				confirmLabel="Batalkan Pembayaran"
			/>
		{/if}
		<Button variant="ghost" href="/payments">Kembali</Button>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="pembayaran" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'} ok" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}

{#if data.justSaved}
	<!-- Teks toast dari 05-penjualan.md §5.7: disusun dari status kwitansi + invoice respons. -->
	<p class="banner info ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span>
			Pembayaran tersimpan.{#if p.receipt?.status} Kwitansi {p.receipt.number} menjadi {label(RECEIPT_STATUS_LABEL, p.receipt.status)}.{/if}{#if p.invoice.status}
				Status invoice: {label(INVOICE_STATUS_LABEL, p.invoice.status)}.{/if}
		</span>
	</p>
{/if}
{#if p.outcome === 'overpaid'}
	<p class="banner info ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span>
			Kelebihan bayar{#if p.overpaid_amount !== undefined} {rupiah(p.overpaid_amount)}{/if}. Tetap dapat disimpan dan dicatat sebagai kelebihan bayar.
		</span>
	</p>
{/if}
{#if p.void}
	<!-- TODO(design): teks banner pembayaran dibatalkan -->
	<p class="banner danger ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Pembayaran dibatalkan</strong> oleh {p.void.by.name} pada {dateTime(p.void.at)}. Alasan: {p.void.reason}. Nominal ini tidak dihitung sebagai terbayar pada invoice.</span>
	</p>
{/if}

<div class="two">
	<Card>
		<h2>Detail Pembayaran</h2>
		<InfoList rows={detail} />
		{#if p.proof}
			<p class="proof">
				<span class="lab">Bukti Pembayaran</span>
				<!-- URL bertanda tangan berumur ≤ 5 menit; muat ulang halaman bila kedaluwarsa. -->
				<a href={p.proof.url} target="_blank" rel="noopener noreferrer">{p.proof.file_name}</a>
			</p>
		{/if}
	</Card>
	<Card>
		<h2>Invoice Terkait</h2>
		<InfoList rows={invoiceInfo} />
	</Card>
</div>

<style>
	.ok {
		margin: 0 0 12px;
	}
	.two {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.proof {
		display: grid;
		gap: 2px;
		margin: 12px 0 0;
		font: 400 14px/20px var(--font-sans);
		overflow-wrap: anywhere;
	}
	.lab {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media (min-width: 960px) {
		.two {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
