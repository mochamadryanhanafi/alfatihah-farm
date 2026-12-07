<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import CustomerSelect from '#lib/penjualan/CustomerSelect.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import { WEIGH_NOTE_STATUS } from '#lib/penjualan/labels';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import PeriodFields from '#lib/penjualan/PeriodFields.svelte';
	import DeletedNotice from '#lib/penjualan/DeletedNotice.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { activeFilterCount, firstHref, nextHref } from '#lib/penjualan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');

	// Kolom Checker (DESIGN.md) tidak ada di butir daftar kontrak — hanya di detail.
	const columns: Column[] = [
		{ key: 'number', label: 'No. Nota' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'customer', label: 'Nama Customer', min: '180px' },
		{ key: 'so', label: 'No. SO' },
		{ key: 'head_count', label: 'Ekor', align: 'right' },
		{ key: 'total', label: 'Total Bobot (kg)', align: 'right' },
		{ key: 'avg', label: 'Rata-rata (kg)', align: 'right' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="Nota Timbang" subtitle="Dibuat otomatis saat sales order di-submit — cari dan lihat." />

{#if data.sample}<SampleBanner what="Nota Timbang" />{/if}
<DeletedNotice what="Draft nota timbang" />

<FilterBar q={data.query.q ?? ''} placeholder="Cari nomor, customer, atau eartag…" activeCount={activeFilterCount(data.query)} resetHref="/weighing-notes">
	<PeriodFields query={data.query} />
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(WEIGH_NOTE_STATUS) as [k, e] (k)}<option value={k} selected={data.query.status === k}>{e.label}</option>{/each}
		</select>
	</label>
	<CustomerSelect options={data.customers} value={data.query.customer_id} />
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<ListCard
		loadError={data.loadError}
		retryHref={url.pathname + url.search}
		count={data.rows.length}
		filtered={data.filtered}
		icon="scale"
		emptyTitle="Belum ada nota timbang"
		emptyDescription="Nota timbang dibuat otomatis saat sales order di-submit."
		filteredTitle="Tidak ada nota timbang yang cocok"
		filteredDescription="Coba ubah kata kunci, periode, atau saringan."
		resetHref="/weighing-notes"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
			{#snippet cell(r, c)}
				{#if c.key === 'number'}
					<a href="/weighing-notes/{r.id}"><strong>{r.number}</strong></a>
				{:else if c.key === 'date'}
					{date(r.date)}
				{:else if c.key === 'customer'}
					<DocLink base="/customers" number={r.customer.name} id={r.customer.id} canOpen={r.customer.can_open} />
				{:else if c.key === 'so'}
					{#if r.sales_order}<DocLink base="/sales-orders" number={r.sales_order.number} id={r.sales_order.id} canOpen={r.sales_order.can_open} />{:else}<span class="muted">tanpa SO</span>{/if}
				{:else if c.key === 'head_count'}
					{r.head_count}
				{:else if c.key === 'total'}
					{r.total_weight_g === null ? '—' : weight(r.total_weight_g)}
				{:else if c.key === 'avg'}
					{r.average_weight_g === null ? '—' : weight(r.average_weight_g)}
				{:else if c.key === 'status'}
					<StatusBadge map={WEIGH_NOTE_STATUS} value={r.status} />
				{:else}
					<span class="row-actions"><ActionLink icon="eye" label="Detail" href="/weighing-notes/{r.id}" /></span>
				{/if}
			{/snippet}
		</DataTable>
		{#if s}
			<p class="foot">
				<strong>Total {n(s.note_count)} nota</strong> (sesuai filter) · {n(s.head_count)} ekor · {weight(s.total_weight_g)} · rata-rata {weight(s.average_weight_g)}
			</p>
		{/if}
		<Pagination
			shown={data.rows.length}
			total={data.page.total}
			hasMore={data.page.has_more}
			nextHref={data.page.next_cursor ? nextHref(url, data.page.next_cursor) : undefined}
			firstHref={data.query.cursor ? firstHref(url) : undefined}
		/>
	</ListCard>
</div>

<style>
	.body {
		transition: opacity 0.15s;
	}
	.body.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.muted {
		color: var(--color-text-secondary);
	}
	.foot {
		margin: 0;
		padding: 12px 16px;
		background: var(--color-bg);
		border-top: var(--border-width) solid var(--color-border);
		font: 400 14px/20px var(--font-sans);
	}
</style>
