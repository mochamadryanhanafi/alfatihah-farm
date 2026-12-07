<script lang="ts">
	import { navigating, page } from '$app/state';
	import { cursorHref as nextHref, firstPageHref as firstHref } from '#lib/tim/helpers';
	import { EMPLOYEE_STATUS_LABEL, label, SHIFT_LABEL } from '#lib/tim/labels';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import type { Employee } from '#lib/tim/types';

	let { data } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	// TODO(design): kolom No. HP dan Tanggal Masuk (DESIGN.md §7.1) tidak ada di respons daftar (kontrak §5.5: hanya di detail) → tidak ditampilkan.
	const columns: Column[] = [
		{ key: 'name', label: 'Nama', min: '160px' },
		{ key: 'position', label: 'Jabatan' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'shift', label: 'Shift' },
		{ key: 'status', label: 'Status' },
		{ key: 'login', label: 'Akun login' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	const statusTone = (st: string) => (st === 'active' ? 'success' : 'neutral');
</script>

<PageHeader title="Data ABK" subtitle="Tim kandang: penempatan kandang/blok/shift, akun login, dan data gaji.">
	{#snippet actions()}
		{#if data.canManage}<Button variant="secondary" href="/employee-movements/new">Pindahkan ABK</Button>{/if}
		{#if data.canManage}<Button href="/employees/new">Tambah ABK</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<TimSampleBanner what="Endpoint Data ABK" />{/if}

{#if s}
	<div class="grid3" class:loading>
		<StatCard label="ABK Aktif" value={s.active_count.toLocaleString('id-ID')} href="/employees?status=active" />
		<StatCard label="Terhubung Akun Login" value={s.linked_account_count.toLocaleString('id-ID')} />
		<StatCard label="Nonaktif" value={s.inactive_count.toLocaleString('id-ID')} href="/employees?status=inactive" />
	</div>
{/if}

<FilterBar q={data.query.q ?? ''} placeholder="Cari nama atau jabatan…" resetHref="/employees" activeCount={data.query.status ? 1 : 0}>
	<label>
		<span>Status</span>
		<select name="status">
			<option value="">Semua</option>
			<option value="active" selected={data.query.status === 'active'}>Aktif</option>
			<option value="inactive" selected={data.query.status === 'inactive'}>Nonaktif</option>
		</select>
	</label>
</FilterBar>

<div class="body" class:loading aria-busy={loading}>
	{#if data.loadError}
		<TimLoadError title="Data ABK tidak dapat dimuat" message={data.loadError} href="/employees" />
	{:else}
		<Card pad={false}>
			{#if data.items.length === 0}
				{#if data.filtered}
					<EmptyState icon="circle-alert" title="Tidak ada ABK yang cocok" description="Tidak ada ABK yang cocok dengan pencarian atau saringan Anda. Ubah kata kunci atau reset saringan." />
				{:else}
					<EmptyState icon="circle-user" title="Belum ada data ABK" description="Belum ada ABK yang terdaftar di farm ini." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.items as Employee[]} rowKey={(e) => e.id}>
					{#snippet cell(e, c)}
						{#if c.key === 'name'}
							<a href="/employees/{e.id}"><strong>{e.name}</strong></a>
						{:else if c.key === 'position'}{e.position?.name ?? '—'}
						{:else if c.key === 'pen'}{e.placement?.pen.name ?? 'Belum ditempatkan'}
						{:else if c.key === 'block'}{e.placement?.block.name ?? '—'}
						{:else if c.key === 'shift'}{e.placement ? label(SHIFT_LABEL, e.placement.shift) : '—'}
						{:else if c.key === 'status'}<Badge tone={statusTone(e.status)}>{label(EMPLOYEE_STATUS_LABEL, e.status)}</Badge>
						{:else if c.key === 'login'}{e.has_login_account ? 'Terhubung' : 'Belum terhubung'}
						{:else}<span class="row-actions"><ActionLink icon="eye" label="Detail" href="/employees/{e.id}" />{#if data.canManage}<ActionLink icon="pencil" label="Ubah" href="/employees/{e.id}/edit" />{#if e.status === 'active'}<ActionLink icon="arrow-right-left" label="Pindahkan" href="/employee-movements/new?employee_id={e.id}" />{/if}{/if}</span>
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
	.grid3 {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.loading {
		opacity: 0.6;
	}
	@media (max-width: 720px) {
		.grid3 {
			grid-template-columns: 1fr;
		}
	}
</style>
