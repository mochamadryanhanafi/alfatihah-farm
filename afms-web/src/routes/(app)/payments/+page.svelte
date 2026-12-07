<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import { activeFilterCount, firstHref, nextHref } from '#lib/sales-docs/paging';
	import DocLink from '#lib/sales-docs/DocLink.svelte';
	import ListEmpty from '#lib/sales-docs/ListEmpty.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import {
		docHref,
		docStatusTone,
		label,
		PAYMENT_METHOD_LABEL,
		PAYMENT_METHOD_OPTIONS,
		PAYMENT_STATUS_LABEL,
		PAYMENT_STATUS_OPTIONS
	} from '#lib/sales-docs/labels';
	import type { PaymentRow } from '#lib/sales-docs/types';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const url = $derived(new URL(page.url.href));
	const loading = $derived(Boolean(navigating.to));
	const q = $derived(data.query);
	const s = $derived(data.summary);

	const columns = $derived<Column[]>([
		{ key: 'number', label: 'No.' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'invoice', label: 'No. Invoice' },
		{ key: 'customer', label: 'Nama Customer' },
		{ key: 'method', label: 'Metode' },
		...(data.money ? ([{ key: 'amount', label: 'Nominal', align: 'right' }] as Column[]) : []),
		{ key: 'status', label: 'Status' },
		{ key: 'action', label: 'Aksi', align: 'right' }
	]);
</script>

<PageHeader title="Pembayaran" subtitle="Penerimaan pembayaran customer.">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/payments/new">Terima Pembayaran</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="pembayaran" />{/if}

{#if s}
	<div class="stats">
		<StatCard label="Jumlah Transaksi" value={s.transaction_count.toLocaleString('id-ID')} href="/payments" />
		{#if s.received_amount !== undefined}
			<StatCard label="Total Diterima" value={rupiah(s.received_amount)} tone="success" sub="Pembayaran yang dibatalkan tidak dihitung." />
		{/if}
	</div>
{/if}

<FilterBar q={q.q ?? ''} placeholder="Cari nomor, invoice, atau referensi…" resetHref="/payments" activeCount={activeFilterCount(q)}>
	<label>Tanggal Mulai <input type="date" name="from" value={q.from ?? ''} /></label>
	<label>Tanggal Akhir <input type="date" name="to" value={q.to ?? ''} /></label>
	<label>
		Metode
		<select name="method">
			<option value="">Semua metode</option>
			{#each PAYMENT_METHOD_OPTIONS as m (m)}<option value={m} selected={q.method === m}>{label(PAYMENT_METHOD_LABEL, m)}</option>{/each}
		</select>
	</label>
	<label>
		Customer
		<select name="customer_id">
			<option value="">Semua customer</option>
			{#each data.customers as c (c.id)}<option value={c.id} selected={q.customer_id === c.id}>{c.label}</option>{/each}
		</select>
	</label>
	<label>
		Status
		<select name="status">
			<option value="">Semua status</option>
			{#each PAYMENT_STATUS_OPTIONS as st (st)}<option value={st} selected={q.status === st}>{label(PAYMENT_STATUS_LABEL, st)}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<Card pad={false}>
		{#if data.rows.length === 0}
			<ListEmpty
				loadError={data.loadError}
				filtered={data.filtered}
				noun="pembayaran"
				emptyHint="Pembayaran customer yang dicatat akan tampil di sini."
				retryHref={page.url.pathname + page.url.search}
				resetHref="/payments"
			/>
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: PaymentRow) => r.id}>
				{#snippet cell(r: PaymentRow, c)}
					{#if c.key === 'number'}<a href="/payments/{r.id}"><strong>{r.number}</strong></a>
					{:else if c.key === 'date'}{date(r.payment_date)}
					{:else if c.key === 'invoice'}<DocLink href={r.invoice.can_open ? docHref('invoice', r.invoice.id) : null} text={r.invoice.number} />
					{:else if c.key === 'customer'}<DocLink href={r.customer.can_open ? docHref('customer', r.customer.id) : null} text={r.customer.name} />
					{:else if c.key === 'method'}{label(PAYMENT_METHOD_LABEL, r.method)}
					{:else if c.key === 'amount'}{#if r.amount !== undefined}{rupiah(r.amount)}{/if}
					{:else if c.key === 'status'}{#if r.status !== 'posted'}<Badge tone={docStatusTone(r.status)}>{label(PAYMENT_STATUS_LABEL, r.status)}</Badge>{/if}
					{:else if c.key === 'action'}<span class="row-actions"><ActionLink icon="eye" label="Detail {r.number}" href="/payments/{r.id}" /></span>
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
	.body {
		transition: opacity 0.15s;
	}
	.body.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	@media (min-width: 960px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
</style>
