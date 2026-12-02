<script lang="ts">
	import { navigating, page } from '$app/state';
	import { weight } from '#lib/format/index';
	import { firstHref, nextHref } from '#lib/ternak/links';
	import AnimalsTable from '#lib/ternak/AnimalsTable.svelte';
	import BulkBar from '#lib/ternak/BulkBar.svelte';
	import { CONDITION_LABEL, SEX_LABEL } from '#lib/ternak/labels';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import ListActions from '#lib/ternakform/ListActions.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	// Aksi massal: pilihan baris (lintas halaman selama halaman ini tetap terpasang). Bar hanya dirender bila ada aksi yang diizinkan.
	let selected = $state<string[]>([]);
	const bulkForm = $derived(form && form.action === 'bulk' ? form : null);
	const bulkAction = $derived('?' + [...page.url.searchParams].filter(([k]) => k !== 'cursor').map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`).concat('/bulk').join('&'));

	const CHIPS = [
		{ key: 'all', label: 'Semua' },
		{ key: 'active', label: 'Aktif' },
		{ key: 'sold_alive', label: 'Terjual' },
		{ key: 'slaughtered', label: 'Dipotong' },
		{ key: 'dead', label: 'Mati' }
	];

	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	const s = $derived(data.summary);

	/** Tautan chip: pertahankan saringan lanjutan & pencarian, buang kursor. */
	function chipHref(key: string): string {
		const u = new URLSearchParams(page.url.searchParams.toString());
		u.delete('cursor');
		u.set('status', key);
		return `/animals?${u}`;
	}
	const retryHref = $derived(page.url.pathname + page.url.search);
	const hasCursor = $derived(Boolean(page.url.searchParams.get('cursor')));
</script>

<PageHeader title="Master Data Ternak" subtitle="Pusat database seluruh domba — aktif maupun yang sudah keluar. Ternak baru dicatat lewat Ternak Masuk.">
	{#snippet actions()}
		<ListActions exportAction={data.canExport ? `?/export&${page.url.searchParams}` : null} exportError={form?.exportError} importHref={data.importHref} />
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint ternak belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if s}
		<div class="grid4">
			<!-- TODO(design): DESIGN.md memuat Populasi Aktif (Jantan · Betina), Siap Potong, rata-rata bobot; kontrak 02 §5.1 hanya mengirim Sakit, Dikarantina, Total Bobot (populasi aktif). -->
			<StatCard label="Ternak (sesuai chip & filter)" value={data.page.total === undefined ? '—' : n(data.page.total)} />
			<StatCard label="Sakit" value={n(s.sick_count)} tone={s.sick_count > 0 ? 'warning' : 'neutral'} href="/animals?status=active&condition=sick" />
			<StatCard label="Dikarantina" value={n(s.quarantined_count)} href="/animals?status=active&is_quarantined=true" />
			<StatCard label="Total Bobot" value={weight(s.total_weight_g)} sub="Populasi aktif" />
		</div>
	{/if}

	<div class="chips" role="group" aria-label="Status ternak">
		{#each CHIPS as c (c.key)}
			<a href={chipHref(c.key)} class:on={data.chip === c.key} aria-current={data.chip === c.key ? 'true' : undefined}>{c.label}</a>
		{/each}
	</div>

	<FilterBar q={data.filters.q ?? ''} placeholder="Cari eartag" activeCount={data.advanced} resetHref="/animals?status={data.chip}" hiddenFields={{ status: data.chip }}>
		{#if data.pens && data.pens.length}
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Kelamin</span>
			<select name="sex">
				<option value="">Semua</option>
				{#each Object.entries(SEX_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.sex === k}>{v}</option>{/each}
			</select>
		</label>
		{#if data.breeds && data.breeds.length}
			<label>
				<span>Ras</span>
				<select name="breed_id">
					<option value="">Semua</option>
					{#each data.breeds as b (b.id)}<option value={b.id} selected={data.filters.breed_id === b.id}>{b.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Kondisi</span>
			<select name="condition">
				<option value="">Semua</option>
				{#each Object.entries(CONDITION_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.condition === k}>{v}</option>{/each}
			</select>
		</label>
		<label>
			<span>Dikarantina</span>
			<select name="is_quarantined">
				<option value="">Semua</option>
				<option value="true" selected={data.filters.is_quarantined === 'true'}>Ya</option>
				<option value="false" selected={data.filters.is_quarantined === 'false'}>Tidak</option>
			</select>
		</label>
	</FilterBar>

	{#if data.bulkActions.length}
		<BulkBar bind:selected actions={data.bulkActions} action={bulkAction} total={data.page.total} shown={data.rows.length} pens={data.pens ?? []} blocks={data.blocks} partners={data.partners} today={data.today} result={bulkForm} />
	{/if}

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Data ternak tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={retryHref}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada ternak yang cocok dengan filter" description="Ubah kata kunci atau saringan, lalu coba lagi.">
					<a class="retry" href="/animals?status=all">Reset filter</a>
					{#if data.canIntake}<a class="retry" href="/animals/incoming/new">Catat Ternak Masuk</a>{/if}
				</EmptyState>
			{:else}
				<EmptyState icon="rabbit" title="Belum ada ternak" description="Ternak baru dicatat lewat Ternak Masuk.">
					{#if data.canIntake}<a class="retry" href="/animals/incoming/new">Catat Ternak Masuk</a>{:else}<a class="retry" href="/animals/incoming">Ke Ternak Masuk</a>{/if}
				</EmptyState>
			{/if}
		{:else}
			<AnimalsTable rows={data.rows} selectable={data.bulkActions.length > 0} bind:selected />
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={hasCursor ? firstHref(new URL(page.url.href)) : undefined}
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
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		padding: 4px;
		width: fit-content;
		max-width: 100%;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.chips a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.chips a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
