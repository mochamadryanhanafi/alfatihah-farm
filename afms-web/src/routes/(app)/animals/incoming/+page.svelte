<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import { firstHref, nextHref } from '#lib/ternak/links';
	import { INTAKE_PERIODS } from '#lib/ternak/period';
	import { ORIGIN_LABEL, SEX_LABEL, label } from '#lib/ternak/labels';
	import TernakPeriodBar from '#lib/ternak/TernakPeriodBar.svelte';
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
	import type { Intake } from '#lib/ternak/types';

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
		{ key: 'entry_date', label: 'Tanggal Masuk' },
		{ key: 'source', label: 'Supplier' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'breed', label: 'Ras' },
		{ key: 'sex', label: 'Kelamin' },
		{ key: 'weight', label: 'Bobot Awal', align: 'right' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' }
	];

	/** Supplier kosong → label asal (mis. "Lahir di Farm") — kontrak 02 §4.4. */
	const source = (r: Intake) => r.source_name ?? label(ORIGIN_LABEL, r.origin);
	const byDateTotal = $derived((s?.by_date ?? []).reduce((sum, d) => sum + d.count, 0));
</script>

<PageHeader title="Ternak Masuk" subtitle="Ternak yang masuk ke farm pada periode: supplier, tanggal masuk, bobot awal, jenis kelamin.">
	{#snippet actions()}
		<ListActions
			exportAction={data.canExport ? `?/export&${page.url.searchParams}` : null}
			exportError={form?.exportError}
			importHref={data.importHref}
			createHref={data.canIntake ? '/animals/incoming/new' : null}
			createLabel="Catat Ternak Masuk"
		/>
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint Ternak Masuk belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<TernakPeriodBar periods={INTAKE_PERIODS} current={data.period.key} range={data.period.range} today={data.today} customInvalid={data.period.customInvalid} />

<div class="page" class:loading aria-busy={loading}>
	{#if s}
		<div class="grid4">
			<StatCard label="Jumlah Masuk" value="{n(s.intake_count)} ekor" />
			<StatCard label="Total Bobot Awal" value={weight(s.total_initial_weight_g)} />
			<StatCard label="Supplier Utama" value={s.top_supplier ? s.top_supplier.name : '-'} sub={s.top_supplier ? `${n(s.top_supplier.count)} ekor` : undefined} />
			<StatCard label="Rata-rata Bobot Awal" value={s.intake_count ? weight(s.avg_initial_weight_g) : '-'} />
		</div>
	{/if}

	<FilterBar q={data.filters.q ?? ''} placeholder="Cari eartag" activeCount={data.advanced} resetHref="/animals/incoming?period={data.period.key}" hiddenFields={carry}>
		{#if data.pens && data.pens.length}
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		{#if data.suppliers && data.suppliers.length}
			<label>
				<span>Supplier</span>
				<select name="supplier_id">
					<option value="">Semua</option>
					{#each data.suppliers as p (p.id)}<option value={p.id} selected={data.filters.supplier_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Asal</span>
			<select name="origin">
				<option value="">Semua</option>
				{#each Object.entries(ORIGIN_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.origin === k}>{v}</option>{/each}
			</select>
		</label>
	</FilterBar>

	<div class="two">
		<Card pad={false}>
			<h2 class="card-title">Daftar Ternak Masuk</h2>
			{#if data.loadError}
				<EmptyState icon="circle-alert" title="Ternak masuk tidak dapat dimuat" description={data.loadError}>
					<a class="retry" href={retryHref}>Coba lagi</a>
				</EmptyState>
			{:else if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada ternak masuk yang cocok" description="Ubah kata kunci atau saringan, lalu coba lagi." />
				{:else}
					<EmptyState icon="rabbit" title="Belum ada ternak masuk pada periode ini" description="Pilih periode lain untuk melihat catatan sebelumnya." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'entry_date'}{date(r.entry_date)}
						{:else if c.key === 'source'}{source(r)}
						{:else if c.key === 'eartag'}<a href="/animals/{r.livestock.id}">{r.livestock.eartag}</a>
						{:else if c.key === 'breed'}{r.livestock.breed_name ?? '—'}
						{:else if c.key === 'sex'}{label(SEX_LABEL, r.livestock.sex)}
						{:else if c.key === 'weight'}{weight(r.initial_weight_g)}
						{:else if c.key === 'pen'}{r.placement.pen_name}
						{:else if c.key === 'block'}{r.placement.block_code ?? '—'}{/if}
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

		<Card pad={false}>
			<h2 class="card-title">Ringkasan per Tanggal</h2>
			<!-- TODO(design): DESIGN.md §5.2 "per Tanggal & Supplier" (+ Total Bobot per baris); kontrak 02 §5.9 `summary.by_date` hanya memuat tanggal & jumlah. -->
			{#if s && s.by_date.length}
				<DataTable columns={[{ key: 'date', label: 'Tanggal' }, { key: 'count', label: 'Jumlah', align: 'right' }]} rows={s.by_date} rowKey={(d) => d.date}>
					{#snippet cell(d, c)}
						{#if c.key === 'date'}{date(d.date)}{:else}{n(d.count)} ekor{/if}
					{/snippet}
					{#snippet footer()}
						<tr><td>Total</td><td style="text-align: right">{n(byDateTotal)} ekor</td></tr>
					{/snippet}
				</DataTable>
			{:else}
				<p class="muted">Belum ada data pada periode ini.</p>
			{/if}
		</Card>
	</div>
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
	.two {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	@media (min-width: 1100px) {
		.two {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		}
	}
	.card-title {
		margin: 0;
		padding: 16px 16px 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.muted {
		margin: 0;
		padding: 0 16px 16px;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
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
