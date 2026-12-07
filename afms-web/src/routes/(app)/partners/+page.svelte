<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { rupiah } from '#lib/format/index';
	import { label, PARTNER_SCHEME_LABEL, PARTNER_STATUS_LABEL, partnerStatusTone } from '#lib/keuangan/labels';
	import ActionLink from '#lib/ui/ActionLink.svelte';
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

	// TODO(design): kolom Kode dan PIC/Kontak (telepon) belum ada di respons daftar (kontrak 06 §4.4; `code` hanya di detail setelah 07 §7).
	const columns = $derived<Column[]>([
		{ key: 'name', label: 'Nama Mitra', min: '160px' },
		{ key: 'pic', label: 'PIC' },
		{ key: 'scheme', label: 'Skema' },
		{ key: 'livestock', label: 'Ternak Aktif', min: '140px' },
		...(data.showLiability ? [{ key: 'liability', label: 'Kewajiban', align: 'right' as const, min: '130px' }] : []),
		{ key: 'status', label: 'Status' },
		{ key: 'actions', label: 'Aksi' }
	]);
</script>

<PageHeader title="Mitra" subtitle="Pemilik ternak titipan/kerja sama — terpisah dari customer.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/partners/new">Tambah Mitra</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Data contoh: endpoint mitra belum diimplementasikan di API, baris di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Mitra tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else}
		{#if s}
			<div class="grid3">
				<StatCard label="Jumlah Mitra" value={s.partner_count.toLocaleString('id-ID')} />
				<StatCard label="Ternak Mitra di Stok" value="{s.livestock_in_stock_count.toLocaleString('id-ID')} ekor" />
				{#if s.liability_amount !== undefined}
					<StatCard label="Total Kewajiban ke Mitra" value={rupiah(s.liability_amount)} sub="saldo ledger semua mitra" tone="warning" />
				{/if}
			</div>
		{/if}

		<FilterBar q={data.q.q ?? ''} placeholder="Cari nama mitra atau PIC…" activeCount={data.activeCount} resetHref="/partners">
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(PARTNER_STATUS_LABEL) as [k, v] (k)}
						<option value={k} selected={k === data.q.status}>{v}</option>
					{/each}
				</select>
			</label>
			<!-- TODO(design): saringan Skema (DESIGN.md §10.1) belum ada parameternya di kontrak 06 §5.4 (hanya q dan status). -->
		</FilterBar>

		<Card pad={false}>
			{#if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada mitra yang cocok" description="Tidak ada mitra yang cocok dengan pencarian atau saringan Anda. Ubah saringan atau setel ulang.">
						<a class="retry" href="/partners">Reset</a>
					</EmptyState>
				{:else}
					<EmptyState icon="handshake" title="Belum ada mitra" description="Mitra pemilik ternak titipan atau kerja sama akan tampil di sini." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'name'}
							<a href="/partners/{r.id}"><strong>{r.name}</strong></a>
						{:else if c.key === 'pic'}
							{r.pic_name ?? '—'}
						{:else if c.key === 'scheme'}
							{label(PARTNER_SCHEME_LABEL, r.scheme)}
						{:else if c.key === 'livestock'}
							{#if r.active_livestock_count === 0}
								Tanpa ternak aktif
							{:else}
								{r.active_livestock_count.toLocaleString('id-ID')} ekor
								{#if r.pen_names.length}<span class="sub">{r.pen_names.join(', ')}</span>{/if}
							{/if}
						{:else if c.key === 'liability'}
							{r.liability_amount === undefined ? '' : rupiah(r.liability_amount)}
						{:else if c.key === 'status'}
							<Badge tone={partnerStatusTone(r.status)}>{label(PARTNER_STATUS_LABEL, r.status)}</Badge>
						{:else if c.key === 'actions'}
							<span class="row-actions">
								<ActionLink icon="eye" label="Profil {r.name}" href="/partners/{r.id}" />
								{#if data.canManage}<ActionLink icon="pencil" label="Ubah {r.name}" href="/partners/{r.id}/edit" />{/if}
							</span>
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			{/if}
		</Card>
	{/if}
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
	.grid3 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 960px) {
		.grid3 {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
