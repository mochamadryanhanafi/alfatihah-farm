<script lang="ts">
	import { navigating } from '$app/state';
	import { date, weight } from '#lib/format/index';
	import { CARCASS_STATUS_LABEL, carcassLocationText, carcassStatusTone, lbl } from '#lib/gudang/labels';
	import GudangFilters from '#lib/gudang/GudangFilters.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import type { Carcass } from '#lib/gudang/types';
	import '#lib/gudang/gudang.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import LabelDialog from '#lib/gudang/ui/LabelDialog.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');
	const activeCount = $derived([data.filter.status, data.filter.from, data.filter.batch].filter(Boolean).length);

	// Pilihan baris untuk Cetak Label (hanya bila label.print). Dipertahankan antarhalaman selama sesi halaman ini.
	let selected = $state<string[]>([]);
	const toggle = (id: string, on: boolean) => (selected = on ? [...new Set([...selected, id])] : selected.filter((x) => x !== id));

	const columns: Column[] = $derived([
		...(data.canLabel ? [{ key: 'sel', label: 'Pilih', min: '60px' } as Column] : []),
		{ key: 'eartag', label: 'Eartag Asal', min: '120px' },
		{ key: 'date', label: 'Tanggal Potong' },
		{ key: 'live', label: 'Bobot Hidup', align: 'right' },
		{ key: 'carcass', label: 'Bobot Karkas', align: 'right' },
		{ key: 'status', label: 'Status Stok' },
		{ key: 'loc', label: 'Lokasi Penyimpanan' }
	]);
	const STATUS_OPTIONS = [{ value: '', label: 'Semua' }, ...Object.entries(CARCASS_STATUS_LABEL).map(([value, label]) => ({ value, label }))];
</script>

<svelte:head><title>Karkas · AFMS</title></svelte:head>

<PageHeader title="Karkas" subtitle="Stok karkas per ternak — eartag asal, bobot hidup, bobot karkas, lokasi penyimpanan." />

{#if data.sample}<SampleBanner what="karkas" />{/if}

<div class="g-page" class:g-loading={loading} aria-busy={loading}>
	{#if s}
		<div class="g-stats g-3">
			<StatCard label="Karkas di Stok" value={n(s.in_stock_count)} sub="ekor" />
			<StatCard label="Bobot Karkas di Stok" value={weight(s.in_stock_weight_g)} />
			<StatCard label="Belum Masuk Cold Storage" value={n(s.not_stored_count)} sub="karkas segar" tone={s.not_stored_count > 0 ? 'warning' : 'neutral'} href="/carcasses?status=fresh" />
		</div>
	{/if}

	<GudangFilters q={data.filter.q} placeholder="Cari eartag atau nomor karkas…" resetHref="/carcasses" {activeCount} hiddenFields={data.filter.batch ? { slaughter_batch_id: data.filter.batch } : {}}>
		<label>Tanggal Mulai <input type="date" name="from" value={data.filter.from} /></label>
		<label>Tanggal Akhir <input type="date" name="to" value={data.filter.to} /></label>
		<label>
			Status Stok
			<select name="status">
				{#each STATUS_OPTIONS as o (o.value)}<option value={o.value} selected={o.value === data.filter.status}>{o.label}</option>{/each}
			</select>
		</label>
	</GudangFilters>

	{#if data.canLabel}
		<div class="g-actions" role="toolbar" aria-label="Cetak label">
			<span aria-live="polite">{selected.length} karkas dipilih</span>
			<LabelDialog name="label" kind="carcass" ids={selected} triggerLabel="Cetak Label Karkas" title="Cetak Label Karkas" disabled={selected.length === 0} />
		</div>
	{/if}

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Daftar karkas tidak dapat dimuat" description={data.loadError}>
				<a class="g-link-btn" href="/carcasses">Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="circle-alert" title="Tidak ada karkas yang cocok" description="Ubah atau reset saringan untuk melihat karkas lain.">
					<a class="g-link-btn" href="/carcasses">Reset saringan</a>
				</EmptyState>
			{:else}
				<EmptyState icon="circle-alert" title="Belum ada karkas" description="Karkas tercatat otomatis saat bobot potong diisi pada batch pemotongan." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: Carcass) => r.id}>
				{#snippet cell(r: Carcass, c: Column)}
					{#if c.key === 'sel'}<input type="checkbox" class="pick" aria-label="Pilih karkas {r.eartag}" checked={selected.includes(r.id)} onchange={(e) => toggle(r.id, e.currentTarget.checked)} />
					{:else if c.key === 'eartag'}<a href="/carcasses/{r.id}"><strong>{r.eartag}</strong></a>
					{:else if c.key === 'date'}{date(r.slaughter_date)}
					{:else if c.key === 'live'}{weight(r.live_weight_g)}
					{:else if c.key === 'carcass'}{weight(r.carcass_weight_g)}
					{:else if c.key === 'status'}<Badge tone={carcassStatusTone(r.status)}>{lbl(CARCASS_STATUS_LABEL, r.status)}</Badge>
					{:else}{carcassLocationText(r)}{/if}
				{/snippet}
			</DataTable>
			<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextHref} firstHref={data.firstHref} />
		{/if}
	</Card>
</div>

<style>
	.pick {
		width: 20px;
		height: 20px;
	}
</style>
