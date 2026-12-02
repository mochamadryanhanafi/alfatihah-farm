<script lang="ts">
	import { navigating } from '$app/state';
	import { date, percent, weight } from '#lib/format/index';
	import { lbl, WAREHOUSE_TYPE_LABEL } from '#lib/gudang/labels';
	import CapacityBar from '#lib/gudang/CapacityBar.svelte';
	import GudangFilters from '#lib/gudang/GudangFilters.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import '#lib/gudang/gudang.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const n = (v: number) => v.toLocaleString('id-ID');
	const TYPE_OPTIONS = [{ value: '', label: 'Semua' }, ...Object.entries(WAREHOUSE_TYPE_LABEL).map(([value, label]) => ({ value, label }))];
</script>

<svelte:head><title>Cold Storage · AFMS</title></svelte:head>

<PageHeader title="Cold Storage" subtitle="Kapasitas dan stok per gudang dingin.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/lots/new">Penerimaan Manual</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="cold storage" />{/if}

<div class="g-page" class:g-loading={loading} aria-busy={loading}>
	{#if s}
		<div class="g-stats g-4">
			<StatCard label="Kapasitas Total" value={weight(s.capacity_weight_g)} />
			<StatCard label="Stok Saat Ini" value={weight(s.stock_weight_g)} sub="Utilisasi {percent(s.utilization_percent)}" />
			<StatCard label="LOT Berstok" value={n(s.stock_count)} href="/lots" />
			<StatCard
				label="Hampir Kedaluwarsa"
				value={n(s.near_expiry_count)}
				sub="≤ 7 hari · sudah kedaluwarsa {n(s.expired_count)}"
				tone={s.expired_count > 0 ? 'danger' : s.near_expiry_count > 0 ? 'warning' : 'neutral'}
				href="/lots?condition=near_expiry"
			/>
		</div>

		{#if s.pending_batches.length > 0}
			<Card>
				<h2 class="g-card-title">Karkas segar menunggu diterima</h2>
				<ul class="pending">
					{#each s.pending_batches as p (p.id)}
						<li>
							<a href="/slaughter/{p.id}"><strong>{p.number}</strong></a>
							<span class="g-muted">dipotong {date(p.slaughter_date)} · {p.carcass_count} karkas · {weight(p.total_weight_g)}</span>
							{#if data.canManage && (p.allowed_actions ?? []).some((a: string) => a === 'receive' || a === 'receive_to_cold_storage')}<a href="/storages/receive/{p.id}">Terima</a>{/if}
						</li>
					{/each}
				</ul>
			</Card>
		{/if}
		{#if s.unplaced_stock_count > 0}
			<p class="banner info" role="status">
				<Icon name="circle-alert" size={20} />
				<span>{s.unplaced_stock_count} stok produk belum punya lokasi rak dan perlu ditempatkan. <a href="/lots">Lihat LOT</a></span>
			</p>
		{/if}
	{/if}

	<GudangFilters resetHref="/storages" activeCount={data.type ? 1 : 0}>
		<label>
			Tipe
			<select name="type">
				{#each TYPE_OPTIONS as o (o.value)}<option value={o.value} selected={o.value === data.type}>{o.label}</option>{/each}
			</select>
		</label>
	</GudangFilters>

	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Daftar gudang tidak dapat dimuat" description={data.loadError}>
				<a class="g-link-btn" href="/storages">Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if data.rows.length === 0}
		<Card pad={false}>
			{#if data.filtered}
				<EmptyState icon="circle-alert" title="Tidak ada gudang yang cocok" description="Ubah atau reset saringan tipe.">
					<a class="g-link-btn" href="/storages">Reset saringan</a>
				</EmptyState>
			{:else}
				<EmptyState icon="circle-alert" title="Belum ada gudang" description="Gudang dikelola dari master data di web." />
			{/if}
		</Card>
	{:else}
		<div class="grid">
			{#each data.rows as w (w.id)}
				<!-- TODO(design): "badge status" kartu gudang tidak didefinisikan; diturunkan dari jumlah kedaluwarsa. -->
				<a class="wh" href="/storages/{w.id}">
					<div class="top">
						<div>
							<h2>{w.name}</h2>
							<p class="g-muted">{w.code} · {lbl(WAREHOUSE_TYPE_LABEL, w.type)} · {w.location_count} lokasi</p>
						</div>
						{#if w.expired_count > 0}<Badge tone="danger">Ada kedaluwarsa</Badge>
						{:else if w.near_expiry_count > 0}<Badge tone="warning">Hampir kedaluwarsa</Badge>
						{:else}<Badge tone="success">Normal</Badge>{/if}
					</div>
					<p class="fill"><strong>{weight(w.stock_weight_g)}</strong> <span class="g-muted">/ {weight(w.capacity_weight_g)}</span> <span class="util">{percent(w.utilization_percent)}</span></p>
					<CapacityBar percent={w.utilization_percent} label="Utilisasi {w.name}" />
					<dl class="mini">
						<div><dt>LOT</dt><dd>{w.stock_count}</dd></div>
						<div><dt>Hampir Kedaluwarsa</dt><dd>{w.near_expiry_count}</dd></div>
						<div><dt>Sudah Kedaluwarsa</dt><dd>{w.expired_count}</dd></div>
					</dl>
				</a>
			{/each}
		</div>
		<Card pad={false}><Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextHref} firstHref={data.firstHref} /></Card>
	{/if}
</div>

<style>
	.banner {
		margin: 0;
	}
	.pending {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pending li {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 12px;
		align-items: baseline;
	}
	.grid {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (min-width: 1100px) {
		.grid {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.wh {
		display: grid;
		gap: 12px;
		align-content: start;
		padding: 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
	}
	.wh:hover {
		border-color: var(--color-brand-600);
	}
	.top {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		align-items: flex-start;
	}
	h2 {
		margin: 0;
		font: 600 16px/24px var(--font-sans);
	}
	p {
		margin: 0;
	}
	.fill {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 6px;
		font: 400 14px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.util {
		margin-left: auto;
		font-weight: 700;
	}
	.mini {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
		margin: 0;
	}
	.mini dt {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.mini dd {
		margin: 0;
		font: 700 18px/24px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
</style>
