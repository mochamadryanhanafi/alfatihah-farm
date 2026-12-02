<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import KandangFilter from '#lib/kandang/KandangFilter.svelte';
	import { firstPageHref, nextCursorHref, nf, placeLabel } from '#lib/kandang/helpers';
	import { label, QUARANTINE_REASON_LABEL, TRANSFER_REASON_LABEL, TRANSFER_STATUS_LABEL, TRANSFER_TYPE_LABEL } from '#lib/kandang/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const byType = $derived(s ? `Kandang ${s.count_by_type.pen ?? 0} · Blok ${s.count_by_type.block ?? 0} · Hewan ${s.count_by_type.animal ?? 0}` : undefined);
	const columns = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'type', label: 'Jenis Mutasi' },
		{ key: 'src', label: 'Kandang/Blok Asal' },
		{ key: 'dst', label: 'Kandang/Blok Tujuan' },
		{ key: 'reason', label: 'Alasan Mutasi' },
		{ key: 'count', label: 'Jumlah Ekor', align: 'right' as const },
		{ key: 'pic', label: 'PIC' }
	];
</script>

<PageHeader title="Mutasi" subtitle="Pindah ternak antar kandang atau antar blok — langsung tercatat saat disimpan.">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/transfers/new">Buat Mutasi</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint mutasi belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.rangeInvalid}
	<p class="banner danger k-banner" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: isi Tanggal Mulai dan Tanggal Akhir, dan tanggal mulai tidak boleh setelah tanggal akhir.</span>
	</p>
{/if}

<div class="k-page" class:loading aria-busy={loading}>
	{#if s}
		<div class="k-grid4">
			<StatCard label="Mutasi Bulan Ini" value={nf(s.transfer_count)} sub={byType} />
			<StatCard label="Ternak Dipindah Bulan Ini" value="{nf(s.livestock_moved_count)} ekor" />
		</div>
	{/if}

	{#if data.sentOld.length > 0}
		<!-- TODO(design): teks banner mutasi lama belum selesai belum ada di DESIGN.md (hanya "daftar tautan kode") -->
		<p class="banner k-banner warning" role="status">
			<Icon name="circle-alert" size={20} />
			<span>
				<strong>Mutasi lama belum selesai:</strong>
				{#each data.sentOld as t, i (t.id)}{#if i > 0}, {/if}<a href="/transfers/{t.id}">{t.number}</a>{/each}.
			</span>
		</p>
	{/if}

	<Card pad={false}>
		<KandangFilter q={data.q} placeholder="Cari nomor, kandang, blok, eartag…" activeCount={data.activeCount} resetHref="/transfers">
			<label>Tanggal Mulai <input type="date" name="from" value={data.from} /></label>
			<label>Tanggal Akhir <input type="date" name="to" value={data.to} /></label>
			<label>
				<span>Jenis</span>
				<select name="type">
					<option value="">Semua jenis</option>
					{#each Object.entries(TRANSFER_TYPE_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.type === k}>{v}</option>{/each}
				</select>
			</label>
			<label>
				<span>Kandang (asal atau tujuan)</span>
				<select name="pen_id">
					<option value="">Semua kandang</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua status</option>
					{#each Object.entries(TRANSFER_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.status === k}>{v}</option>{/each}
				</select>
			</label>
			<!-- TODO(design): filter terpisah "kandang asal / kandang tujuan / blok" (DESIGN §6.2) — kontrak hanya punya pen_id & block_id yang cocok asal ATAU tujuan; pilihan blok menunggu lookup blok bergantung kandang. -->
		</KandangFilter>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Mutasi tidak dapat dimuat" description={data.loadError}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			<!-- TODO(design): teks kosong daftar Mutasi belum ada di DESIGN.md -->
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada mutasi yang cocok" description="Tidak ada mutasi yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="rabbit" title="Belum ada mutasi" description="Mutasi ternak antar kandang atau blok akan tampil di sini setelah dicatat." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}
						<a href="/transfers/{r.id}">{date(r.date)}</a>
						<div class="k-muted">{r.number}{#if r.status !== 'recorded'} <Badge tone="warning">{label(TRANSFER_STATUS_LABEL, r.status)}</Badge>{/if}</div>
					{:else if c.key === 'type'}{label(TRANSFER_TYPE_LABEL, r.type)}
					{:else if c.key === 'src'}{placeLabel(r.source_pen, r.source_block)}
					{:else if c.key === 'dst'}{placeLabel(r.dest_pen, r.dest_block)}
					{:else if c.key === 'reason'}
						{label(TRANSFER_REASON_LABEL, r.reason)}
						{#if r.reason === 'quarantine' && r.quarantine_reason}<div><Badge tone="warning">Karantina · {label(QUARANTINE_REASON_LABEL, r.quarantine_reason)}</Badge></div>{/if}
						{#if r.reason === 'other' && r.reason_note}<div class="k-muted">{r.reason_note}</div>{/if}
					{:else if c.key === 'count'}{nf(r.livestock_count)}
					{:else}{r.pic.name}{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextCursorHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={page.url.searchParams.has('cursor') ? firstPageHref(new URL(page.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>
