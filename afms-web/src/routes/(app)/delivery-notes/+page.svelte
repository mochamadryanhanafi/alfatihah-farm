<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import CustomerSelect from '#lib/penjualan/CustomerSelect.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import { DELIVERY_NOTE_STATUS, DELIVERY_NOTE_TYPE, label, SHIPMENT_STATUS } from '#lib/penjualan/labels';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import PeriodFields from '#lib/penjualan/PeriodFields.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { activeFilterCount, firstHref, nextHref } from '#lib/penjualan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Button from '#lib/ui/Button.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));

	// No. Invoice dan No. Pengiriman (DESIGN.md) tidak ada di butir daftar kontrak — tampil di detail.
	const columns: Column[] = [
		{ key: 'number', label: 'No. SJ' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'customer', label: 'Nama Customer', min: '170px' },
		{ key: 'destination', label: 'Tujuan', min: '170px' },
		{ key: 'driver', label: 'Driver/Kendaraan' },
		{ key: 'items', label: 'Item', align: 'right' },
		{ key: 'weight', label: 'Bobot (kg)', align: 'right' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="Surat Jalan" subtitle="Dokumen pengantar barang ke customer.">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/delivery-notes/new">Buat Surat Jalan</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Surat Jalan" />{/if}

<FilterBar q={data.query.q ?? ''} placeholder="Cari nomor, customer, atau driver…" activeCount={activeFilterCount(data.query)} resetHref="/delivery-notes">
	<PeriodFields query={data.query} />
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(DELIVERY_NOTE_STATUS) as [k, e] (k)}<option value={k} selected={data.query.status === k}>{e.label}</option>{/each}
		</select>
	</label>
	<CustomerSelect options={data.customers} value={data.query.customer_id} />
	<label>
		<span>Jenis</span>
		<select name="type">
			<option value="">Semua jenis</option>
			{#each Object.entries(DELIVERY_NOTE_TYPE) as [k, l] (k)}<option value={k} selected={data.query.type === k}>{l}</option>{/each}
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
		emptyTitle="Belum ada surat jalan"
		emptyDescription="Surat jalan yang dibuat akan tampil di sini."
		filteredTitle="Tidak ada surat jalan yang cocok"
		filteredDescription="Coba ubah kata kunci, periode, atau saringan."
		resetHref="/delivery-notes"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
			{#snippet cell(r, c)}
				{#if c.key === 'number'}
					<a href="/delivery-notes/{r.id}"><strong>{r.number}</strong></a>
					<div class="muted">{label(DELIVERY_NOTE_TYPE, r.type)}</div>
				{:else if c.key === 'date'}
					{date(r.date)}
				{:else if c.key === 'customer'}
					<DocLink base="/customers" number={r.customer.name} id={r.customer.id} canOpen={r.customer.can_open} />
				{:else if c.key === 'destination'}
					{r.destination}
				{:else if c.key === 'driver'}
					{[r.driver_name, r.vehicle, r.plate_number].filter(Boolean).join(' · ') || '—'}
				{:else if c.key === 'items'}
					{r.line_count}
				{:else if c.key === 'weight'}
					{r.total_weight_g > 0 ? weight(r.total_weight_g) : '—'}
				{:else if c.key === 'status'}
					{#if r.status === 'void'}
						<StatusBadge map={DELIVERY_NOTE_STATUS} value="void" />
					{:else}
						<StatusBadge map={SHIPMENT_STATUS} value={r.shipment_status} />
					{/if}
				{:else}
					<ActionLink icon="eye" label="Detail" href="/delivery-notes/{r.id}" />
				{/if}
			{/snippet}
		</DataTable>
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
		font-size: 13px;
	}
</style>
