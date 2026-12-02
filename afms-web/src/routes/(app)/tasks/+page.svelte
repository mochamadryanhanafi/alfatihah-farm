<script lang="ts">
	import { enhance } from '$app/forms';
	import { navigating, page } from '$app/state';
	import { date, dateTime } from '#lib/format/index';
	import { cursorHref as nextHref, firstPageHref as firstHref } from '#lib/tim/helpers';
	import { taskHref } from '#lib/tim/helpers';
	import { TASK_GROUPS } from '#lib/tim/labels';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimTaskStatus from '#lib/tim/TimTaskStatus.svelte';
	import type { Task } from '#lib/tim/types';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const group = $derived(data.query.status_group ?? 'open');
	let busyKey = $state<string | null>(null);

	// TODO(design): kolom Kategori/PIC/Waktu Mulai/Waktu Selesai mengikuti DESIGN.md §7.2; saringan teks/tanggal/kategori/kandang/blok/ABK
	// belum dibuat (kontrak hanya menyediakan scope, status_group, period, category_id, pen_id, employee_id).
	const columns: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'category', label: 'Kategori' },
		{ key: 'title', label: 'JOBDESK', min: '180px' },
		{ key: 'pic', label: 'PIC' },
		{ key: 'start', label: 'Waktu Mulai' },
		{ key: 'end', label: 'Waktu Selesai' },
		{ key: 'status', label: 'Status Pengerjaan' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	const n = (v: number) => v.toLocaleString('id-ID');
	const submit = (key: string) => () => {
		busyKey = key;
		return async ({ update }: { update: () => Promise<void> }) => {
			await update();
			busyKey = null;
		};
	};
</script>

<PageHeader title="Tugas" subtitle="Jadwal operasional tim kandang: PIC, petugas, tenggat, bukti, dan verifikasi.">
	{#snippet actions()}
		{#if s}
			<a class="mine" href={taskHref('/tasks', { scope: 'mine' })}>Tugas Saya ({s.mine_open_count})</a>
		{/if}
		{#if data.canCreate}<Button href="/tasks/new">Tambah Tugas</Button>{/if}
	{/snippet}
</PageHeader>
<!-- TODO(design): aksi header "Master Tugas" belum dibuat (master data dikelola di Pengaturan). -->

{#if data.sample}<TimSampleBanner what="Endpoint Tugas" />{/if}

<TimBanner result={form} />

{#if s}
	<p class="scopenote">Angka ringkasan untuk bulan ini, seluruh tim.</p>
	<div class="grid4" class:loading>
		<StatCard label="Total Tugas Bulan Ini" value={n(s.total_count)} href="/tasks?status_group=all" />
		<StatCard label="Selesai" value={n(s.done_count)} tone="success" href="/tasks?status_group=done" />
		<StatCard label="Terlambat" value={n(s.overdue_count)} tone={s.overdue_count > 0 ? 'danger' : 'neutral'} href="/tasks?status_group=overdue" />
		<StatCard label="Belum Selesai" value={n(s.not_done_count)} tone={s.not_done_count > 0 ? 'warning' : 'neutral'} href="/tasks?status_group=open" />
	</div>
{/if}

<form class="filters" method="GET" role="search">
	<label>
		<span>Status</span>
		<select name="status_group">
			{#each TASK_GROUPS as g (g.key)}
				<option value={g.key} selected={group === g.key}>{g.label}</option>
			{/each}
		</select>
	</label>
	<label>
		<span>Lingkup</span>
		<select name="scope">
			<option value="">Bawaan akun</option>
			<option value="mine" selected={data.query.scope === 'mine'}>Tugas Saya</option>
			<option value="all" selected={data.query.scope === 'all'}>Semua</option>
		</select>
	</label>
	<button type="submit" class="go">Tampilkan</button>
	<a href="/tasks" class="reset">Reset</a>
</form>

<div class="body" class:loading aria-busy={loading}>
	{#if data.loadError}
		<TimLoadError title="Tugas tidak dapat dimuat" message={data.loadError} href="/tasks" />
	{:else}
		<Card pad={false}>
			{#if data.items.length === 0}
				{#if data.filtered}
					<EmptyState icon="circle-alert" title="Tidak ada tugas yang cocok" description="Tidak ada tugas yang cocok dengan saringan Anda. Ubah saringan atau reset." />
				{:else}
					<EmptyState icon="circle-alert" title="Belum ada tugas" description="Belum ada tugas terbuka untuk ditampilkan." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.items as Task[]} rowKey={(t) => t.id}>
					{#snippet cell(t, c)}
						{#if c.key === 'date'}{date(t.date)}
						{:else if c.key === 'category'}{t.category?.name ?? '—'}
						{:else if c.key === 'title'}
							<a href="/tasks/{t.id}"><strong>{t.title}</strong></a>
							<span class="sub">{t.number}{t.pen ? ` · ${t.pen.name}` : ''}{t.block ? ` · Blok ${t.block.name}` : ''}</span>
						{:else if c.key === 'pic'}{t.pic.name}
						{:else if c.key === 'start'}{t.started_at ? dateTime(t.started_at) : '—'}
						{:else if c.key === 'end'}{t.completed_at ? dateTime(t.completed_at) : '—'}
						{:else if c.key === 'status'}<TimTaskStatus status={t.status} />
						{:else}
							<span class="acts">
								{#if t.allowed_actions?.includes('start')}
									<form method="POST" action="?/start" use:enhance={submit(`${t.id}:start`)}>
										<input type="hidden" name="id" value={t.id} />
										<button class="act" disabled={busyKey !== null} aria-busy={busyKey === `${t.id}:start`}>Mulai Kerjakan</button>
									</form>
								{/if}
								{#if t.allowed_actions?.includes('complete')}
									<form method="POST" action="?/complete" use:enhance={submit(`${t.id}:complete`)}>
										<input type="hidden" name="id" value={t.id} />
										<button class="act" disabled={busyKey !== null} aria-busy={busyKey === `${t.id}:complete`}>Selesai</button>
									</form>
								{/if}
								<a class="act link" href="/tasks/{t.id}">Detail</a>
							</span>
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
	.grid4 {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.scopenote {
		margin: 0 0 8px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.loading {
		opacity: 0.6;
	}
	.mine {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		color: var(--color-text);
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
		margin-bottom: 16px;
	}
	.filters label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.filters select {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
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
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.acts {
		display: inline-flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		align-items: center;
		gap: 8px;
	}
	.act {
		min-height: 44px;
		padding: 0 14px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text);
		cursor: pointer;
		display: inline-flex;
		align-items: center;
		text-decoration: none;
	}
	.act:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.act.link {
		border-color: transparent;
		color: var(--color-brand-700);
	}
	@media (max-width: 720px) {
		.grid4 {
			grid-template-columns: 1fr 1fr;
		}
		.acts {
			width: 100%;
			justify-content: stretch;
		}
		.acts form,
		.acts .act {
			flex: 1;
			justify-content: center;
		}
		.acts form .act {
			width: 100%;
			justify-content: center;
		}
	}
</style>
