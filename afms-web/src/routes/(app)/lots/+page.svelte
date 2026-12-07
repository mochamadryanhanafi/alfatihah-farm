<script lang="ts">
	import { navigating } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import {
		AGING_LABEL,
		daysToExpiryText,
		locationText,
		lbl,
		STOCK_CONDITION_LABEL,
		STOCK_SORT_LABEL,
		STOCK_STATUS_LABEL,
		stockNumber,
		stockRowTone,
		stockStatusTone
	} from '#lib/gudang/labels';
	import GudangFilters from '#lib/gudang/GudangFilters.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import '#lib/gudang/gudang.css';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const n = (v: number | string) => Number(v).toLocaleString('id-ID');
	const SORTS = ['fefo', 'fifo', 'newest'] as const;
	const sortHref = (sort: string) => {
		const u = new URLSearchParams();
		if (data.condition !== 'in_stock') u.set('condition', data.condition);
		if (data.q) u.set('q', data.q);
		u.set('sort', sort);
		return `/lots?${u}`;
	};
	const aging = $derived(s?.aging ?? null);
</script>

<svelte:head><title>Produk Daging Potong · AFMS</title></svelte:head>

<PageHeader title="Produk Daging Potong" subtitle="Stok produk cold storage (daging, karkas, kepala, kaki) — urutan FEFO/FIFO, kedaluwarsa, dan umur stok.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/lots/new">Penerimaan Manual</Button>{/if}
	{/snippet}
</PageHeader>
<!-- TODO(design): Excel · CSV ditunda (tak ada endpoint ekspor di kontrak 04). -->

{#if data.sample}<SampleBanner what="produk daging potong" />{/if}

<div class="g-page" class:g-loading={loading} aria-busy={loading}>
	{#if s}
		<div class="top">
			<div class="g-stats">
				<StatCard label="Jumlah Total" value={n(s.total_qty)} sub="{n(s.stock_count)} stok produk" />
				<StatCard label="Total Berat" value={weight(s.total_weight_g)} />
			</div>
			{#if aging}
				<Card>
					<h2 class="g-card-title">Umur Stok</h2>
					<ul class="aging">
						{#each aging as a (a.bucket)}
							<li><span>{lbl(AGING_LABEL, a.bucket)}</span><strong>{weight(a.weight_g)}</strong><span class="g-muted">{a.stock_count} LOT</span></li>
						{/each}
					</ul>
				</Card>
			{/if}
		</div>
	{/if}

	<GudangFilters q={data.q} placeholder="Cari LOT atau produk…" resetHref="/lots" activeCount={data.condition !== 'in_stock' ? 1 : 0} hiddenFields={{ sort: data.sort }}>
		<label>
			Kondisi Stok
			<select name="condition">
				{#each Object.entries(STOCK_CONDITION_LABEL) as [v, l] (v)}<option value={v} selected={v === data.condition}>{l}</option>{/each}
			</select>
		</label>
	</GudangFilters>

	<Card pad={false}>
		<nav class="g-chips tabs" aria-label="Urutan pengambilan">
			{#each SORTS as so (so)}
				<a href={sortHref(so)} aria-current={data.sort === so ? 'true' : undefined}>{STOCK_SORT_LABEL[so]}</a>
			{/each}
		</nav>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Daftar produk tidak dapat dimuat" description={data.loadError}>
				<a class="g-link-btn" href="/lots">Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="circle-alert" title="Tidak ada stok yang cocok" description="Ubah atau reset saringan untuk melihat stok lain.">
					<a class="g-link-btn" href="/lots">Reset saringan</a>
				</EmptyState>
			{:else}
				<EmptyState icon="circle-alert" title="Belum ada stok produk" description="Stok muncul setelah karkas diterima ke cold storage atau lewat penerimaan manual." />
			{/if}
		{:else}
			<!-- Tabel sendiri (bukan DataTable) agar baris dapat diberi warna kedaluwarsa; pola kartu-di-HP sama. -->
			<div class="wrap">
				<table>
					<thead>
						<tr>
							<th scope="col">LOT</th>
							<th scope="col">Produk</th>
							<th scope="col">Lokasi Rak</th>
							<th scope="col" class="r">Jumlah</th>
							<th scope="col" class="r">Berat</th>
							<th scope="col">Diterima</th>
							<th scope="col">Kedaluwarsa</th>
							<th scope="col" class="r">Sisa Hari</th>
							<th scope="col" class="r">Umur Stok</th>
							<th scope="col">Status</th>
							<th scope="col" class="r">Aksi</th>
						</tr>
					</thead>
					<tbody>
						{#each data.rows as r (r.id)}
							<tr class={stockRowTone(r)}>
								<td data-label="LOT"><a href="/lots/{r.id}"><strong>{stockNumber(r.number)}</strong></a></td>
								<td data-label="Produk">{r.product_type.name}<span class="sub">{r.product_type.category_name}</span></td>
								<td data-label="Lokasi Rak">{locationText(r.location)}</td>
								<td data-label="Jumlah" class="r">{n(r.qty)} {r.unit}</td>
								<td data-label="Berat" class="r">{weight(r.weight_g)}</td>
								<td data-label="Diterima">{date(r.received_on)}</td>
								<td data-label="Kedaluwarsa">{date(r.expires_on)}</td>
								<td data-label="Sisa Hari" class="r">{r.weight_g > 0 ? daysToExpiryText(r.days_to_expiry) : '—'}</td>
								<td data-label="Umur Stok" class="r">{r.age_days} hari</td>
								<td data-label="Status"><Badge tone={stockStatusTone(r.status)}>{lbl(STOCK_STATUS_LABEL, r.status)}</Badge></td>
								<td data-label="Aksi" class="r"><span class="row-actions"><ActionLink icon="eye" label="Detail {stockNumber(r.number)}" href="/lots/{r.id}" /></span></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextHref} firstHref={data.firstHref} />
		{/if}
	</Card>
</div>

<style>
	.top {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	@media (min-width: 1000px) {
		.top {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.aging {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.aging li {
		display: grid;
		gap: 2px;
		padding: 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.aging strong {
		font: 700 18px/24px var(--font-sans);
		color: var(--color-text);
		font-variant-numeric: tabular-nums;
	}
	.tabs {
		margin: 12px 16px;
	}
	.wrap {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	th {
		padding: 10px 12px;
		background: var(--color-bg);
		border-bottom: var(--border-width) solid var(--color-border);
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		text-align: left;
		white-space: nowrap;
	}
	td {
		padding: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		vertical-align: top;
		font-variant-numeric: tabular-nums;
	}
	.r {
		text-align: right;
	}
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	tr.danger {
		background: var(--color-danger-bg);
	}
	tr.warning {
		background: var(--color-warning-bg);
	}
	@media (max-width: 720px) {
		thead {
			display: none;
		}
		table,
		tbody {
			display: block;
		}
		tbody tr {
			display: grid;
			gap: 4px;
			padding: 12px;
			border-bottom: var(--border-width) solid var(--color-border);
		}
		td {
			display: flex;
			justify-content: space-between;
			gap: 16px;
			padding: 0;
			border: 0;
			text-align: right;
		}
		td::before {
			content: attr(data-label);
			color: var(--color-text-secondary);
			text-align: left;
			flex: none;
		}
	}
</style>
