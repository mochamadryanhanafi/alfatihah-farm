<script lang="ts">
	import { navigating } from '$app/state';
	import { date } from '#lib/format/index';
	import { ACTIVE_BATCH_STATUSES, BATCH_FILTER_OPTIONS, BATCH_STATUS_LABEL, batchStatusTone, lbl, REASON_LABEL } from '#lib/gudang/labels';
	import GudangFilters from '#lib/gudang/GudangFilters.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import type { SlaughterBatch } from '#lib/gudang/types';
	import '#lib/gudang/gudang.css';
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

	const columns: Column[] = [
		{ key: 'number', label: 'No. Batch', min: '170px' },
		{ key: 'date', label: 'Tanggal Potong' },
		{ key: 'reason', label: 'Alasan Potong' },
		{ key: 'head', label: 'Jumlah', align: 'right' },
		{ key: 'done', label: 'Dipotong', align: 'right' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<svelte:head><title>Pemotongan · AFMS</title></svelte:head>

<PageHeader title="Pemotongan" subtitle="Dijadwalkan → Dipotong → Karkas Tercatat → Selesai">
	{#snippet actions()}
		{#if data.canManage}<Button href="/slaughter/new">Jadwalkan Potong</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="pemotongan" />{/if}

<div class="g-page" class:g-loading={loading} aria-busy={loading}>
	{#if s}
		<div class="g-stats g-3">
			<StatCard label="Batch Aktif" value={n(s.active_batch_count)} sub="belum selesai" href="/slaughter?status={ACTIVE_BATCH_STATUSES}" />
			<StatCard label="Jadwal Hari Ini" value={n(s.scheduled_today_count)} sub="batch aktif" />
			<StatCard label="Dipotong Bulan Ini" value={n(s.slaughtered_this_month_count)} sub="ekor" />
		</div>
	{/if}

	<GudangFilters resetHref="/slaughter" activeCount={(data.filter.status ? 1 : 0) + (data.filter.from ? 1 : 0)}>
		<label>Tanggal Mulai <input type="date" name="from" value={data.filter.from} /></label>
		<label>Tanggal Akhir <input type="date" name="to" value={data.filter.to} /></label>
		<label>
			Status
			<select name="status">
				{#each BATCH_FILTER_OPTIONS as o (o.value)}<option value={o.value} selected={o.value === data.filter.status}>{o.label}</option>{/each}
			</select>
		</label>
	</GudangFilters>

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Daftar batch potong tidak dapat dimuat" description={data.loadError}>
				<a class="g-link-btn" href="/slaughter">Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="circle-alert" title="Tidak ada batch potong yang cocok" description="Ubah atau reset saringan untuk melihat batch lain.">
					<a class="g-link-btn" href="/slaughter">Reset saringan</a>
				</EmptyState>
			{:else}
				<EmptyState icon="circle-alert" title="Belum ada batch potong" description="Batch potong yang dijadwalkan akan muncul di sini." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: SlaughterBatch) => r.id}>
				{#snippet cell(r: SlaughterBatch, c: Column)}
					{#if c.key === 'number'}<a href="/slaughter/{r.id}"><strong>{r.number}</strong></a>
					{:else if c.key === 'date'}{date(r.slaughter_date)}
					{:else if c.key === 'reason'}{lbl(REASON_LABEL, r.reason)}
					{:else if c.key === 'head'}{r.head_count} ekor
					{:else if c.key === 'done'}{r.slaughtered_count} ekor
					{:else if c.key === 'status'}<Badge tone={batchStatusTone(r.status)}>{lbl(BATCH_STATUS_LABEL, r.status)}</Badge>
					{:else}<span class="row-actions"><ActionLink icon="eye" label="Detail batch {r.number}" href="/slaughter/{r.id}" /></span>{/if}
				{/snippet}
			</DataTable>
			<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextHref} firstHref={data.firstHref} />
		{/if}
	</Card>
</div>
