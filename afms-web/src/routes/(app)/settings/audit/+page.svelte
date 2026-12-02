<script lang="ts">
	import { navigating } from '$app/state';
	import { page as pg } from '$app/state';
	import { dateTime } from '#lib/format/index';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import { actorName, formatChangeValue, previewChanges } from '#lib/pengaturan/audit';
	import { AUDIT_ACTION_LABEL, AUDIT_ACTION_TONE, AUDIT_MODULES, label } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import { firstHref, nextHref } from '#lib/pengaturan/paging';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import type { AuditLog } from '#lib/pengaturan/types';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));

	const columns: Column[] = [
		{ key: 'time', label: 'Waktu', min: '140px' },
		{ key: 'actor', label: 'User' },
		{ key: 'action', label: 'Aksi' },
		{ key: 'module', label: 'Modul' },
		{ key: 'record', label: 'Record' },
		{ key: 'changes', label: 'Perubahan', min: '220px' },
		{ key: 'reason', label: 'Alasan', hideOnMobile: true },
		{ key: 'ip', label: 'IP', hideOnMobile: true },
		{ key: 'detail', label: 'Detail', align: 'right' }
	];
	const q = $derived(data.query);
</script>

<PageHeader title="Audit Trail" subtitle="Siapa mengubah apa, kapan, dari mana, dan alasannya. Data audit tidak dapat diubah.">
	{#snippet actions()}
		{#if data.canExport}
			<ExportButtons formats={[{ format: 'xlsx', label: 'Export Excel', action: `?/export&${pg.url.searchParams}` }, { format: 'csv', label: 'Export CSV', action: `?/export&${pg.url.searchParams}` }]} />
		{/if}
	{/snippet}
</PageHeader>

<Notices sample={data.sample} loadError={data.loadError} sampleText="Endpoint audit belum tersedia di API, jadi baris di bawah bukan data sebenarnya." />

<FilterBar q={q.q ?? ''} placeholder="Cari record, user, alasan, atau IP…" activeCount={data.filterCount} resetHref="/settings/audit">
	<label><span>Tanggal Mulai</span><input type="date" name="from" value={q.from ?? ''} /></label>
	<label><span>Tanggal Akhir</span><input type="date" name="to" value={q.to ?? ''} /></label>
	{#if data.actors.length}
		<label>
			<span>User</span>
			<select name="actor_id">
				<option value="">Semua user</option>
				{#each data.actors as a (a.id)}<option value={a.id} selected={q.actor_id === a.id}>{a.name}</option>{/each}
			</select>
		</label>
	{/if}
	<label>
		<span>Modul</span>
		<select name="module">
			<option value="">Semua modul</option>
			{#each AUDIT_MODULES as m (m)}<option value={m} selected={q.module === m}>{m}</option>{/each}
		</select>
	</label>
	<label>
		<span>Aksi</span>
		<select name="action">
			<option value="">Semua aksi</option>
			{#each Object.entries(AUDIT_ACTION_LABEL) as [k, l] (k)}<option value={k} selected={q.action === k}>{l}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class:dim={loading} aria-busy={loading}>
	<Card pad={false}>
		{#if data.loadError && data.rows.length === 0}
			<EmptyState icon="circle-alert" title="Audit trail tidak dapat dimuat" description={data.loadError}>
				<Button variant="secondary" href={pg.url.pathname + pg.url.search}>Coba lagi</Button>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada catatan yang cocok" description="Tidak ada catatan audit yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="search" title="Belum ada catatan audit" description="Catatan audit akan muncul di sini setelah ada perubahan data." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: AuditLog) => r.id}>
				{#snippet cell(r: AuditLog, c)}
					{#if c.key === 'time'}
						{dateTime(r.occurred_at)}
					{:else if c.key === 'actor'}
						{actorName(r)}
					{:else if c.key === 'action'}
						<Badge tone={AUDIT_ACTION_TONE[r.action] ?? 'neutral'}>{label(AUDIT_ACTION_LABEL, r.action)}</Badge>
					{:else if c.key === 'module'}
						{r.module}
					{:else if c.key === 'record'}
						<span class="rec">{r.record_label ?? '—'}</span><span class="rt">{r.record_type}</span>
					{:else if c.key === 'changes'}
						{@const ch = previewChanges(r)}
						{#if ch.length === 0}
							—
						{:else}
							<ul class="chg">
								{#each ch as x (x.field)}
									<li>
										<span class="fld">{x.label}:</span>
										{#if x.is_redacted}
											<em>disembunyikan</em>
										{:else}
											<del>{formatChangeValue(x.old)}</del> → <ins>{formatChangeValue(x.new)}</ins>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}
					{:else if c.key === 'reason'}
						{r.reason ?? '—'}
					{:else if c.key === 'ip'}
						{r.ip ?? '—'}
					{:else}
						<a href={`/settings/audit/${r.id}`} aria-label={`Detail audit ${r.record_label ?? r.id}`}>Detail</a>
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

<style>
	.dim {
		opacity: 0.6;
		transition: opacity 0.15s;
	}
	.rec {
		display: block;
		font-weight: 500;
	}
	.rt {
		color: var(--color-text-secondary);
		font-size: 12px;
	}
	.chg {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 2px;
	}
	.fld {
		color: var(--color-text-secondary);
	}
	del {
		color: var(--color-danger);
	}
	ins {
		color: var(--color-success);
		text-decoration: none;
		font-weight: 500;
	}
	em {
		color: var(--color-text-secondary);
	}
	a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
	}
</style>
