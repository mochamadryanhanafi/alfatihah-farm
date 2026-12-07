<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import CustomerSelect from '#lib/penjualan/CustomerSelect.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import { DELIVERY_NOTE_TYPE, label, SHIPMENT_STATUS } from '#lib/penjualan/labels';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import PeriodFields from '#lib/penjualan/PeriodFields.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { activeFilterCount, firstHref, nextHref } from '#lib/penjualan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import Button from '#lib/ui/Button.svelte';

	let { data, form } = $props();
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');

	const columns: Column[] = [
		{ key: 'sj', label: 'No. Surat Jalan' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'customer', label: 'Customer', min: '160px' },
		{ key: 'destination', label: 'Tujuan', min: '160px' },
		{ key: 'driver', label: 'Driver' },
		{ key: 'vehicle', label: 'Kendaraan' },
		{ key: 'qty', label: 'Jumlah', align: 'right' },
		{ key: 'status', label: 'Status Pengiriman' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	// Kartu KPI = saringan cepat (tidak ikut `status` di server).
	const cardHref = (status: string) => {
		const u = new URLSearchParams(url.searchParams);
		u.delete('cursor');
		u.set('status', status);
		return `/shipments?${u}`;
	};
</script>

<PageHeader title="Pengiriman" subtitle="Monitoring pengiriman berdasarkan Surat Jalan.">
	{#snippet actions()}
		<Button variant="secondary" href="/delivery-notes">Surat Jalan</Button>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Pengiriman" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}

{#if s}
	<div class="stats">
		<StatCard label="Belum Berangkat" value={n(s.not_departed_count)} href={cardHref('not_departed')} />
		<StatCard label="Dalam Perjalanan" value={n(s.in_transit_count)} tone={s.in_transit_count > 0 ? 'warning' : 'neutral'} href={cardHref('in_transit')} />
		<StatCard label="Sudah Diterima" value={n(s.received_count)} tone="success" href={cardHref('received,completed')} />
	</div>
{/if}

<FilterBar q={data.query.q ?? ''} placeholder="Cari no. surat jalan, customer, atau driver…" activeCount={activeFilterCount(data.query)} resetHref="/shipments">
	<PeriodFields query={data.query} />
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(SHIPMENT_STATUS) as [k, e] (k)}<option value={k} selected={data.query.status === k}>{e.label}</option>{/each}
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
		icon="shopping-cart"
		emptyTitle="Belum ada pengiriman"
		emptyDescription="Pengiriman terbentuk otomatis saat surat jalan terbit."
		filteredTitle="Tidak ada pengiriman yang cocok"
		filteredDescription="Coba ubah kata kunci, periode, atau saringan."
		resetHref="/shipments"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
			{#snippet cell(r, c)}
				{#if c.key === 'sj'}
					<a href="/shipments/{r.id}"><strong>{r.delivery_note.number}</strong></a>
					<div class="muted">{r.number ?? label(DELIVERY_NOTE_TYPE, r.type)}</div>
				{:else if c.key === 'date'}
					{date(r.date)}
				{:else if c.key === 'customer'}
					{r.customer_name}
				{:else if c.key === 'destination'}
					{r.destination}
				{:else if c.key === 'driver'}
					{r.driver_name ?? '—'}
				{:else if c.key === 'vehicle'}
					{[r.vehicle, r.plate_number].filter(Boolean).join(' · ') || '—'}
				{:else if c.key === 'qty'}
					{r.shipped_qty} · {weight(r.shipped_weight_g)}
				{:else if c.key === 'status'}
					<StatusBadge map={SHIPMENT_STATUS} value={r.status} />
					{#if r.has_variance}<div class="warn">Ada selisih</div>{/if}
				{:else}
					<span class="row-actions">
						{#if r.allowed_actions.includes('depart')}
							<ActionDialog
								name="depart-{r.id}"
								label="Berangkat"
								triggerVariant="secondary"
								triggerIcon="upload"
								title="Tandai berangkat?"
								description="Pengiriman {r.delivery_note.number} ditandai berangkat. Stok dan ternak pada surat jalan ini akan dikeluarkan."
								action="?/depart"
								hidden={{ id: r.id }}
								confirmLabel="Tandai Berangkat"
							/>
						{:else if r.allowed_actions.includes('receive')}
							<ActionLink icon="download" label="Konfirmasi Diterima" href="/shipments/{r.id}?terima=1" />
						{:else if r.allowed_actions.includes('complete')}
							<ActionDialog
								name="complete-{r.id}"
								label="Selesai"
								triggerVariant="secondary"
								triggerIcon="check"
								title="Selesaikan pengiriman?"
								description="Pengiriman {r.delivery_note.number} ditutup. Tindakan ini tidak mengubah sales order."
								action="?/complete"
								hidden={{ id: r.id }}
								confirmLabel="Selesai"
							/>
						{/if}
						<ActionLink icon="eye" label="Detail" href="/shipments/{r.id}" />
					</span>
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
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	@media (min-width: 1000px) {
		.stats {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.banner {
		margin: 0 0 12px;
	}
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
	.warn {
		color: var(--color-warning);
		font-size: 13px;
	}
</style>
