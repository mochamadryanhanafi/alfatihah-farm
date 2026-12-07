<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import { firstHref, nextHref } from '#lib/ternak/links';
	import { EXIT_PERIODS } from '#lib/ternak/period';
	import { EXIT_CATEGORY_LABEL, EXIT_SOURCE_LABEL, exitCategoryTone, label } from '#lib/ternak/labels';
	import TernakPeriodBar from '#lib/ternak/TernakPeriodBar.svelte';
	import type { Exit } from '#lib/ternak/types';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import ListActions from '#lib/ternakform/ListActions.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const s = $derived(data.summary);
	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	const retryHref = $derived(page.url.pathname + page.url.search);
	const hasCursor = $derived(Boolean(page.url.searchParams.get('cursor')));
	const carry = $derived({
		period: data.period.key,
		...(data.period.key === 'custom' && data.period.range ? { from: data.period.range.from, to: data.period.range.to } : {})
	});

	const columns: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'category', label: 'Kategori Keluar' },
		{ key: 'pen', label: 'Kandang Asal' },
		{ key: 'block', label: 'Blok Asal' },
		{ key: 'weight', label: 'Bobot saat Keluar', align: 'right' },
		{ key: 'ref', label: 'Referensi Transaksi' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];

	/** Tautan dokumen sumber hanya untuk Kematian (rute milik modul ini); invoice/pemotongan tampil sebagai teks. */
	const refHref = (r: Exit) => (r.source.type === 'mortality' && r.source.can_open && r.source.id ? `/mortalities/${r.source.id}` : null);
	const refText = (r: Exit) => r.source.number ?? (r.source.type === 'manual' ? label(EXIT_SOURCE_LABEL, 'manual') : '—');
</script>

<PageHeader title="Ternak Keluar" subtitle="Pantauan ternak yang keluar dari farm — terjual, mati, dan dipotong dicatat otomatis oleh modul masing-masing.">
	{#snippet actions()}
		<ListActions exportAction={data.canExport ? `?/export&${page.url.searchParams}` : null} exportError={form?.exportError} createHref={data.canCreate ? '/exits/new' : null} createLabel="Catat Ternak Keluar" />
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint Ternak Keluar belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<TernakPeriodBar periods={EXIT_PERIODS} current={data.period.key} range={data.period.range} today={data.today} customInvalid={data.period.customInvalid} />

<div class="page" class:loading aria-busy={loading}>
	{#if s}
		<div class="grid4">
			<StatCard label="Total Terjual" value={n(s.sold_count)} />
			<StatCard label="Total Mati" value={n(s.dead_count)} />
			<StatCard label="Total Dipotong" value={n(s.slaughtered_count)} />
			<StatCard label="Total Ternak Keluar" value={n(s.total_count)} />
		</div>
	{/if}

	<FilterBar q={data.filters.q ?? ''} placeholder="Cari nomor / eartag" activeCount={data.advanced} resetHref="/exits?period={data.period.key}" hiddenFields={carry}>
		{#if data.pens && data.pens.length}
			<label>
				<span>Kandang Asal</span>
				<select name="pen_id">
					<option value="">Semua</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Kategori Keluar</span>
			<select name="category">
				<option value="">Semua</option>
				{#each Object.entries(EXIT_CATEGORY_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.category === k}>{v}</option>{/each}
			</select>
		</label>
	</FilterBar>

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Ternak keluar tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={retryHref}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada ternak keluar yang cocok dengan filter" description="Ubah kata kunci atau saringan, lalu coba lagi." />
			{:else}
				<EmptyState icon="rabbit" title="Belum ada ternak keluar pada periode ini" description="Penjualan, kematian, dan pemotongan tercatat otomatis di sini. Pilih periode lain untuk melihat catatan sebelumnya." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'eartag'}<a href="/animals/{r.livestock.id}">{r.livestock.eartag}</a>
					{:else if c.key === 'category'}<Badge tone={exitCategoryTone(r.category)}>{label(EXIT_CATEGORY_LABEL, r.category)}</Badge>
					{:else if c.key === 'pen'}{r.origin_location?.pen_name ?? '—'}
					{:else if c.key === 'block'}{r.origin_location?.block_code ?? '—'}
					{:else if c.key === 'weight'}{r.exit_weight_g === null ? '—' : weight(r.exit_weight_g)}
					{:else if c.key === 'ref'}{#if refHref(r)}<a href={refHref(r)}>{refText(r)}</a>{:else}{refText(r)}{/if}
					{:else if c.key === 'act'}<ActionLink icon="eye" label="Detail {r.number}" href="/exits/{r.id}" />{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={hasCursor ? firstHref(new URL(page.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.grid4 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
