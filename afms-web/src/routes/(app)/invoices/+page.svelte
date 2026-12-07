<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import { activeFilterCount, firstHref, nextHref } from '#lib/sales-docs/paging';
	import DocLink from '#lib/sales-docs/DocLink.svelte';
	import ListEmpty from '#lib/sales-docs/ListEmpty.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import { docHref, docStatusTone, INVOICE_STATUS_LABEL, INVOICE_STATUS_OPTIONS, label } from '#lib/sales-docs/labels';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import type { InvoiceRow } from '#lib/sales-docs/types';

	let { data } = $props();

	const url = $derived(new URL(page.url.href));
	const loading = $derived(Boolean(navigating.to));
	const q = $derived(data.query);
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');

	const columns = $derived<Column[]>([
		{ key: 'number', label: 'No. Invoice' },
		{ key: 'invoice_date', label: 'Tanggal' },
		{ key: 'due_date', label: 'Jatuh Tempo' },
		{ key: 'customer', label: 'Nama Customer' },
		{ key: 'customer_po', label: 'PO Customer', hideOnMobile: true },
		...(data.money
			? ([
					{ key: 'total', label: 'Total', align: 'right' },
					{ key: 'paid', label: 'Terbayar', align: 'right', hideOnMobile: true },
					{ key: 'outstanding', label: 'Sisa', align: 'right' }
				] as Column[])
			: []),
		{ key: 'status', label: 'Status' },
		{ key: 'action', label: 'Aksi', align: 'right' }
	]);
</script>

<PageHeader title="Invoice" subtitle="Dibuat otomatis dari Sales Order — status pembayaran dan piutang." />

{#if data.sample}<SampleBanner what="invoice" />{/if}

{#if s}
	<div class="stats">
		<StatCard label="Jumlah Invoice" value={n(s.invoice_count)} href="/invoices" />
		{#if s.total_amount !== undefined}<StatCard label="Total Tagihan" value={rupiah(s.total_amount)} />{/if}
		{#if s.paid_amount !== undefined}<StatCard label="Terbayar" value={rupiah(s.paid_amount)} tone="success" href="/invoices?status=paid" />{/if}
		{#if s.outstanding_amount !== undefined}
			<StatCard label="Sisa Piutang" value={rupiah(s.outstanding_amount)} tone={s.outstanding_amount > 0 ? 'warning' : 'neutral'} href="/invoices?has_outstanding=true" />
		{/if}
	</div>
{/if}

<FilterBar q={q.q ?? ''} placeholder="Cari nomor invoice, customer, atau PO…" resetHref="/invoices" hiddenFields={q.has_outstanding ? { has_outstanding: q.has_outstanding } : {}} activeCount={activeFilterCount(q, ['cursor', 'sort', 'q', 'has_outstanding'])}>
	<label>Tanggal Mulai <input type="date" name="from" value={q.from ?? ''} /></label>
	<label>Tanggal Akhir <input type="date" name="to" value={q.to ?? ''} /></label>
	<label>
		Status
		<select name="status">
			<option value="">Semua status</option>
			{#each INVOICE_STATUS_OPTIONS as st (st)}<option value={st} selected={q.status === st}>{label(INVOICE_STATUS_LABEL, st)}</option>{/each}
		</select>
	</label>
	<label>
		Customer
		<select name="customer_id">
			<option value="">Semua customer</option>
			{#each data.customers as c (c.id)}<option value={c.id} selected={q.customer_id === c.id}>{c.label}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<Card pad={false}>
		{#if data.rows.length === 0}
			<ListEmpty
				loadError={data.loadError}
				filtered={data.filtered}
				noun="invoice"
				emptyHint="Invoice dibuat otomatis saat Sales Order disubmit."
				retryHref={page.url.pathname + page.url.search}
				resetHref="/invoices"
			/>
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: InvoiceRow) => r.id}>
				{#snippet cell(r: InvoiceRow, c)}
					{#if c.key === 'number'}<a href="/invoices/{r.id}"><strong>{r.number}</strong></a>
					{:else if c.key === 'invoice_date'}{date(r.invoice_date)}
					{:else if c.key === 'due_date'}{date(r.due_date)}
					{:else if c.key === 'customer'}<DocLink href={r.customer.can_open ? docHref('customer', r.customer.id) : null} text={r.customer.name} />
					{:else if c.key === 'customer_po'}{r.customer_po ?? '—'}
					{:else if c.key === 'total'}{#if r.total_amount !== undefined}{rupiah(r.total_amount)}{/if}
					{:else if c.key === 'paid'}{#if r.paid_amount !== undefined}{rupiah(r.paid_amount)}{/if}
					{:else if c.key === 'outstanding'}{#if r.outstanding_amount !== undefined}{rupiah(r.outstanding_amount)}{/if}
					{:else if c.key === 'status'}<Badge tone={docStatusTone(r.status)}>{label(INVOICE_STATUS_LABEL, r.status)}</Badge>
					{:else if c.key === 'action'}<span class="row-actions"><ActionLink icon="eye" label="Detail {r.number}" href="/invoices/{r.id}" /></span>
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(url, data.page.next_cursor) : undefined}
				firstHref={q.cursor ? firstHref(url) : undefined}
			/>
		{/if}
	</Card>
</div>

<style>
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	@media (min-width: 960px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.body {
		transition: opacity 0.15s;
	}
	.body.loading {
		opacity: 0.55;
		pointer-events: none;
	}
</style>
