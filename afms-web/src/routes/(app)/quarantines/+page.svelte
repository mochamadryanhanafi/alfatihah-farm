<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date as fmtDate } from '#lib/format/index';
	import { label, locationText, QUARANTINE_STATUS_LABEL, sexBreed } from '#lib/kesehatan/labels';
	import { firstHref, nextHref } from '#lib/kesehatan/paging';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	const avg = (v: number | null) => (v === null ? '—' : `${String(Math.round(v * 10) / 10).replace('.', ',')} hari`);

	const TABS = [
		{ key: 'active', label: 'Sedang Karantina' },
		{ key: 'history', label: 'Riwayat (selesai)' },
		{ key: 'all', label: 'Semua' }
	] as const;

	const columns: Column[] = $derived([
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'kind', label: 'Jenis ternak' },
		{ key: 'cond', label: 'Kondisi terbaru' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'start', label: 'Tanggal mulai' },
		{ key: 'days', label: 'Lama karantina (hari)', align: 'right' },
		// Status dan Selesai hanya di tab selain Sedang Karantina (DESIGN §5.5)
		...(data.tab === 'active' ? [] : [{ key: 'status', label: 'Status' }, { key: 'end', label: 'Selesai' }]),
		{ key: 'officer', label: 'Petugas' },
		{ key: 'notes', label: 'Catatan terbaru' },
		{ key: 'act', label: 'Aksi', align: 'right' as const }
	]);

	const tabHref = (k: string) => (k === 'active' ? '/quarantines' : `/quarantines?tab=${k}`);
</script>

<PageHeader title="Karantina" subtitle="Monitoring saja. Ternak masuk daftar dari Catat Ternak Masuk atau Kesehatan & Treatment.">
	{#snippet actions()}
		<Button variant="secondary" href="/reports">Laporan Karantina</Button>
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint karantina belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.summary}
		{@const s = data.summary}
		<div class="grid4">
			<StatCard label="Dikarantina aktif" value={n(s.quarantined_count)} tone={s.quarantined_count > 0 ? 'warning' : 'neutral'} href="/quarantines" />
			<StatCard label="Sembuh bulan ini" value={n(s.recovered_count)} tone={s.recovered_count > 0 ? 'success' : 'neutral'} href="/quarantines?tab=history" />
			<StatCard label="Mati Saat Karantina" value={n(s.dead_count)} tone={s.dead_count > 0 ? 'danger' : 'neutral'} href="/quarantines?tab=history" />
			<StatCard label="Rata-rata Lama Karantina" value={avg(s.avg_duration_days)} />
		</div>
	{/if}

	<div class="tabs" role="tablist" aria-label="Tampilan karantina">
		{#each TABS as t (t.key)}
			<a role="tab" href={tabHref(t.key)} class:on={data.tab === t.key} aria-selected={data.tab === t.key} aria-current={data.tab === t.key ? 'page' : undefined}>{t.label}</a>
		{/each}
	</div>

	<Card pad={false}>
		<div class="filters">
			<!-- TODO(design): saringan Kandang & Blok menunggu endpoint lookup (pen_id/block_id) -->
			<FilterBar q={data.q} placeholder="Cari eartag atau alasan…" resetHref={tabHref(data.tab)} hiddenFields={data.tab === 'active' ? {} : { tab: data.tab }} />
		</div>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Data karantina tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={tabHref(data.tab)}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Ternak tidak ditemukan" description="Tidak ada episode karantina yang cocok dengan pencarian. Ubah kata kunci atau Reset." />
			{:else if data.tab === 'active'}
				<EmptyState icon="stethoscope" title="Tidak ada ternak yang sedang dikarantina" description="Ternak yang masuk karantina dari Ternak Masuk atau Kesehatan & Treatment akan tampil di sini." />
			{:else}
				<EmptyState icon="stethoscope" title="Belum ada riwayat karantina" description="Episode karantina yang sudah selesai akan tampil di sini." />
			{/if}
		{:else}
			<!-- Baris aktif berlatar amber (token warning-bg): penanda .mark di sel pertama -->
			<div class="amber">
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, col)}
						{#if col.key === 'eartag'}{#if r.status === 'active'}<span class="mark"></span>{/if}<strong>{r.livestock.eartag}</strong>
						{:else if col.key === 'kind'}{sexBreed(r.livestock.sex, r.livestock.breed_name)}
						{:else if col.key === 'cond'}{r.complaint ?? '—'}
						{:else if col.key === 'pen'}{r.quarantine_location.pen_name}
						{:else if col.key === 'block'}{r.quarantine_location.block_code ?? '—'}
						{:else if col.key === 'start'}{fmtDate(r.start_date)}
						{:else if col.key === 'days'}{n(r.duration_days)}
						{:else if col.key === 'status'}<Badge tone={r.status === 'dead' ? 'danger' : r.status === 'cleared' ? 'success' : 'warning'}>{label(QUARANTINE_STATUS_LABEL, r.status)}</Badge>
						{:else if col.key === 'end'}{r.end_date ? fmtDate(r.end_date) : '—'}
						{:else if col.key === 'officer'}{r.officer?.name ?? '—'}
						{:else if col.key === 'notes'}{r.last_health_record?.result_notes ?? r.last_health_record?.action ?? '—'}
						{:else if col.key === 'act'}
							<a class="link" href="/quarantines/{r.id}">Detail</a>
							<a class="link" href="/health?q={encodeURIComponent(r.livestock.eartag)}">Kesehatan & Treatment</a>
						{/if}
					{/snippet}
				</DataTable>
			</div>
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
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		padding: 4px;
		width: fit-content;
		max-width: 100%;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.tabs a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
	}
	.filters {
		padding: 16px 16px 0;
	}
	.mark {
		display: none;
	}
	.amber :global(tbody tr:has(.mark)),
	.amber :global(tbody tr:has(.mark):hover) {
		background: var(--color-warning-bg);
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
		margin-left: 12px;
		font: 600 14px/20px var(--font-sans);
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
</style>
