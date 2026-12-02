<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { compactRupiah } from '#lib/dashboard/chart';
	import { bucketLabel, percent, rupiah } from '#lib/format/index';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import PeriodFields from '#lib/keuangan/PeriodFields.svelte';
	import { INVALID_CUSTOM_MESSAGE } from '#lib/keuangan/period';
	import BarChart from '#lib/ui/charts/BarChart.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const margin = (m: number | null) => (m === null ? '—' : percent(m));

	const columns = $derived<Column[]>([
		{ key: 'name', label: data.view === 'pen' ? 'Kandang' : 'Produk', min: '160px' },
		...(data.view === 'pen' ? [{ key: 'head', label: 'Ekor', align: 'right' as const }] : []),
		{ key: 'revenue', label: 'Pendapatan', align: 'right', min: '120px' },
		{ key: 'cost', label: 'Total Biaya', align: 'right', min: '120px' },
		{ key: 'profit', label: 'Profit', align: 'right', min: '120px' },
		{ key: 'margin', label: 'Margin', align: 'right' }
	]);

	function tabHref(view: string): string {
		const u = new URLSearchParams(appPage.url.search);
		u.set('view', view);
		return `/profitability?${u}`;
	}
	const isEmpty = $derived(!data.loadError && data.rows.length === 0);
</script>

<PageHeader title="Profitabilitas" subtitle="Pendapatan − Pembelian − Pakan − Obat − Pemotongan − Transport − Tenaga Kerja − Operasional = Profit.">
	{#snippet actions()}
		{#if data.canExport}<ExportButtons formats={[{ format: 'pdf', label: 'Cetak/PDF', action: `?/export&${appPage.url.searchParams}` }, { format: 'xlsx', label: 'Excel', action: `?/export&${appPage.url.searchParams}` }, { format: 'csv', label: 'CSV', action: `?/export&${appPage.url.searchParams}` }]} />{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Data contoh: endpoint profitabilitas belum diimplementasikan di API, angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.period.invalid}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{INVALID_CUSTOM_MESSAGE}</span>
	</p>
{/if}

<form class="filters" method="GET" role="search" aria-label="Filter periode">
	<input type="hidden" name="view" value={data.view} />
	<PeriodFields period={data.period.period} from={data.period.from} to={data.period.to} />
	<!-- TODO(design): saringan Farm (DESIGN.md §10.4) menunggu lookup farm. -->
	<div class="act">
		<button type="submit" class="go">Tampilkan</button>
		<a href="/profitability">Reset</a>
	</div>
</form>

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Profitabilitas tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if isEmpty}
		<Card pad={false}>
			<EmptyState icon="chart-column" title="Belum ada data profitabilitas" description="Tidak ada pendapatan atau biaya posted pada periode ini. Coba ubah periode.">
				<a class="retry" href="/profitability?period=all">Lihat semua periode</a>
			</EmptyState>
		</Card>
	{:else if s}
		<div class="grid4">
			<StatCard label="Pendapatan" value={rupiah(s.revenue_amount)} tone="success" />
			<StatCard label="Total Biaya" value={rupiah(s.cost_amount)} tone="warning" />
			<StatCard label="Profit" value={rupiah(s.profit_amount)} tone={s.profit_amount < 0 ? 'danger' : 'neutral'} />
			<StatCard label="Margin" value={margin(s.margin_percent)} sub="profit ÷ pendapatan" tone={s.margin_percent !== null && s.margin_percent < 0 ? 'danger' : 'neutral'} />
		</div>

		<div class="two">
			<Card>
				<h3>Laporan Laba Rugi</h3>
				<!-- TODO(design): rincian 7 kelompok biaya + persen (DESIGN.md §10.4) tidak ada di respons /v1/profitability (hanya cost_amount total); tampil total saja. -->
				<table class="pl">
					<tbody>
						<tr><th scope="row">Pendapatan</th><td>{rupiah(s.revenue_amount)}</td></tr>
						<tr><th scope="row">Total Biaya</th><td>{rupiah(s.cost_amount)}</td></tr>
						<tr class="total"><th scope="row">Profit</th><td class:neg={s.profit_amount < 0}>{rupiah(s.profit_amount)}</td></tr>
						<tr><th scope="row">Margin</th><td>{margin(s.margin_percent)}</td></tr>
					</tbody>
				</table>
			</Card>
			{#if data.monthly && data.monthly.length}
				{@const m = data.monthly}
				<Card>
					<h3>Tren Bulanan — {m.length} Bulan Terakhir</h3>
					{#if data.monthlySample}<p class="muted">Data contoh: tren dashboard belum tersedia di API. Tren tidak mengikuti filter periode.</p>{/if}
					<BarChart
						labels={m.map((x) => bucketLabel(x.month))}
						bars={[
							{ name: 'Pendapatan', color: 'var(--chart-3)', values: m.map((x) => x.revenue_amount) },
							{ name: 'Biaya', color: 'var(--chart-4)', values: m.map((x) => x.expense_amount) }
						]}
						line={{ name: 'Profit', color: 'var(--chart-1)', values: m.map((x) => x.profit_amount) }}
						format={rupiah}
						axisFormat={compactRupiah}
						caption="Pendapatan, biaya, dan profit per bulan"
					/>
					<!-- TODO(design): donat komposisi biaya (disembunyikan di HP) menunggu rincian kelompok biaya dari API. -->
				</Card>
			{/if}
		</div>

		<nav class="tabs" aria-label="Tampilan profit">
			<a href={tabHref('pen')} aria-current={data.view === 'pen' ? 'page' : undefined} class:on={data.view === 'pen'}>Profit per Kandang</a>
			<a href={tabHref('product')} aria-current={data.view === 'product' ? 'page' : undefined} class:on={data.view === 'product'}>Profit per Produk</a>
		</nav>

		<Card pad={false}>
			<DataTable {columns} rows={data.rows} rowKey={(r) => `${r.pen_id ?? r.product_group ?? ''}|${r.name}`}>
				{#snippet cell(r, c)}
					{#if c.key === 'name'}
						{r.name}
					{:else if c.key === 'head'}
						{r.head_count === null ? '—' : r.head_count.toLocaleString('id-ID')}
					{:else if c.key === 'revenue'}
						{rupiah(r.revenue_amount)}
					{:else if c.key === 'cost'}
						{rupiah(r.cost_amount)}
					{:else if c.key === 'profit'}
						<span class:neg={r.profit_amount < 0}>{rupiah(r.profit_amount)}</span>
					{:else if c.key === 'margin'}
						<span class:neg={r.margin_percent !== null && r.margin_percent < 0}>{margin(r.margin_percent)}</span>
					{/if}
				{/snippet}
				{#snippet footer()}
					<tr>
						<th scope="row" colspan={data.view === 'pen' ? 2 : 1} class="foot">Total</th>
						<td class="r">{rupiah(s.revenue_amount)}</td>
						<td class="r">{rupiah(s.cost_amount)}</td>
						<td class="r">{rupiah(s.profit_amount)}</td>
						<td class="r">{margin(s.margin_percent)}</td>
					</tr>
				{/snippet}
			</DataTable>
		</Card>
		<p class="note">
			Hanya pendapatan dan biaya <strong>posted</strong> yang dihitung. Profit = pendapatan − biaya; margin = profit ÷ pendapatan.
			{#if data.view === 'pen'}Biaya dan pendapatan tanpa alokasi kandang digabung pada baris “Tanpa kandang (umum)”.{/if}
		</p>
	{/if}
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
		margin-bottom: 16px;
	}
	.filters :global(label) {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.filters :global(select),
	.filters :global(input[type='date']) {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.act {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.go {
		min-height: var(--size-control);
		padding: 0 16px;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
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
	@media (min-width: 960px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.two {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 960px) {
		.two {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
	h3 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.muted {
		margin: 0 0 8px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.pl {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	.pl th,
	.pl td {
		padding: 10px 0;
		border-bottom: var(--border-width) solid var(--color-border);
		text-align: left;
		font-variant-numeric: tabular-nums;
	}
	.pl td {
		text-align: right;
	}
	.pl th {
		font-weight: 500;
	}
	.pl .total th,
	.pl .total td {
		font-weight: 700;
	}
	.neg {
		color: var(--color-danger);
	}
	.tabs {
		display: flex;
		gap: 4px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 16px;
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.tabs a.on {
		border-bottom-color: var(--color-brand-600);
		color: var(--color-brand-700);
		font-weight: 600;
	}
	.foot {
		text-align: right;
		padding: 12px;
	}
	.r {
		text-align: right;
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
