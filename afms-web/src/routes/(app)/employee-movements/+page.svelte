<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date } from '#lib/format/index';
	import { cursorHref as nextHref, firstPageHref as firstHref } from '#lib/tim/helpers';
	import { label, TRANSFER_TYPE_LABEL } from '#lib/tim/labels';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimPlacement from '#lib/tim/TimPlacement.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import type { StaffTransfer } from '#lib/tim/types';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	// TODO(design): "No." dan "Disetujui oleh" (DESIGN.md §7.3) tidak ada di kontrak: StaffTransfer tidak punya nomor dan hanya
	// mengirim `created_by` → kolom dicatat sebagai "Dicatat oleh". Tidak ada halaman detail (tidak ada GET /v1/employee-transfers/{id}).
	const columns: Column[] = [
		{ key: 'date', label: 'Tanggal Efektif' },
		{ key: 'employee', label: 'ABK' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'from', label: 'Farm/Kandang Asal' },
		{ key: 'to', label: 'Farm/Kandang Tujuan' },
		{ key: 'reason', label: 'Alasan', min: '160px' },
		{ key: 'by', label: 'Dicatat oleh' }
	];
</script>

<PageHeader title="Perpindahan ABK" subtitle="Riwayat pindah farm/kandang/blok/shift — tidak dapat diubah.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/employee-movements/new">Pindahkan ABK</Button>{/if}
	{/snippet}
</PageHeader>
{#if page.url.searchParams.get('dicatat') === '1'}
	<!-- TODO(design): kalimat sukses belum ada di DESIGN.md §7.3. -->
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Perpindahan ABK tercatat.</span></p>
{/if}

{#if data.sample}<TimSampleBanner what="Endpoint Perpindahan ABK" />{/if}

{#if s}
	<div class="grid2" class:loading>
		<StatCard label="Perpindahan bulan ini" value={s.month_transfer_count.toLocaleString('id-ID')} />
		<StatCard label="ABK yang berpindah" value={`Dari ${s.month_employee_count.toLocaleString('id-ID')} ABK`} />
	</div>
{/if}

<FilterBar q={data.query.q ?? ''} placeholder="Cari nama ABK, kandang asal/tujuan…" resetHref="/employee-movements" />

<div class="body" class:loading aria-busy={loading}>
	{#if data.loadError}
		<TimLoadError title="Perpindahan ABK tidak dapat dimuat" message={data.loadError} href="/employee-movements" />
	{:else}
		<Card pad={false}>
			{#if data.items.length === 0}
				{#if data.filtered}
					<EmptyState icon="circle-alert" title="Tidak ada perpindahan yang cocok" description="Tidak ada perpindahan yang cocok dengan pencarian Anda. Ubah kata kunci atau reset." />
				{:else}
					<EmptyState icon="circle-alert" title="Belum ada perpindahan ABK" description="Belum ada riwayat perpindahan yang tercatat." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.items as StaffTransfer[]} rowKey={(x) => x.id}>
					{#snippet cell(x, c)}
						{#if c.key === 'date'}{date(x.effective_date)}
						{:else if c.key === 'employee'}<a href="/employees/{x.employee.id}">{x.employee.name}</a>
						{:else if c.key === 'type'}<Badge>{label(TRANSFER_TYPE_LABEL, x.type)}</Badge>
						{:else if c.key === 'from'}<TimPlacement side={x.from} />
						{:else if c.key === 'to'}<TimPlacement side={x.to} />
						{:else if c.key === 'reason'}{x.reason}
						{:else}{x.created_by?.name ?? '—'}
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
	.grid2 {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.loading {
		opacity: 0.6;
	}
	@media (max-width: 720px) {
		.grid2 {
			grid-template-columns: 1fr;
		}
	}
</style>
