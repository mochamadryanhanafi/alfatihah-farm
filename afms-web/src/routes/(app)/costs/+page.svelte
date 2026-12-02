<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { date, percent, rupiah } from '#lib/format/index';
	import { EXPENSE_GROUP_LABEL, EXPENSE_SOURCE_LABEL, EXPENSE_STATUS_LABEL, expenseStatusTone, label, sourceTone } from '#lib/keuangan/labels';
	import PeriodFields from '#lib/keuangan/PeriodFields.svelte';
	import { INVALID_CUSTOM_MESSAGE, rangeText } from '#lib/keuangan/period';
	import type { Expense } from '#lib/keuangan/types';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	const columns: Column[] = [
		{ key: 'number', label: 'No.', min: '150px' },
		{ key: 'date', label: 'Tanggal', min: '110px' },
		{ key: 'category', label: 'Kategori' },
		{ key: 'description', label: 'Keterangan', min: '160px' },
		{ key: 'allocation', label: 'Alokasi' },
		{ key: 'source', label: 'Sumber' },
		{ key: 'amount', label: 'Nominal', align: 'right', min: '120px' },
		{ key: 'status', label: 'Status' },
		{ key: 'actions', label: 'Aksi' }
	];

	function allocation(e: Expense): string {
		const a = e.allocation;
		const parts = [a.pen?.name, a.livestock?.eartag, a.partner?.name, a.product?.name].filter(Boolean);
		return parts.length ? parts.join(' · ') : '—';
	}

	/** Tautan kelompok: pertahankan saringan lain, ganti `group`, buang kursor. */
	function groupHref(group: string): string {
		const u = new URLSearchParams(appPage.url.search);
		u.delete('cursor');
		u.set('group', group);
		return `/costs?${u}`;
	}

	const range = $derived(s ? (s.period_from && s.period_to ? rangeText(s.period_from, s.period_to, date) : 'Semua periode') : '');
</script>

<PageHeader title="Biaya" subtitle="Seluruh biaya — manual dan otomatis dari sistem (pakan, kesehatan, pemotongan, pembelian ternak …).">
	{#snippet actions()}
		{#if data.canExport}<ExportButtons formats={[{ format: 'xlsx', label: 'Excel', action: `?/export&${appPage.url.searchParams}` }, { format: 'csv', label: 'CSV', action: `?/export&${appPage.url.searchParams}` }]} />{/if}
		{#if data.canManage}<Button href="/costs/new">Input Biaya</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.period.invalid}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{INVALID_CUSTOM_MESSAGE}</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Biaya tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else}
		{#if s}
			<div class="top">
				<Card>
					<div class="card-head"><h3>Total Biaya (posted, sesuai filter)</h3></div>
					<p class="big">{rupiah(s.total_amount)}</p>
					<p class="muted">{s.row_count.toLocaleString('id-ID')} baris · {range}</p>
					<!-- TODO(design): grafik kecil pada kartu Total tidak punya sumber data di kontrak 06 §5.1 (summary tanpa deret waktu). -->
				</Card>
				<Card pad={false}>
					<div class="card-head padded"><h3>Rincian per Kelompok Biaya</h3></div>
					{#if s.groups.length}
						<div class="scroll">
							<table class="groups">
								<thead>
									<tr>
										<th scope="col">Kelompok</th>
										<th scope="col" class="r">Transaksi</th>
										<th scope="col" class="r">Total</th>
										<th scope="col" class="r">%</th>
										<th scope="col"><span class="sr">Proporsi</span></th>
									</tr>
								</thead>
								<tbody>
									{#each s.groups as g (g.group)}
										<tr>
											<th scope="row"><a href={groupHref(g.group)}>{label(EXPENSE_GROUP_LABEL, g.group)}</a></th>
											<td class="r">{g.count.toLocaleString('id-ID')}</td>
											<td class="r">{rupiah(g.total_amount)}</td>
											<td class="r">{percent(g.share_percent)}</td>
											<td class="bar" aria-hidden="true"><span class="track"><span class="fill" style:width="{Math.min(100, Math.max(0, g.share_percent))}%"></span></span></td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{:else}
						<p class="muted padded">Belum ada biaya posted pada saringan ini.</p>
					{/if}
				</Card>
			</div>
		{/if}

		<FilterBar q={data.q.q ?? ''} placeholder="Cari nomor, keterangan, eartag…" activeCount={data.activeCount} resetHref="/costs">
			<PeriodFields period={data.period.period} from={data.period.from} to={data.period.to} />
			<label>
				<span>Kategori</span>
				<select name="category_id">
					<option value="">Semua</option>
					{#each data.categories as c (c.id)}
						<option value={c.id} selected={c.id === data.q.category_id}>{c.label}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Kelompok</span>
				<select name="group">
					<option value="">Semua</option>
					{#each Object.entries(EXPENSE_GROUP_LABEL) as [k, v] (k)}
						<option value={k} selected={k === data.q.group}>{v}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(EXPENSE_STATUS_LABEL) as [k, v] (k)}
						<option value={k} selected={k === data.q.status}>{v}</option>
					{/each}
				</select>
			</label>
			<!-- TODO(design): saringan Farm, Kandang, Mitra, Supplier (DESIGN.md §10.2) menunggu endpoint lookup (pen_id/supplier_id ada di kontrak, lookup-nya belum). -->
		</FilterBar>

		<Card pad={false}>
			{#if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada biaya yang cocok" description="Tidak ada biaya yang cocok dengan pencarian atau saringan Anda. Ubah saringan atau setel ulang.">
						<a class="retry" href="/costs">Reset</a>
					</EmptyState>
				{:else}
					<EmptyState icon="handshake" title="Belum ada biaya" description="Biaya yang dicatat manual maupun otomatis dari sistem akan tampil di sini.">
						{#if data.canManage}<Button href="/costs/new">Input Biaya</Button>{/if}
					</EmptyState>
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'number'}
							<a href="/costs/{r.id}">{r.number}</a>
						{:else if c.key === 'date'}
							{date(r.date)}
						{:else if c.key === 'category'}
							{r.category.name}
							<span class="sub">{label(EXPENSE_GROUP_LABEL, r.group)}</span>
						{:else if c.key === 'description'}
							{r.description ?? '—'}
							{#if r.status === 'void' && r.void_reason}<span class="sub">Alasan void: {r.void_reason}</span>{/if}
						{:else if c.key === 'allocation'}
							{allocation(r)}
						{:else if c.key === 'source'}
							<Badge tone={sourceTone(r.source)}>{label(EXPENSE_SOURCE_LABEL, r.source)}</Badge>
						{:else if c.key === 'amount'}
							<span class:struck={r.status === 'void'}>{rupiah(r.amount)}</span>
						{:else if c.key === 'status'}
							<Badge tone={expenseStatusTone(r.status)}>{label(EXPENSE_STATUS_LABEL, r.status)}</Badge>
						{:else if c.key === 'actions'}
							<span class="acts">
								<a href="/costs/{r.id}" aria-label="Lihat detail {r.number}">Detail</a>
								{#if r.allowed_actions.includes('edit')}<a href="/costs/{r.id}/edit" aria-label="Ubah {r.number}">Ubah</a>{/if}
							</span>
						{/if}
					{/snippet}
					{#snippet footer()}
						{#if s}
							<tr>
								<th scope="row" colspan="6" class="foot">Total posted (seluruh hasil filter)</th>
								<td class="r">{rupiah(s.total_amount)}</td>
								<td colspan="2"></td>
							</tr>
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			{/if}
		</Card>
		<p class="note">Biaya <strong>Sistem</strong> dan biaya di periode yang sudah ditutup hanya dikoreksi lewat Adjustment.</p>
	{/if}
</div>

<style>
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.banner {
		margin: 0 0 12px;
	}
	.top {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 960px) {
		.top {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
	.card-head h3 {
		margin: 0 0 8px;
		font: 600 16px/24px var(--font-sans);
	}
	.padded {
		padding: 20px 20px 0;
	}
	p.padded {
		padding-bottom: 20px;
	}
	.big {
		margin: 0;
		font: 700 28px/36px var(--font-sans);
	}
	.muted {
		margin: 2px 0 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.scroll {
		overflow-x: auto;
	}
	.groups {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	.groups th,
	.groups td {
		padding: 10px 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		text-align: left;
		font-weight: 400;
		font-variant-numeric: tabular-nums;
	}
	.groups thead th {
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		background: var(--color-bg);
	}
	.groups tbody th {
		font-weight: 500;
	}
	.r {
		text-align: right !important;
	}
	.bar {
		width: 30%;
		min-width: 80px;
	}
	.track {
		display: block;
		height: 8px;
		border-radius: 4px;
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		background: var(--color-brand-600);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.struck {
		text-decoration: line-through;
		color: var(--color-text-secondary);
	}
	.acts {
		display: inline-flex;
		gap: 12px;
	}
	.acts a {
		display: inline-flex;
		align-items: center;
		min-height: 24px;
	}
	@media (max-width: 720px) {
		.acts a {
			min-height: 44px;
		}
	}
	.foot {
		text-align: right;
		padding: 12px;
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
