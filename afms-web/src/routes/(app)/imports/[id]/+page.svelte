<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { navigating, page as pg } from '$app/state';
	import { dateTime } from '#lib/format/index';
	import { canCancel, commitMode, isImportBusy, POLL_MAX_MS, POLL_MS, rowSummary } from '#lib/impor/helpers';
	import { IMPORT_RESOURCE_LABEL, IMPORT_ROW_STATUS_LABEL, IMPORT_STATUS_LABEL, IMPORT_STATUS_TONE, label } from '#lib/impor/labels';
	import type { ImportRow } from '#lib/impor/types';
	import { firstHref, nextHref } from '#lib/list/paging';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	let committing = $state(false);
	let cancelling = $state(false);
	let skip = $state(false);

	const imp = $derived(data.imp);
	const loading = $derived(Boolean(navigating.to));
	const q = $derived(data.query);
	const busyStatus = $derived(imp ? isImportBusy(imp.status) : false);
	const mode = $derived(imp ? commitMode(imp) : 'none');

	// Polling tiap 2 detik selama server memvalidasi/memproses (kontrak §6.11), berhenti bila selesai.
	$effect(() => {
		if (!busyStatus) return;
		const started = Date.now();
		const t = setInterval(() => {
			if (Date.now() - started > POLL_MAX_MS) clearInterval(t);
			else void invalidateAll();
		}, POLL_MS);
		return () => clearInterval(t);
	});

	const n = (v: number | null | undefined) => (v === null || v === undefined ? '—' : v.toLocaleString('id-ID'));
	const rowTone = (s: string) => (s === 'error' ? 'danger' : s === 'warning' ? 'warning' : 'success');
	const columns: Column[] = [
		{ key: 'no', label: 'Baris', align: 'right' },
		{ key: 'status', label: 'Status' },
		{ key: 'data', label: 'Data' },
		{ key: 'issues', label: 'Catatan' }
	];
	const filters = [
		{ v: '', l: 'Semua' },
		{ v: 'error', l: 'Galat' },
		{ v: 'warning', l: 'Peringatan' },
		{ v: 'valid', l: 'Valid' }
	];
	const hrefFor = (s: string) => (s ? `${pg.url.pathname}?status=${s}` : pg.url.pathname);
</script>

<PageHeader title={imp ? imp.file_name : 'Impor'} subtitle={imp ? `${label(IMPORT_RESOURCE_LABEL, imp.resource)}${imp.dataset ? ` · ${imp.dataset}` : ''} · diunggah ${dateTime(imp.created_at)}${imp.created_by ? ` oleh ${imp.created_by.name}` : ''}` : undefined}>
	{#snippet actions()}
		<Button variant="secondary" href="/imports">Kembali ke Impor</Button>
	{/snippet}
</PageHeader>

<Notices
	loadError={data.loadError}
	formError={form?.formError}
	success={form && 'committing' in form ? 'Impor sedang diproses. Halaman ini diperbarui otomatis.' : form && 'cancelled' in form ? 'Impor dibatalkan.' : null}
/>

{#if !imp}
	<EmptyState icon="circle-alert" title="Impor tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href={pg.url.pathname}>Coba lagi</Button>
	</EmptyState>
{:else}
	<p class="status" role="status" aria-live="polite">
		Status: <Badge tone={IMPORT_STATUS_TONE[imp.status] ?? 'neutral'}>{label(IMPORT_STATUS_LABEL, imp.status)}</Badge>
		{#if busyStatus}<span class="muted"> Menunggu server…</span>{/if}
		{#if imp.expires_at && imp.status === 'validated'}<span class="muted"> Berlaku sampai {dateTime(imp.expires_at)}.</span>{/if}
	</p>

	{#if imp.error}
		<p class="banner danger" role="alert"><span>{imp.error.message}</span></p>
	{/if}
	{#if imp.status === 'committed' && imp.commit_summary}
		<p class="banner ok" role="status">
			<span>{imp.commit_summary.created_count.toLocaleString('id-ID')} data dibuat{#if imp.commit_summary.skipped_count > 0}, {imp.commit_summary.skipped_count.toLocaleString('id-ID')} baris dilewati{/if}. <!-- TODO(design): teks hasil impor --></span>
		</p>
	{/if}

	<div class="stats">
		<StatCard label="Baris" value={n(imp.row_count)} />
		<StatCard label="Valid" value={n(imp.valid_count)} tone="success" />
		<StatCard label="Peringatan" value={n(imp.warning_count)} tone={(imp.warning_count ?? 0) > 0 ? 'warning' : 'neutral'} />
		<StatCard label="Galat" value={n(imp.error_count)} tone={(imp.error_count ?? 0) > 0 ? 'danger' : 'neutral'} />
	</div>

	{#if mode !== 'none' || canCancel(imp)}
		<Card>
			<div class="actions">
				{#if mode !== 'none'}
					<form
						method="POST"
						action="?/commit"
						use:enhance={submitWith((b) => (committing = b))}
						onsubmit={(e) => {
							if (!confirm('Proses impor sekarang? Semua baris valid ditulis sekaligus dan tidak dapat dibatalkan.')) e.preventDefault();
						}}
					>
						{#if mode === 'needs_skip'}
							<label class="skip">
								<input type="checkbox" name="skip_invalid_rows" bind:checked={skip} />
								<span>Lewati baris yang salah ({n(imp.error_count)} baris) dan proses baris lainnya</span>
							</label>
							<p class="muted">Masih ada baris yang salah. Perbaiki berkas lalu unggah ulang, atau centang untuk melewatinya.</p>
						{/if}
						<Button type="submit" busy={committing}>Proses Impor</Button>
					</form>
				{/if}
				{#if canCancel(imp)}
					<form
						method="POST"
						action="?/cancel"
						use:enhance={submitWith((b) => (cancelling = b))}
						onsubmit={(e) => {
							if (!confirm('Batalkan impor ini? Berkas unggahan akan dihapus.')) e.preventDefault();
						}}
					>
						<Button type="submit" variant="secondary" busy={cancelling}>Batalkan Impor</Button>
					</form>
				{/if}
			</div>
		</Card>
	{/if}

	{#if !busyStatus || imp.status === 'committing'}
		<h2>Pratinjau Baris</h2>
		<nav class="tabs" aria-label="Saring baris">
			{#each filters as f (f.v)}
				<a href={hrefFor(f.v)} class:on={(q.status ?? '') === f.v} aria-current={(q.status ?? '') === f.v ? 'true' : undefined}>{f.l}</a>
			{/each}
		</nav>
		<div class:dim={loading} aria-busy={loading}>
			<Card pad={false}>
				{#if data.rowsError}
					<EmptyState icon="circle-alert" title="Baris tidak dapat dimuat" description={data.rowsError} />
				{:else if data.rows.length === 0}
					{#if q.status}
						<EmptyState icon="search" title="Tidak ada baris yang cocok" description="Tidak ada baris dengan status ini." />
					{:else}
						<EmptyState icon="file-text" title="Belum ada baris" description="Baris pratinjau tampil setelah berkas selesai divalidasi." />
					{/if}
				{:else}
					<DataTable {columns} rows={data.rows} rowKey={(r: ImportRow) => String(r.row_number)}>
						{#snippet cell(r: ImportRow, c)}
							{#if c.key === 'no'}
								{r.row_number}
							{:else if c.key === 'status'}
								<Badge tone={rowTone(r.status)}>{label(IMPORT_ROW_STATUS_LABEL, r.status)}</Badge>
							{:else if c.key === 'data'}
								<span class="data">{rowSummary(r) || '—'}</span>
							{:else}
								{#each r.errors as e, i (i)}<div class="iss err">{e.field ? `${e.field}: ` : ''}{e.message}</div>{/each}
								{#each r.warnings as w, i (i)}<div class="iss warn">{w.message}</div>{/each}
								{#if !r.errors.length && !r.warnings.length}—{/if}
							{/if}
						{/snippet}
					</DataTable>
					<Pagination
						shown={data.rows.length}
						total={data.page.total}
						hasMore={data.page.has_more}
						nextHref={data.page.next_cursor ? nextHref(new URL(pg.url.href), data.page.next_cursor) : undefined}
						firstHref={q.cursor ? firstHref(new URL(pg.url.href)) : undefined}
					/>
				{/if}
			</Card>
		</div>
	{/if}
{/if}

<style>
	.status {
		margin: 0 0 12px;
		font: 400 14px/22px var(--font-sans);
	}
	.muted {
		color: var(--color-text-secondary);
		font: 400 13px/18px var(--font-sans);
	}
	.banner {
		display: flex;
		gap: 8px;
		margin: 0 0 12px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, 1fr);
		margin-bottom: 16px;
	}
	@media (min-width: 900px) {
		.stats {
			grid-template-columns: repeat(4, 1fr);
		}
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		align-items: flex-start;
	}
	.skip {
		display: flex;
		align-items: center;
		gap: 8px;
		font: 500 14px/20px var(--font-sans);
		min-height: 44px;
	}
	h2 {
		margin: 20px 0 8px;
		font: 700 16px/24px var(--font-sans);
	}
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		width: fit-content;
		max-width: 100%;
		padding: 4px;
		margin-bottom: 12px;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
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
	.data {
		font-variant-numeric: tabular-nums;
		word-break: break-word;
	}
	.iss {
		font: 400 13px/18px var(--font-sans);
	}
	.iss.err {
		color: var(--color-danger);
	}
	.iss.warn {
		color: var(--color-warning);
	}
	.dim {
		opacity: 0.6;
		transition: opacity 0.15s;
	}
</style>
