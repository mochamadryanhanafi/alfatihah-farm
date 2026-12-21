<script lang="ts">
	import { enhance } from '$app/forms';
	import { navigating, page as pg } from '$app/state';
	import { dateTime } from '#lib/format/index';
	import FileField from '#lib/impor/FileField.svelte';
	import { IMPORT_RESOURCE_LABEL, IMPORT_STATUS_LABEL, IMPORT_STATUS_TONE, label } from '#lib/impor/labels';
	import type { ImportRecord } from '#lib/impor/types';
	import { activeFilterCount, firstHref, nextHref } from '#lib/list/paging';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import { submitWith } from '#lib/pengaturan/enhance';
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
	let busy = $state(false);
	const loading = $derived(Boolean(navigating.to));
	const q = $derived(data.query);

	// svelte-ignore state_referenced_locally
	let templateKey = $state(form?.values?.template ?? data.selected ?? data.templates[0]?.key ?? '');
	const tpl = $derived(data.templates.find((t) => t.key === templateKey) ?? null);
	const err = (name: string) => form?.errors?.[name];

	const columns: Column[] = [
		{ key: 'file', label: 'Berkas' },
		{ key: 'resource', label: 'Jenis' },
		{ key: 'status', label: 'Status' },
		{ key: 'rows', label: 'Baris', align: 'right' },
		{ key: 'valid', label: 'Valid', align: 'right', hideOnMobile: true },
		{ key: 'warn', label: 'Peringatan', align: 'right', hideOnMobile: true },
		{ key: 'error', label: 'Galat', align: 'right', hideOnMobile: true },
		{ key: 'at', label: 'Dibuat' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	const n = (v: number | null) => (v === null ? '—' : v.toLocaleString('id-ID'));
	const kind = (i: ImportRecord) => (i.resource === 'master_data' && i.dataset ? `${label(IMPORT_RESOURCE_LABEL, i.resource)} · ${i.dataset}` : label(IMPORT_RESOURCE_LABEL, i.resource));
</script>

<PageHeader title="Import Excel" subtitle="Unggah berkas .xlsx atau .csv, periksa pratinjau barisnya, lalu proses. Semua baris diproses sekaligus atau tidak sama sekali." />

<Notices loadError={data.loadError} formError={form?.formError} />

<form method="POST" action="?/create" enctype="multipart/form-data" novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
	<FormSection title="Unggah Berkas">
		<PgField
			label="Jenis Impor"
			name="template"
			kind="select"
			required
			value={templateKey}
			error={err('template')}
			options={data.templates.length ? data.templates.map((t) => ({ value: t.key, label: t.label })) : [{ value: '', label: 'Tidak ada template yang boleh Anda impor' }]}
			oninput={(e) => (templateKey = (e.currentTarget as HTMLSelectElement).value)}
		/>
		<FileField label="Berkas" name="file" accept=".xlsx,.csv" required error={err('file')} hint="Format .xlsx atau .csv (UTF-8), maksimal 5 MB dan {tpl ? tpl.max_rows.toLocaleString('id-ID') : '5.000'} baris data, lembar pertama." />
	</FormSection>
	{#if tpl}
		<Card>
			<h2>Kolom template: {tpl.label}</h2>
			<p class="note">
				Kolom boleh ditulis dengan kunci atau label. Unduh template:
				<a href={`/imports/templates/${encodeURIComponent(tpl.key)}`} data-sveltekit-reload>Excel (.xlsx)</a> ·
				<a href={`/imports/templates/${encodeURIComponent(tpl.key)}?format=csv`} data-sveltekit-reload>CSV</a>
			</p>
			<ul class="cols">
				{#each tpl.columns as c (c.key)}
					<li><strong>{c.label}</strong>{#if c.required}<span class="req"> (wajib)</span>{/if}{#if c.example} · contoh: {c.example}{/if}{#if c.notes} · {c.notes}{/if}</li>
				{/each}
			</ul>
		</Card>
	{/if}
	<div class="foot"><Button type="submit" {busy} disabled={data.templates.length === 0}>Unggah dan Validasi</Button></div>
</form>

<h2 class="hist">Riwayat Impor</h2>
<FilterBar q="" placeholder="" activeCount={activeFilterCount(q, ['cursor', 'sort', 'q'])} resetHref="/imports" search={false}>
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua status</option>
			{#each Object.entries(IMPORT_STATUS_LABEL) as [k, l] (k)}<option value={k} selected={q.status === k}>{l}</option>{/each}
		</select>
	</label>
	<label>
		<span>Jenis</span>
		<select name="resource">
			<option value="">Semua jenis</option>
			{#each Object.entries(IMPORT_RESOURCE_LABEL) as [k, l] (k)}<option value={k} selected={q.resource === k}>{l}</option>{/each}
		</select>
	</label>
</FilterBar>

<div class:dim={loading} aria-busy={loading}>
	<Card pad={false}>
		{#if data.loadError && data.history.length === 0}
			<EmptyState icon="circle-alert" title="Riwayat impor tidak dapat dimuat" description={data.loadError}>
				<Button variant="secondary" href={pg.url.pathname + pg.url.search}>Coba lagi</Button>
			</EmptyState>
		{:else if data.history.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada impor yang cocok" description="Tidak ada impor yang sesuai dengan saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="file-text" title="Belum ada impor" description="Impor yang Anda unggah akan tampil di sini." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.history} rowKey={(i: ImportRecord) => i.id}>
				{#snippet cell(i: ImportRecord, c)}
					{#if c.key === 'file'}
						<strong>{i.file_name}</strong>
					{:else if c.key === 'resource'}
						{kind(i)}
					{:else if c.key === 'status'}
						<Badge tone={IMPORT_STATUS_TONE[i.status] ?? 'neutral'}>{label(IMPORT_STATUS_LABEL, i.status)}</Badge>
					{:else if c.key === 'rows'}
						{n(i.row_count)}
					{:else if c.key === 'valid'}
						{n(i.valid_count)}
					{:else if c.key === 'warn'}
						{n(i.warning_count)}
					{:else if c.key === 'error'}
						{n(i.error_count)}
					{:else if c.key === 'at'}
						{dateTime(i.created_at)}
					{:else}
						<span class="row-actions"><ActionLink icon="eye" label={`Lihat impor ${i.file_name}`} href={`/imports/${i.id}`} /></span>
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.history.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(pg.url.href), data.page.next_cursor) : undefined}
				firstHref={q.cursor ? firstHref(new URL(pg.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>

<style>
	.stack {
		display: grid;
		gap: 20px;
		margin-bottom: 28px;
	}
	.foot {
		display: flex;
		gap: 8px;
	}
	h2 {
		margin: 0 0 8px;
		font: 700 16px/24px var(--font-sans);
		color: var(--color-text);
	}
	.hist {
		margin-bottom: 12px;
	}
	.note {
		margin: 0 0 8px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.cols {
		margin: 0;
		padding-left: 18px;
		font: 400 13px/20px var(--font-sans);
		columns: 2 320px;
	}
	.req {
		color: var(--color-danger);
	}
	.dim {
		opacity: 0.6;
		transition: opacity 0.15s;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
	}
</style>
