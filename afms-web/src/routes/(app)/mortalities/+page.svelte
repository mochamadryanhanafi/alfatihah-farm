<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah, weight } from '#lib/format/index';
	import { firstHref, nextHref } from '#lib/ternak/links';
	import { MORTALITY_PERIODS, type PeriodKey } from '#lib/ternak/period';
	import { MORTALITY_STATUS_LABEL, label, mortalityStatusTone } from '#lib/ternak/labels';
	import TernakPeriodBar from '#lib/ternak/TernakPeriodBar.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import ListActions from '#lib/ternakform/ListActions.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const s = $derived(data.summary);
	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	const retryHref = $derived(page.url.pathname + page.url.search);
	const hasCursor = $derived(Boolean(page.url.searchParams.get('cursor')));
	const carry = $derived({
		period: data.period.key,
		...(data.period.key === 'custom' && data.period.range ? { from: data.period.range.from, to: data.period.range.to } : {})
	});

	// TODO(design): label kartu stat ikut periode terpilih (kontrak 02 Q-12); DESIGN.md hanya menulis "Bulan Ini".
	const SUFFIX: Record<PeriodKey, string> = { today: 'Hari Ini', this_week: 'Minggu Ini', this_month: 'Bulan Ini', this_year: 'Tahun Ini', all: 'Seluruh Periode', custom: 'Rentang Dipilih' };
	const suffix = $derived(SUFFIX[data.period.key as PeriodKey]);

	// 💰 Kolom & kartu kerugian hanya bila server mengirim field (finance.view / mortality.approve); tidak pernah "Rp 0".
	const showLoss = $derived((s !== null && typeof s.loss_amount === 'number') || data.rows.some((r) => typeof r.loss_amount === 'number'));

	const columns = $derived<Column[]>([
		{ key: 'date', label: 'Tanggal' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'weight', label: 'Bobot Saat Mati', align: 'right' },
		...(showLoss ? [{ key: 'loss', label: 'Estimasi Kerugian', align: 'right' } as Column] : []),
		{ key: 'cause', label: 'Penyebab' },
		{ key: 'officer', label: 'Petugas' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	]);
</script>

<PageHeader title="Kematian Ternak" subtitle="Catatan kematian — bobot saat mati × harga per kg = estimasi kerugian; ternak keluar dari stok saat dicatat.">
	{#snippet actions()}
		<ListActions createHref={data.canCreate ? '/mortalities/new' : null} createLabel="Catat Kematian" />
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint Kematian belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
<!-- TODO(design): tombol Laporan (DESIGN.md §5.7) belum dibangun. -->

<TernakPeriodBar periods={MORTALITY_PERIODS} current={data.period.key} range={data.period.range} today={data.today} customInvalid={data.period.customInvalid} />

<div class="page" class:loading aria-busy={loading}>
	{#if s}
		<div class="grid4">
			<StatCard label="Mati {suffix}" value="{n(s.dead_count)} ekor" tone={s.dead_count > 0 ? 'danger' : 'neutral'} />
			{#if typeof s.loss_amount === 'number'}
				<StatCard label="Kerugian {suffix}" value={rupiah(s.loss_amount)} />
			{/if}
			<StatCard label="Menunggu Persetujuan" value={n(s.pending_approval_count)} tone={s.pending_approval_count > 0 ? 'warning' : 'neutral'} href="/mortalities?period={data.period.key}&status=reported" />
			<StatCard label="Total Ekor (sesuai filter)" value={data.page.total === undefined ? '—' : n(data.page.total)} />
		</div>
	{/if}

	<FilterBar q={data.filters.q ?? ''} placeholder="Cari eartag / penyebab" activeCount={data.advanced} resetHref="/mortalities?period={data.period.key}" hiddenFields={carry}>
		{#if data.pens && data.pens.length}
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Status</span>
			<select name="status">
				<option value="">Semua</option>
				{#each Object.entries(MORTALITY_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.status === k}>{v}</option>{/each}
			</select>
		</label>
	</FilterBar>

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Data kematian tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={retryHref}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada catatan kematian yang cocok dengan filter" description="Ubah kata kunci atau saringan, lalu coba lagi." />
			{:else}
				<EmptyState icon="rabbit" title="Belum ada catatan kematian pada periode ini" description="Pilih periode lain untuk melihat catatan sebelumnya." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'eartag'}<a href="/animals/{r.livestock.id}">{r.livestock.eartag}</a>
					{:else if c.key === 'pen'}{r.livestock.location?.pen_name ?? '—'}
					{:else if c.key === 'block'}{r.livestock.location?.block_code ?? '—'}
					{:else if c.key === 'weight'}{weight(r.death_weight_g)}
					{:else if c.key === 'loss'}{typeof r.loss_amount === 'number' ? rupiah(r.loss_amount) : '—'}
					{:else if c.key === 'cause'}{r.cause}
					{:else if c.key === 'officer'}{r.officer.name}
					{:else if c.key === 'status'}<Badge tone={mortalityStatusTone(r.status)}>{label(MORTALITY_STATUS_LABEL, r.status)}</Badge>
					{:else if c.key === 'act'}<span class="row-actions"><ActionLink icon="eye" label="Detail {r.number}" href="/mortalities/{r.id}" /></span>{/if}
				{/snippet}
				{#snippet footer()}
					<!-- Total kerugian sesuai filter tidak dikirim server (summary tidak mengikuti filter) → hanya jumlah ekor. -->
					<tr><td colspan={columns.length}>Total (sesuai filter): {data.page.total === undefined ? n(data.rows.length) : n(data.page.total)} ekor</td></tr>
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
