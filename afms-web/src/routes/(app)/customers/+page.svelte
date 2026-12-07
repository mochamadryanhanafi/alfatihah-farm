<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { rupiah } from '#lib/format/index';
	import { can } from '#lib/auth/can';
	import { CUSTOMER_TYPE, label } from '#lib/penjualan/labels';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import DeletedNotice from '#lib/penjualan/DeletedNotice.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import { activeFilterCount, firstHref, nextHref } from '#lib/penjualan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');

	const columns = $derived<Column[]>([
		{ key: 'name', label: 'Nama Customer', min: '200px' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'contact', label: 'Kontak' },
		...(data.canSeeMoney ? [{ key: 'receivable', label: 'Piutang', align: 'right' as const }] : []),
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' as const }
	]);
	const url = $derived(new URL(pg.url.href));
	const sub = $derived(data.summary?.receivable_amount);
</script>

<PageHeader title="Customer" subtitle="Data pelanggan dan piutang berjalan.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/customers/new">Tambah Customer</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Customer" />{/if}
<DeletedNotice what="Customer" />

{#if data.summary}
	<div class="stats">
		<StatCard label="Jumlah Customer" value={n(data.summary.customer_count)} />
		{#if sub !== undefined}
			<StatCard
				label="Total Piutang Berjalan"
				value={rupiah(sub)}
				tone={sub > 0 ? 'warning' : 'neutral'}
				href={can(data.permissions, 'invoice.view') ? '/invoices?has_outstanding=true' : undefined}
			/>
		{/if}
	</div>
{/if}

<FilterBar q={data.query.q ?? ''} placeholder="Cari nama, perusahaan, atau telepon…" activeCount={activeFilterCount(data.query)} resetHref="/customers">
	<label>
		<span>Jenis</span>
		<select name="type">
			<option value="">Semua jenis</option>
			{#each Object.entries(CUSTOMER_TYPE) as [k, l] (k)}<option value={k} selected={data.query.type === k}>{l}</option>{/each}
		</select>
	</label>
	<label>
		<span>Status</span>
		<select name="is_active">
			<option value="">Semua status</option>
			<option value="true" selected={data.query.is_active === 'true'}>Aktif</option>
			<option value="false" selected={data.query.is_active === 'false'}>Nonaktif</option>
		</select>
	</label>
	<label>
		<span>Urutkan</span>
		<select name="sort">
			<option value="">Nama</option>
			{#if data.canSeeMoney}<option value="-receivable_amount" selected={data.query.sort === '-receivable_amount'}>Piutang terbesar</option>{/if}
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	<ListCard
		loadError={data.loadError}
		retryHref={url.pathname + url.search}
		count={data.rows.length}
		filtered={data.filtered}
		icon="users"
		emptyTitle="Belum ada customer"
		emptyDescription="Customer yang ditambahkan akan tampil di sini."
		filteredTitle="Tidak ada customer yang cocok"
		filteredDescription="Coba ubah kata kunci atau saringan."
		resetHref="/customers"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
			{#snippet cell(r, c)}
				{#if c.key === 'name'}
					<a href="/customers/{r.id}"><strong>{r.name}</strong></a>
					{#if r.company}<div class="muted">{r.company}</div>{/if}
				{:else if c.key === 'type'}
					{label(CUSTOMER_TYPE, r.type)}
				{:else if c.key === 'contact'}
					{r.phone ?? r.whatsapp ?? '—'}
				{:else if c.key === 'receivable'}
					{#if r.receivable_amount === undefined}—{:else if r.receivable_amount === 0}<span class="muted">Tidak ada piutang</span>{:else}{rupiah(r.receivable_amount)}{/if}
				{:else if c.key === 'status'}
					<Badge tone={r.is_active ? 'success' : 'neutral'}>{r.is_active ? 'Aktif' : 'Nonaktif'}</Badge>
				{:else}
					<span class="row-actions">
						<ActionLink icon="eye" label="Detail" href="/customers/{r.id}" />
						{#if data.canManage}<ActionLink icon="pencil" label="Ubah" href="/customers/{r.id}/edit" />{/if}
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
	.muted {
		color: var(--color-text-secondary);
		font-size: 13px;
	}
</style>
