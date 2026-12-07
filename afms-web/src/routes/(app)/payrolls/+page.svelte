<script lang="ts">
	import { navigating, page } from '$app/state';
	import { rupiah } from '#lib/format/index';
	import { cursorHref as nextHref, firstPageHref as firstHref } from '#lib/tim/helpers';
	import { monthLabel } from '#lib/tim/helpers';
	import { label, PAYROLL_STATUS_LABEL, PAYROLL_STATUS_TONE } from '#lib/tim/labels';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimScore from '#lib/tim/TimScore.svelte';
	import type { Payroll } from '#lib/tim/types';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');
	const q = (over: Record<string, string>) => {
		const u = new URLSearchParams();
		const base = { month: s?.month ?? data.query.month, status: data.query.status, ...over };
		for (const [k, v] of Object.entries(base)) if (v) u.set(k, v);
		const str = u.toString();
		return str ? `/payrolls?${str}` : '/payrolls';
	};

	// TODO(design): kolom Gaji Pokok/Insentif/Lembur/Bonus/Potongan (DESIGN.md §7.5) hanya ada di detail (kontrak §4.9) → daftar menampilkan
	// Total saja; "No." tidak ada di kontrak; tombol Laporan dan cetak slip belum dibuat.
	const columns: Column[] = [
		{ key: 'month', label: 'Periode' },
		{ key: 'employee', label: 'ABK', min: '160px' },
		{ key: 'total', label: 'Total', align: 'right' },
		{ key: 'score', label: 'Skor' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="Gaji Tim Kandang" subtitle="Slip gaji per ABK per periode: draft → disetujui → dibayar (tercatat sebagai biaya Gaji ABK).">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/payrolls/new">Buat Slip Gaji</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<TimSampleBanner what="Endpoint Gaji Tim Kandang" />{/if}

{#if s && s.available_months.length > 0 && !data.query.employee_id}
	<div class="periods" role="group" aria-label="Periode">
		{#each s.available_months as m (m)}
			<a href={q({ month: m, cursor: '' })} class:on={s.month === m} aria-current={s.month === m ? 'true' : undefined}>{monthLabel(m)}</a>
		{/each}
	</div>
{/if}

{#if s}
	<div class="grid4" class:loading>
		{#if s.total_amount !== undefined}<StatCard label="Total gaji periode ini" value={rupiah(s.total_amount)} />{/if}
		<StatCard label="ABK" value="{n(s.employee_count)} ABK" />
		<StatCard label="Disetujui" value="{n(s.approved_count)} disetujui" href={q({ status: 'approved', cursor: '' })} />
		<StatCard label="Dibayar" value="{n(s.paid_count)} dibayar" href={q({ status: 'paid', cursor: '' })} />
	</div>
{/if}

<div class="statusbar" role="group" aria-label="Status">
	<a href={q({ status: '', cursor: '' })} class:on={!data.query.status}>Semua</a>
	{#each ['draft', 'approved', 'paid'] as st (st)}
		<a href={q({ status: st, cursor: '' })} class:on={data.query.status === st}>{label(PAYROLL_STATUS_LABEL, st)}</a>
	{/each}
</div>

<div class="body" class:loading aria-busy={loading}>
	{#if data.loadError}
		<TimLoadError title="Gaji tidak dapat dimuat" message={data.loadError} href="/payrolls" />
	{:else}
		<Card pad={false}>
			{#if data.items.length === 0}
				{#if data.filtered}
					<EmptyState icon="circle-alert" title="Tidak ada slip gaji yang cocok" description="Tidak ada slip gaji yang cocok dengan saringan Anda. Ubah saringan atau reset." />
				{:else}
					<EmptyState icon="circle-alert" title="Belum ada slip gaji" description="Belum ada slip gaji untuk periode ini." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.items as Payroll[]} rowKey={(p) => p.id}>
					{#snippet cell(p, c)}
						{#if c.key === 'month'}{monthLabel(p.month)}
						{:else if c.key === 'employee'}<a href="/employees/{p.employee.id}">{p.employee.name}</a>
						{:else if c.key === 'total'}{#if p.total_amount !== undefined}{rupiah(p.total_amount)}{:else}—{/if}
						{:else if c.key === 'score'}{#if p.performance_score !== null}<TimScore score={p.performance_score} />{:else}—{/if}
						{:else if c.key === 'status'}<Badge tone={PAYROLL_STATUS_TONE[p.status] ?? 'neutral'}>{label(PAYROLL_STATUS_LABEL, p.status)}</Badge>
						{:else}<span class="row-actions"><ActionLink icon="eye" label="Detail" href="/payrolls/{p.id}" /></span>
						{/if}
					{/snippet}
				</DataTable>
				<Pagination
					shown={data.items.length}
					total={data.page.total}
					hasMore={data.page.has_more}
					nextHref={data.page.next_cursor ? nextHref(page.url, data.page.next_cursor) : undefined}
					firstHref={data.query.cursor ? firstHref(page.url) : undefined}
				/>
			{/if}
		</Card>
	{/if}
</div>

<style>
	.periods,
	.statusbar {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-bottom: 16px;
	}
	.periods a,
	.statusbar a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 16px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: 999px;
		background: var(--color-surface);
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text);
		text-decoration: none;
	}
	.periods a.on,
	.statusbar a.on {
		background: var(--color-brand-600);
		border-color: var(--color-brand-600);
		color: var(--color-on-brand);
	}
	.grid4 {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.loading {
		opacity: 0.6;
	}
	@media (max-width: 720px) {
		.grid4 {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
