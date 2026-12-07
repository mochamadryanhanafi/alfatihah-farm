<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { byItemText, firstPageHref, nextCursorHref, nf, periodLabel, qty } from '#lib/kandang/helpers';
	import KandangFilter from '#lib/kandang/KandangFilter.svelte';
	import { label, TIME_SLOT_LABEL } from '#lib/kandang/labels';
	import PeriodTabs from '#lib/kandang/PeriodTabs.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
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
	const pLabel = $derived(periodLabel(data.period.key));
	const columns = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'slot', label: 'Waktu' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'items', label: 'Jenis Pakan', min: '160px' },
		{ key: 'qty', label: 'Jumlah', align: 'right' as const },
		{ key: 'unit', label: 'Satuan' },
		{ key: 'officer', label: 'Petugas' },
		{ key: 'notes', label: 'Keterangan' },
		{ key: 'act', label: 'Aksi' }
	];
	// Kolom "Nilai" DESIGN §6.5 tidak dirender: butir daftar tidak memuat field uang untuk siapa pun (kontrak 03 §5.6.1); nilai ada di Detail.
	const hidden = $derived({
		...(data.period.key !== 'today' ? { period: data.period.key } : {}),
		...(data.period.key === 'custom' && data.period.from ? { from: data.period.from, to: data.period.to } : {})
	});
</script>

<PageHeader title="Pemberian Pakan" subtitle="Catatan pemberian pakan harian per kandang.">
	{#snippet actions()}
		{#if data.canCreate}<Button href="/feedings/new">Catat Pemberian</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint pemberian pakan belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.period.invalid}
	<p class="banner danger k-banner" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan periode bawaan.</span>
	</p>
{/if}

<PeriodTabs active={data.period.key} from={data.period.from} to={data.period.to} />

<div class="k-page" class:loading aria-busy={loading}>
	{#if s}
		<div class="k-grid4">
			<StatCard label="Pakan Terpakai {pLabel}" value="{qty(s.total_qty)} {s.unit}" sub={byItemText(s.by_item) || undefined} />
			{#if s.total_value_amount !== undefined}<StatCard label="Nilai Pemakaian {pLabel}" value={rupiah(s.total_value_amount)} />{/if}
		</div>
	{/if}

	<Card pad={false}>
		<div class="k-pad k-card-head"><h2>Daftar Pemberian Pakan</h2></div>
		<KandangFilter search={false} activeCount={data.activeCount} resetHref="/feedings" hiddenFields={hidden}>
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua kandang</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
			<label>
				<span>Waktu</span>
				<select name="time_slot">
					<option value="">Semua waktu</option>
					{#each Object.entries(TIME_SLOT_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.time_slot === k}>{v}</option>{/each}
				</select>
			</label>
			<label>
				<span>Jenis pakan</span>
				<select name="item_id">
					<option value="">Semua jenis pakan</option>
					{#each data.items as i (i.id)}<option value={i.id} selected={data.filters.item_id === i.id}>{i.label}</option>{/each}
				</select>
			</label>
		</KandangFilter>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Pemberian pakan tidak dapat dimuat" description={data.loadError}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			<!-- TODO(design): teks kosong Pemberian Pakan belum ada di DESIGN.md -->
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada catatan yang cocok" description="Tidak ada pemberian pakan yang sesuai dengan saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="warehouse" title="Belum ada pemberian pakan" description="Catatan pemberian pakan pada periode ini akan tampil di sini." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}<a href="/feedings/{r.id}">{date(r.date)}</a><div class="k-muted">{r.number}</div>
					{:else if c.key === 'slot'}{label(TIME_SLOT_LABEL, r.time_slot)}
					{:else if c.key === 'pen'}{r.pen.name}{r.block ? ` / ${r.block.name}` : ''}
					{:else if c.key === 'items'}{r.items.map((i) => `${i.item.name} ${qty(i.qty)}`).join(', ')}{#if r.item_count !== r.items.length} · {nf(r.item_count)} jenis{/if}
					{:else if c.key === 'qty'}{qty(r.total_qty)}
					{:else if c.key === 'unit'}{r.unit}
					{:else if c.key === 'officer'}{r.officer.name}
					{:else if c.key === 'notes'}{r.notes ?? '—'}
					{:else}<span class="row-actions"><ActionLink icon="eye" label="Detail" href="/feedings/{r.id}" /></span>{/if}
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
