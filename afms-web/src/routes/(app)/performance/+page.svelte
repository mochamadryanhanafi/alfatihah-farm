<script lang="ts">
	import { navigating } from '$app/state';
	import { percent } from '#lib/format/index';
	import { monthLabel } from '#lib/tim/helpers';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimScore from '#lib/tim/TimScore.svelte';
	import type { PerformanceSummaryRow } from '#lib/tim/types';
	import Card from '#lib/ui/Card.svelte';
	import HBarChart from '#lib/ui/charts/HBarChart.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const team = $derived(s?.scope !== 'self');
	const rows = $derived(data.items as PerformanceSummaryRow[]);
	const n = (v: number) => v.toLocaleString('id-ID');
	const monthHref = (m: string) => `/performance?month=${m}`;

	// TODO(design): Keterlambatan, Jumlah Aktivitas, Jumlah Koreksi, Kehadiran Shift (stat), kolom Terlambat/Aktivitas/Koreksi,
	// filter farm/kandang/blok/shift/ABK, serta tombol Simpan Snapshot/Laporan tidak ada di kontrak 06 §5.8 → belum ditampilkan.
	const columns: Column[] = [
		{ key: 'rank', label: '#' },
		{ key: 'name', label: 'Nama', min: '160px' },
		{ key: 'tasks', label: 'Tugas' },
		{ key: 'done', label: 'Selesai' },
		{ key: 'ontime', label: 'Tepat Waktu' },
		{ key: 'score', label: 'Skor' }
	];
</script>

<PageHeader
	title="Dashboard Performa Tim Kandang"
	subtitle={s ? `Periode: ${monthLabel(s.month)} · dihitung otomatis dari tugas dan aktivitas sistem.` : 'Dihitung otomatis dari tugas dan aktivitas sistem.'}
/>

{#if data.sample}<TimSampleBanner what="Endpoint Performa ABK" />{/if}

{#if s && s.available_months.length > 0}
	<div class="periods" role="group" aria-label="Periode">
		{#each s.available_months as m (m)}
			<a href={monthHref(m)} class:on={s.month === m} aria-current={s.month === m ? 'true' : undefined}>{monthLabel(m)}</a>
		{/each}
	</div>
{/if}

{#if team && s?.total_task_count !== undefined}
	<div class="grid4" class:loading>
		<StatCard label="Total Tugas" value={n(s.total_task_count)} />
		{#if s.completion_percent !== undefined}<StatCard label="Penyelesaian" value={percent(s.completion_percent)} />{/if}
		{#if s.on_time_percent !== undefined}<StatCard label="Tepat Waktu" value={percent(s.on_time_percent)} />{/if}
		{#if s.average_score !== undefined}<StatCard label="Rata-rata Skor (bobot KPI)" value={String(s.average_score)} />{/if}
	</div>
{/if}

{#if team}
	<FilterBar q={data.query.q ?? ''} placeholder="Cari nama ABK…" resetHref={s ? `/performance?month=${s.month}` : '/performance'} hiddenFields={s ? { month: s.month } : {}} />
{/if}

<div class="body" class:loading aria-busy={loading}>
	{#if data.loadError}
		<TimLoadError title="Performa tidak dapat dimuat" message={data.loadError} href="/performance" />
	{:else if rows.length === 0}
		<Card pad={false}>
			{#if data.filtered}
				<EmptyState icon="circle-alert" title="Tidak ada ABK yang cocok" description="Tidak ada ABK yang cocok dengan pencarian Anda. Ubah kata kunci atau reset." />
			{:else}
				<EmptyState icon="circle-alert" title="Belum ada data performa" description="Belum ada data performa untuk periode ini." />
			{/if}
		</Card>
	{:else}
		<div class="split">
			<Card pad={false}>
				<h2 class="ct">{team ? 'Leaderboard' : 'Performa Saya'}</h2>
				<DataTable {columns} {rows} rowKey={(r) => r.employee_id}>
					{#snippet cell(r, c)}
						{#if c.key === 'rank'}{rows.indexOf(r) + 1}
						{:else if c.key === 'name'}<a href="/performance/{r.employee_id}?month={r.month}"><strong>{r.employee_name}</strong></a>
						{:else if c.key === 'tasks'}{n(r.task_total_count)}
						{:else if c.key === 'done'}{n(r.task_completed_count)}
						{:else if c.key === 'ontime'}{n(r.on_time_count)}
						{:else}<TimScore score={r.score} tone={r.score_tone} />
						{/if}
					{/snippet}
				</DataTable>
			</Card>
			{#if team}
				<Card>
					<h2 class="ct flat">Grafik Skor per ABK</h2>
					<HBarChart
						rows={rows.map((r) => ({ label: r.employee_name, value: r.score, max: 100 }))}
						color="var(--chart-1)"
						trackLabel="skor maksimum"
						valueLabel="Skor"
						caption="Skor per ABK"
					/>
				</Card>
			{/if}
		</div>
	{/if}
</div>

<style>
	.periods {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-bottom: 16px;
	}
	.periods a {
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
	.periods a.on {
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
	.split {
		display: grid;
		grid-template-columns: 2fr 1fr;
		gap: 16px;
		align-items: start;
	}
	.ct {
		margin: 0;
		padding: 16px 16px 8px;
		font: 600 16px/24px var(--font-sans);
	}
	.ct.flat {
		padding: 0 0 12px;
	}
	.loading {
		opacity: 0.6;
	}
	@media (max-width: 960px) {
		.split {
			grid-template-columns: 1fr;
		}
	}
	@media (max-width: 720px) {
		.grid4 {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
