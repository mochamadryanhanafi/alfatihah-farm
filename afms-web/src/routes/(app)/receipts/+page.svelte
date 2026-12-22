<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import { activeFilterCount, firstHref, nextHref } from '#lib/sales-docs/paging';
	import DocLink from '#lib/sales-docs/DocLink.svelte';
	import ListEmpty from '#lib/sales-docs/ListEmpty.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import SampleBanner from '#lib/sales-docs/SampleBanner.svelte';
	import { docHref, docStatusTone, label, RECEIPT_STATUS_LABEL, RECEIPT_STATUS_OPTIONS } from '#lib/sales-docs/labels';
	import type { ReceiptRow } from '#lib/sales-docs/types';
	import Badge from '#lib/ui/Badge.svelte';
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
		{ key: 'number', label: 'No. Kwitansi' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'payer', label: 'Diterima Dari' },
		{ key: 'invoice', label: 'No. Invoice' },
		...(data.money ? ([{ key: 'amount', label: 'Nominal', align: 'right' }] as Column[]) : []),
		{ key: 'print', label: 'Dicetak', hideOnMobile: true },
		{ key: 'status', label: 'Status' },
		{ key: 'action', label: 'Aksi', align: 'right' }
	]);
</script>

<!-- TODO(design): subjudul & petunjuk kosong baru sejak aturan kwitansi per pembayaran (05 §3). -->
<PageHeader title="Kwitansi" subtitle="Bukti uang diterima — satu kwitansi untuk setiap pembayaran, sebesar nominal yang dibayar." />

{#if data.sample}<SampleBanner what="kwitansi" />{/if}

{#if s}
	<div class="stats">
		<StatCard label="Jumlah Kwitansi" value={s.receipt_count.toLocaleString('id-ID')} href="/receipts" />
		{#if s.total_amount !== undefined}<StatCard label="Total Nominal" value={rupiah(s.total_amount)} />{/if}
		{#if s.paid_amount !== undefined}<StatCard label="Lunas" value={rupiah(s.paid_amount)} tone="success" href="/receipts?status=paid" />{/if}
	</div>
{/if}

<FilterBar q={q.q ?? ''} placeholder="Cari nomor kwitansi, nama, atau invoice…" resetHref="/receipts" activeCount={activeFilterCount(q)}>
	<label>Tanggal Mulai <input type="date" name="from" value={q.from ?? ''} /></label>
	<label>Tanggal Akhir <input type="date" name="to" value={q.to ?? ''} /></label>
	<label>
		Status
		<select name="status">
			<option value="">Semua status</option>
			{#each RECEIPT_STATUS_OPTIONS as st (st)}<option value={st} selected={q.status === st}>{label(RECEIPT_STATUS_LABEL, st)}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<Card pad={false}>
		{#if data.rows.length === 0}
			<ListEmpty
				loadError={data.loadError}
				filtered={data.filtered}
				noun="kwitansi"
				emptyHint="Kwitansi terbit otomatis saat pembayaran dicatat."
				retryHref={page.url.pathname + page.url.search}
				resetHref="/receipts"
			/>
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: ReceiptRow) => r.id}>
				{#snippet cell(r: ReceiptRow, c)}
					{#if c.key === 'number'}<a href="/receipts/{r.id}"><strong>{r.number}</strong></a>
					{:else if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'payer'}{r.payer_name}
					{:else if c.key === 'invoice'}<DocLink href={r.invoice.can_open ? docHref('invoice', r.invoice.id) : null} text={r.invoice.number} />
					{:else if c.key === 'amount'}{#if r.amount !== undefined}{rupiah(r.amount)}{/if}
					{:else if c.key === 'print'}{r.print_count}×
					{:else if c.key === 'status'}<Badge tone={docStatusTone(r.status)}>{label(RECEIPT_STATUS_LABEL, r.status)}</Badge>
					{:else if c.key === 'action'}<span class="row-actions"><ActionLink icon="eye" label="Detail {r.number}" href="/receipts/{r.id}" /></span>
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
			grid-template-columns: repeat(3, minmax(0, 1fr));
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
