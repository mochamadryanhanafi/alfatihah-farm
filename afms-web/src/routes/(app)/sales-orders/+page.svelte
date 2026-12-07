<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, rupiah, weight } from '#lib/format/index';
	import CustomerSelect from '#lib/penjualan/CustomerSelect.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import { label, qtyText, SALE_TYPE, SALES_ORDER_STATUS } from '#lib/penjualan/labels';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import PeriodFields from '#lib/penjualan/PeriodFields.svelte';
	import DeletedNotice from '#lib/penjualan/DeletedNotice.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { activeFilterCount, firstHref, nextHref } from '#lib/penjualan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));
	const n = (v: number) => v.toLocaleString('id-ID');

	const columns = $derived<Column[]>([
		{ key: 'number', label: 'No. SO' },
		{ key: 'order_date', label: 'Tanggal' },
		{ key: 'customer', label: 'Nama Customer', min: '180px' },
		{ key: 'sale_type', label: 'Jenis' },
		{ key: 'qty', label: 'Ekor/Qty', align: 'right' },
		{ key: 'weight', label: 'Bobot (kg)', align: 'right' },
		...(data.canSeeMoney ? [{ key: 'total', label: 'Total', align: 'right' as const }] : []),
		{ key: 'docs', label: 'Dokumen' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' as const }
	]);
	const s = $derived(data.summary);
</script>

<PageHeader title="Sales Order" subtitle="Satu pintu semua penjualan: ternak hidup, daging, karkas, kepala & kaki, jasa aqiqah, pupuk.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/sales-orders/new">Buat Sales Order</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Sales Order" />{/if}
<DeletedNotice what="Draft sales order" />

<FilterBar q={data.query.q ?? ''} placeholder="Cari nomor, customer, atau PO…" activeCount={activeFilterCount(data.query)} resetHref="/sales-orders">
	<PeriodFields query={data.query} />
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(SALES_ORDER_STATUS) as [k, e] (k)}<option value={k} selected={data.query.status === k}>{e.label}</option>{/each}
		</select>
	</label>
	<CustomerSelect options={data.customers} value={data.query.customer_id} />
	<label>
		<span>Jenis Penjualan</span>
		<select name="sale_type">
			<option value="">Semua jenis</option>
			{#each Object.entries(SALE_TYPE) as [k, l] (k)}<option value={k} selected={data.query.sale_type === k}>{l}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<ListCard
		loadError={data.loadError}
		retryHref={url.pathname + url.search}
		count={data.rows.length}
		filtered={data.filtered}
		icon="shopping-cart"
		emptyTitle="Belum ada sales order"
		emptyDescription="Sales order yang dibuat akan tampil di sini."
		filteredTitle="Tidak ada sales order yang cocok"
		filteredDescription="Coba ubah kata kunci, periode, atau saringan."
		resetHref="/sales-orders"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
			{#snippet cell(r, c)}
				{#if c.key === 'number'}
					<a href="/sales-orders/{r.id}"><strong>{r.number}</strong></a>
				{:else if c.key === 'order_date'}
					{date(r.order_date)}
				{:else if c.key === 'customer'}
					<DocLink base="/customers" number={r.customer.name} id={r.customer.id} canOpen={r.customer.can_open} />
				{:else if c.key === 'sale_type'}
					{label(SALE_TYPE, r.sale_type)}
				{:else if c.key === 'qty'}
					{qtyText(r.total_qty, r.qty_unit)}
				{:else if c.key === 'weight'}
					{r.total_weight_g > 0 ? weight(r.total_weight_g) : '—'}
				{:else if c.key === 'total'}
					{r.total_amount === undefined ? '—' : rupiah(r.total_amount)}
				{:else if c.key === 'docs'}
					{#if r.has_documents}<span title="Nota timbang, invoice, dan kwitansi sudah dibuat"><Badge tone="success">Sudah dibuat</Badge></span>{:else}<span class="muted">—</span>{/if}
				{:else if c.key === 'status'}
					<StatusBadge map={SALES_ORDER_STATUS} value={r.status} />
				{:else}
					<span class="row-actions">
						<ActionLink icon="eye" label="Detail" href="/sales-orders/{r.id}" />
						{#if data.canManage && r.status === 'draft'}<ActionLink icon="pencil" label="Ubah" href="/sales-orders/{r.id}/edit" />{/if}
					</span>
				{/if}
			{/snippet}
		</DataTable>
		{#if s}
			<p class="foot">
				<strong>Total {n(s.order_count)} sales order</strong> (sesuai filter)
				{#if s.total_weight_g > 0}· {weight(s.total_weight_g)}{/if}
				{#if s.total_amount !== undefined}· {rupiah(s.total_amount)}{/if}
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
