<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import KandangFilter from '#lib/kandang/KandangFilter.svelte';
	import { firstPageHref, nextCursorHref, nf, placeLabel, signedInt } from '#lib/kandang/helpers';
	import { label, SUPPLY_STATUS_LABEL, supplyTone } from '#lib/kandang/labels';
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
	const columns = [
		{ key: 'no', label: 'No.' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'shift', label: 'Shift' },
		{ key: 'place', label: 'Kandang/Blok' },
		{ key: 'system', label: 'Sistem', align: 'right' as const },
		{ key: 'physical', label: 'Fisik', align: 'right' as const },
		{ key: 'diff', label: 'Selisih', align: 'right' as const },
		{ key: 'feed', label: 'Pakan' },
		{ key: 'water', label: 'Air' },
		{ key: 'people', label: 'Dari → Kepada' }
	];
</script>

<PageHeader title="Serah Terima Shift" subtitle="Hitung fisik per kandang/blok dibandingkan dengan stok sistem.">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/handovers/new">Input Serah Terima</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint serah terima belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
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
			<StatCard label="Serah Terima Hari Ini" value={nf(s.today_count)} />
			<StatCard label="Ada Selisih Bulan Ini" value={nf(s.difference_count_this_month)} tone={s.difference_count_this_month > 0 ? 'warning' : 'neutral'} href="/handovers?has_difference=true" />
		</div>
	{/if}

	<Card pad={false}>
		<KandangFilter q={data.q} placeholder="Cari nomor, kandang, blok, masalah…" activeCount={data.activeCount} resetHref="/handovers">
			<label>Tanggal Mulai <input type="date" name="from" value={data.from} /></label>
			<label>Tanggal Akhir <input type="date" name="to" value={data.to} /></label>
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua kandang</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
			<label>
				<span>Shift</span>
				<select name="shift_id">
					<option value="">Semua shift</option>
					{#each data.shifts as sh (sh.id)}<option value={sh.id} selected={data.filters.shift_id === sh.id}>{sh.label}{sh.sublabel ? ` (${sh.sublabel})` : ''}</option>{/each}
				</select>
			</label>
			<label class="check"><input type="checkbox" name="has_difference" value="true" checked={data.hasDifference} /> Hanya yang berselisih</label>
		</KandangFilter>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Serah terima tidak dapat dimuat" description={data.loadError}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			<!-- TODO(design): teks kosong Serah Terima belum ada di DESIGN.md; kontrak menyebut "Tidak ada selisih" untuk saringan selisih -->
			{#if data.hasDifference && !data.q && Object.keys(data.filters).length === 1}
				<EmptyState icon="search" title="Tidak ada selisih" description="Tidak ada serah terima yang berselisih." />
			{:else if data.filtered}
				<EmptyState icon="search" title="Tidak ada serah terima yang cocok" description="Tidak ada serah terima yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="scale" title="Belum ada serah terima" description="Serah terima shift akan tampil di sini setelah dicatat." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'no'}<a href="/handovers/{r.id}">{r.number}</a>
					{:else if c.key === 'date'}{date(r.date)} <span class="k-muted">{r.handover_time}</span>
					{:else if c.key === 'shift'}{r.from_shift.name} → {r.to_shift.name}
					{:else if c.key === 'place'}{placeLabel(r.pen, r.block)}{#if !r.block} <span class="k-muted">(seluruh kandang)</span>{/if}
					{:else if c.key === 'system'}{nf(r.system_count)}
					{:else if c.key === 'physical'}{nf(r.physical_count)}
					{:else if c.key === 'diff'}
						{#if r.difference === 0}<Badge tone="success">Sesuai (0)</Badge>{:else}<Badge tone={r.difference < 0 ? 'danger' : 'warning'}>{signedInt(r.difference)}</Badge>{/if}
					{:else if c.key === 'feed'}<Badge tone={supplyTone(r.feed_status)}>{label(SUPPLY_STATUS_LABEL, r.feed_status)}</Badge>
					{:else if c.key === 'water'}<Badge tone={supplyTone(r.water_status)}>{label(SUPPLY_STATUS_LABEL, r.water_status)}</Badge>
					{:else}{r.giver.name} → {r.receiver.name}{/if}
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
