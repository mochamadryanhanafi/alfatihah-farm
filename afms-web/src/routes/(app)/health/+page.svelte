<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date as fmtDate } from '#lib/format/index';
	import { HEALTH_STATUS_AFTER_LABEL, label, medicineText } from '#lib/kesehatan/labels';
	import { firstHref, nextHref } from '#lib/kesehatan/paging';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');

	const PERIOD_OPTIONS: [string, string][] = [
		['', 'Bulan Ini (bawaan)'],
		['today', 'Hari Ini'],
		['this_week', 'Minggu Ini'],
		['last_month', 'Bulan Lalu'],
		['this_year', 'Tahun Ini'],
		['all', 'Semua']
	];

	const columns: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'complaint', label: 'Penyakit/keluhan' },
		{ key: 'action', label: 'Tindakan' },
		{ key: 'medicine', label: 'Obat' },
		{ key: 'officer', label: 'Petugas' },
		{ key: 'status', label: 'Status setelah penanganan' },
		{ key: 'notes', label: 'Catatan' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="Kesehatan & Treatment" subtitle="Pemeriksaan, pengobatan, suntik, vaksinasi, vitamin, obat cacing, cukur, potong kuku — dengan status setelah penanganan.">
	{#snippet actions()}
		<Button variant="secondary" href="/reports">Laporan</Button>
		{#if data.canCreate}<Button href="/health/new">Catat Kesehatan</Button>{/if}
	{/snippet}
</PageHeader>

<FlashNotice messages={{ health: { text: 'Catatan kesehatan tersimpan.' } }} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint kesehatan belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.summary}
		{@const s = data.summary}
		<div class="grid4">
			<StatCard label="Dikarantina aktif" value={n(s.quarantined_count)} href="/quarantines" tone={s.quarantined_count > 0 ? 'warning' : 'neutral'} />
			<StatCard label="Sakit" value={n(s.sick_count)} tone={s.sick_count > 0 ? 'danger' : 'neutral'} />
			<StatCard label="Penanganan bulan ini" value={n(s.treatment_count)} />
			<StatCard label="Sembuh bulan ini" value={n(s.recovered_count)} tone={s.recovered_count > 0 ? 'success' : 'neutral'} />
		</div>
	{/if}

	<Card pad={false}>
		<div class="filters">
			<FilterBar q={data.q} placeholder="Cari eartag, penyakit, tindakan…" resetHref="/health" activeCount={data.activeCount}>
				<!-- TODO(design): saringan jenis, kandang, blok, petugas menunggu endpoint lookup -->
				<label>
					<span>Periode</span>
					<select name="period">
						{#each PERIOD_OPTIONS as [v, l] (v)}<option value={v} selected={data.period === v}>{l}</option>{/each}
					</select>
				</label>
				<label><span>Tanggal Mulai</span><input type="date" name="from" value={data.from} /></label>
				<label><span>Tanggal Akhir</span><input type="date" name="to" value={data.to} /></label>
				<label>
					<span>Status</span>
					<select name="status_after">
						<option value="">Semua</option>
						<option value="active" selected={data.statusAfter === 'active'}>{label(HEALTH_STATUS_AFTER_LABEL, 'active')}</option>
						<option value="quarantine" selected={data.statusAfter === 'quarantine'}>{label(HEALTH_STATUS_AFTER_LABEL, 'quarantine')}</option>
					</select>
				</label>
			</FilterBar>
		</div>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Catatan kesehatan tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href="/health">Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Catatan tidak ditemukan" description="Tidak ada catatan yang cocok dengan pencarian atau saringan. Ubah kata kunci atau Reset." />
			{:else}
				<EmptyState icon="stethoscope" title="Belum ada catatan kesehatan" description="Catatan pemeriksaan dan penanganan ternak akan tampil di sini." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, col)}
					{#if col.key === 'date'}{fmtDate(r.date)}
					{:else if col.key === 'eartag'}<strong>{r.livestock.eartag}</strong>
					{:else if col.key === 'pen'}{r.livestock.location?.pen_name ?? '—'}
					{:else if col.key === 'block'}{r.livestock.location?.block_code ?? '—'}
					{:else if col.key === 'type'}{r.treatment_type.name}
					{:else if col.key === 'complaint'}{r.complaint ?? '—'}
					{:else if col.key === 'action'}{r.action ?? '—'}
					{:else if col.key === 'medicine'}{medicineText(r.medicine, r.dose)}
					{:else if col.key === 'officer'}{r.officer.name}
					{:else if col.key === 'status'}
						<Badge tone={r.status_after === 'quarantine' ? 'warning' : 'success'}>{label(HEALTH_STATUS_AFTER_LABEL, r.status_after)}</Badge>
						{#if r.is_recovered}<Badge tone="success">Sembuh</Badge>{/if}
					{:else if col.key === 'notes'}{r.result_notes ?? '—'}
					{:else if col.key === 'act'}<a class="link" href="/health/{r.id}">Detail</a>
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={page.url.searchParams.has('cursor') ? firstHref(new URL(page.url.href)) : undefined}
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
	.filters {
		padding: 16px 16px 0;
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
	.link {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		font: 600 14px/20px var(--font-sans);
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
</style>
