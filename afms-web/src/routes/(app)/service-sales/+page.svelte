<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import ListCard from '#lib/penjualan/ListCard.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import { docEntry, qtyText, serviceQty } from '#lib/penjualan/labels';
	import { firstHref, nextHref } from '#lib/penjualan/paging';
	import type { LegacyServiceNote } from '#lib/penjualan/types';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));
	const s = $derived(data.summary);
	const n = (v: number | string) => Number(v).toLocaleString('id-ID');

	const columns = $derived<Column[]>([
		{ key: 'so', label: 'No. SO' },
		{ key: 'order_date', label: 'Tanggal' },
		{ key: 'customer_name', label: 'Nama Customer', min: '160px' },
		{ key: 'item', label: 'Item' },
		{ key: 'qty', label: 'Jumlah', align: 'right' },
		...(data.canSeeMoney ? [{ key: 'price', label: 'Harga', align: 'right' as const }, { key: 'subtotal', label: 'Subtotal', align: 'right' as const }] : []),
		{ key: 'status', label: 'Status' },
		{ key: 'invoice', label: 'Invoice' }
	]);
	const legacyCols = $derived<Column[]>([
		{ key: 'number', label: 'No. Nota' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'customer', label: 'Nama Customer', min: '160px' },
		{ key: 'items', label: 'Item' },
		...(data.canSeeMoney ? [{ key: 'total', label: 'Total', align: 'right' as const }] : []),
		{ key: 'pdf', label: 'Cetak' }
	]);
	const legacyNext = (cursor: string) => {
		const u = new URLSearchParams(url.searchParams);
		u.set('lc', cursor);
		return `${url.pathname}?${u}`;
	};
	const legacyFirst = () => {
		const u = new URLSearchParams(url.searchParams);
		u.delete('lc');
		const q = u.toString();
		return q ? `${url.pathname}?${q}` : url.pathname;
	};
	const TABS = [
		{ key: 'aqiqah', label: 'Jasa Aqiqah' },
		{ key: 'fertilizer', label: 'Pupuk' }
	];
</script>

<PageHeader title="Jasa Aqiqah & Pupuk" subtitle="Ringkasan order jasa potong aqiqah dan pupuk — order baru dibuat lewat Sales Order.">
	{#snippet actions()}
		<!-- TODO(design): tombol ini belum ada di DESIGN.md -->
		{#if data.canSetServices}<Button href="/settings/master/sales-services" variant="secondary">Atur Jasa & Satuan</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Jasa Aqiqah & Pupuk" />{/if}

{#if s}
	<div class="stats">
		<StatCard
			label="Aqiqah Bulan Ini"
			value={serviceQty(s.aqiqah_this_month)}
			sub="{n(s.aqiqah_this_month.order_count)} order{s.aqiqah_this_month.amount === undefined ? '' : ' · ' + rupiah(s.aqiqah_this_month.amount)}"
		/>
		<StatCard
			label="Pupuk Bulan Ini"
			value={serviceQty(s.fertilizer_this_month)}
			sub="{n(s.fertilizer_this_month.order_count)} order{s.fertilizer_this_month.amount === undefined ? '' : ' · ' + rupiah(s.fertilizer_this_month.amount)}"
		/>
		{#if s.filtered.amount !== undefined}<StatCard label="Total (sesuai filter)" value={rupiah(s.filtered.amount)} />{/if}
	</div>
{/if}

<nav class="tabs" aria-label="Jenis jasa">
	{#each TABS as t (t.key)}
		<a href="?kind={t.key}" class:on={data.kind === t.key} aria-current={data.kind === t.key ? 'page' : undefined}>{t.label}</a>
	{/each}
</nav>

<FilterBar q={data.query.q ?? ''} placeholder="Cari no. SO atau customer…" resetHref="/service-sales?kind={data.kind}" hiddenFields={{ kind: data.kind }} />

<div class="body" class:loading aria-busy={loading}>
	<ListCard
		loadError={data.loadError}
		retryHref={url.pathname + url.search}
		count={data.rows.length}
		filtered={data.filtered}
		icon="shopping-cart"
		emptyTitle="Belum ada order {data.kind === 'fertilizer' ? 'pupuk' : 'jasa aqiqah'}"
		emptyDescription="Order jasa dibuat lewat Sales Order dengan baris Jasa Aqiqah & Pupuk."
		filteredTitle="Tidak ada order yang cocok"
		filteredDescription="Coba ubah kata kunci."
		resetHref="/service-sales?kind={data.kind}"
	>
		<DataTable {columns} rows={data.rows} rowKey={(r, i) => `${r.sales_order.number}-${i}`}>
			{#snippet cell(r, c)}
				{#if c.key === 'so'}
					<DocLink base="/sales-orders" number={r.sales_order.number} id={r.sales_order.id} canOpen={r.sales_order.can_open} />
				{:else if c.key === 'order_date'}
					{date(r.order_date)}
				{:else if c.key === 'customer_name'}
					{r.customer_name}
				{:else if c.key === 'item'}
					{r.service_name}
				{:else if c.key === 'qty'}
					{qtyText(n(r.qty), r.unit)}
				{:else if c.key === 'price'}
					{r.unit_price === undefined ? '—' : rupiah(r.unit_price)}
				{:else if c.key === 'subtotal'}
					{r.subtotal_amount === undefined ? '—' : rupiah(r.subtotal_amount)}
				{:else if c.key === 'status'}
					{#if r.sales_order.status}{@const e = docEntry('sales_order', r.sales_order.status)}<Badge tone={e.tone}>{e.label}</Badge>{:else}<span class="muted">—</span>{/if}
				{:else if r.invoice}
					<DocLink base="/invoices" number={r.invoice.number} id={r.invoice.id} canOpen={r.invoice.can_open} />
				{:else}
					<span class="muted">Belum di-submit, belum ada invoice</span>
				{/if}
			{/snippet}
		</DataTable>
		{#if s}<p class="foot"><strong>Total {n(s.filtered.order_count)} order</strong> (sesuai filter) · {serviceQty(s.filtered)}</p>{/if}
		<Pagination
			shown={data.rows.length}
			total={data.page.total}
			hasMore={data.page.has_more}
			nextHref={data.page.next_cursor ? nextHref(url, data.page.next_cursor) : undefined}
			firstHref={data.query.cursor ? firstHref(url) : undefined}
		/>
	</ListCard>
</div>

{#if data.legacy.error || data.legacy.rows.length > 0}
	<section class="legacy" aria-labelledby="legacy-h">
		<h2 id="legacy-h">Riwayat Sebelum Digabung ke Sales Order</h2>
		<p class="muted">Catatan {data.kind === 'fertilizer' ? 'pupuk' : 'jasa aqiqah'} dari sebelum digabung ke Sales Order. Hanya dapat dilihat dan dicetak.</p>
		{#if data.legacy.error}
			<p class="banner danger" role="alert">{data.legacy.error}</p>
		{:else}
			<Card pad={false}>
				<DataTable columns={legacyCols} rows={data.legacy.rows} rowKey={(r: LegacyServiceNote) => r.id}>
					{#snippet cell(r: LegacyServiceNote, c)}
						{#if c.key === 'number'}
							{r.number}
						{:else if c.key === 'date'}
							{date(r.date)}
						{:else if c.key === 'customer'}
							{r.customer.name}
						{:else if c.key === 'items'}
							{#each r.items as it, i (i)}<div>{it.name} · {it.qty} {it.unit}</div>{/each}
						{:else if c.key === 'total'}
							{r.total_amount === undefined ? '—' : rupiah(r.total_amount)}
						{:else if r.allowed_actions.includes('view_pdf')}
							<a href="/service-sales/{r.id}/pdf" target="_blank" rel="noopener">PDF</a>
						{:else}
							<span class="muted">—</span>
						{/if}
					{/snippet}
				</DataTable>
				<Pagination
					shown={data.legacy.rows.length}
					total={data.legacy.page.total}
					hasMore={data.legacy.page.has_more}
					nextHref={data.legacy.page.next_cursor ? legacyNext(data.legacy.page.next_cursor) : undefined}
					firstHref={data.legacyCursor ? legacyFirst() : undefined}
				/>
			</Card>
		{/if}
	</section>
{/if}

<style>
	.legacy {
		margin-top: 24px;
		display: grid;
		gap: 8px;
	}
	.legacy h2 {
		margin: 0;
		font: 600 16px/24px var(--font-sans);
	}
	.legacy p {
		margin: 0;
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 16px;
	}
	/* 2 kartu tanpa izin keuangan, 3 dengan izin: kartu ketiga selebar baris di layar sempit, sejajar di layar lebar. */
	.stats > :global(:nth-child(3)) {
		grid-column: 1 / -1;
	}
	@media (min-width: 1000px) {
		.stats {
			grid-template-columns: none;
			grid-auto-flow: column;
			grid-auto-columns: minmax(0, 1fr);
		}
		.stats > :global(:nth-child(3)) {
			grid-column: auto;
		}
	}
	.foot {
		margin: 0;
		padding: 12px 16px;
		background: var(--color-bg);
		border-top: var(--border-width) solid var(--color-border);
		font: 400 14px/20px var(--font-sans);
	}
	.tabs {
		display: flex;
		gap: 4px;
		margin-bottom: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.tabs a {
		min-height: 44px;
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border-bottom: 2px solid transparent;
		color: var(--color-text-secondary);
		text-decoration: none;
		font: 600 14px/20px var(--font-sans);
	}
	.tabs a.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-600);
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
	}
</style>
