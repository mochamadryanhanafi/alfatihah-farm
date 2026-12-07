<script lang="ts">
	import { enhance } from '$app/forms';
	import { navigating, page as pg } from '$app/state';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import { ENUM_VALUE_LABEL, formatField, listFields } from '#lib/pengaturan/master';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import type { DatasetRecord } from '#lib/pengaturan/types';
	import { firstHref, nextHref } from '#lib/pengaturan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data, form } = $props();
	const ds = $derived(data.dataset);
	const loading = $derived(Boolean(navigating.to));
	let deleting = $state<string | null>(null);

	const fields = $derived(listFields(ds));
	const columns = $derived<Column[]>([
		{ key: 'code', label: 'Kode' },
		{ key: 'name', label: 'Nama' },
		...fields.map((f) => ({ key: `f:${f.key}`, label: f.label })),
		{ key: 'usage', label: 'Dipakai', align: 'right' as const, hideOnMobile: true },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' as const }
	]);
	const enumFilters = $derived(ds.filters.map((k) => ds.fields.find((f) => f.key === k)).filter((f) => f && f.type === 'enum'));
	const subtitle = $derived(
		data.summary.active_count !== undefined ? `${data.summary.active_count} aktif · ${data.summary.inactive_count ?? 0} nonaktif` : 'Data referensi.'
	);
	const q = $derived(data.query);

	function confirmDelete(e: SubmitEvent, name: string) {
		// TODO(design): teks konfirmasi hapus master data tidak ada di DESIGN.md.
		if (!confirm(`Hapus "${name}"? Data yang sudah dipakai tidak dapat dihapus (nonaktifkan saja).`)) e.preventDefault();
	}
	const optLabel = (v: string) => ENUM_VALUE_LABEL[v] ?? v;
</script>

<a class="back" href="/settings/master">← Kembali</a>
<PageHeader title={ds.label} {subtitle}>
	{#snippet actions()}
		{#if data.canImport}<Button variant="secondary" href={`/imports?template=master-data-${ds.key}`}>Import Excel</Button>{/if}
		{#if data.canExport}<ExportButtons formats={[{ format: 'xlsx', label: 'Export Excel', action: `?/export&${pg.url.searchParams}` }]} />{/if}
		{#if data.canWrite && ds.can_create}<Button href={`/settings/master/${ds.key}/new`}>Tambah {ds.label}</Button>{/if}
	{/snippet}
</PageHeader>

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form && 'deleted' in form ? 'Data dihapus.' : null} sampleText="Endpoint master data belum tersedia di API, jadi daftar di bawah bukan data sebenarnya." />

<FilterBar q={q.q ?? ''} placeholder="Cari…" activeCount={Number(Boolean(q.is_active)) + enumFilters.filter((f) => f && q[f.key]).length} resetHref={`/settings/master/${ds.key}`}>
	<label>
		<span>Status</span>
		<select name="is_active">
			<option value="">Semua status</option>
			<option value="true" selected={q.is_active === 'true'}>Aktif</option>
			<option value="false" selected={q.is_active === 'false'}>Nonaktif</option>
		</select>
	</label>
	{#each enumFilters as f (f?.key)}
		{#if f}
			<label>
				<span>{f.label}</span>
				<select name={f.key}>
					<option value="">Semua</option>
					{#each f.enum ?? [] as o (o)}<option value={o} selected={q[f.key] === o}>{optLabel(o)}</option>{/each}
				</select>
			</label>
		{/if}
	{/each}
	<label>
		<span>Urutkan</span>
		<select name="sort">
			<option value="" selected={!q.sort}>Nama</option>
			<option value="code" selected={q.sort === 'code'}>Kode</option>
			<option value="-updated_at" selected={q.sort === '-updated_at'}>Terbaru diubah</option>
		</select>
	</label>
</FilterBar>

<div class:dim={loading} aria-busy={loading}>
	<Card pad={false}>
		{#if data.loadError && data.rows.length === 0}
			<EmptyState icon="circle-alert" title="Data tidak dapat dimuat" description={data.loadError}>
				<Button variant="secondary" href={pg.url.pathname + pg.url.search}>Coba lagi</Button>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada data yang cocok" description="Tidak ada data yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="search" title={`Belum ada ${ds.label}`} description="Data akan tampil di sini setelah ditambahkan.">
					{#if data.canWrite && ds.can_create}<Button href={`/settings/master/${ds.key}/new`}>Tambah {ds.label}</Button>{/if}
				</EmptyState>
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r: DatasetRecord) => r.id}>
				{#snippet cell(r: DatasetRecord, c)}
					{#if c.key === 'code'}
						{r.code ?? '—'}
					{:else if c.key === 'name'}
						<strong>{r.name}</strong>
					{:else if c.key.startsWith('f:')}
						{@const f = ds.fields.find((x) => `f:${x.key}` === c.key)}
						{#if f}{formatField(f, r)}{/if}
					{:else if c.key === 'usage'}
						{r.usage_count}
					{:else if c.key === 'status'}
						<Badge tone={r.is_active ? 'success' : 'neutral'}>{r.is_active ? 'Aktif' : 'Nonaktif'}</Badge>
					{:else}
						<span class="acts">
							{#if data.canWrite && r.allowed_actions.includes('edit')}
								<ActionLink icon="pencil" label={`Ubah ${r.name}`} href={`/settings/master/${ds.key}/${r.id}`} />
							{/if}
							{#if data.canWrite && ds.can_delete && r.allowed_actions.includes('delete')}
								<form method="POST" action="?/delete" use:enhance={submitWith((b) => (deleting = b ? r.id : null))} onsubmit={(e) => confirmDelete(e, r.name)}>
									<input type="hidden" name="id" value={r.id} />
									<Button type="submit" variant="ghost" icon="trash" busy={deleting === r.id}><span class="sr-only">Hapus</span></Button>
								</form>
							{/if}
						</span>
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
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
	.dim {
		opacity: 0.6;
		transition: opacity 0.15s;
	}
	.acts {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		justify-content: flex-end;
	}
</style>
