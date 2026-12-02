<script lang="ts">
	import { date, percent, weight } from '#lib/format/index';
	import { daysToExpiryText, fillPercent, lbl, OCCUPANCY_LABEL, STOCK_STATUS_LABEL, stockNumber, stockStatusTone, WAREHOUSE_TYPE_LABEL } from '#lib/gudang/labels';
	import CapacityBar from '#lib/gudang/CapacityBar.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import '#lib/gudang/gudang.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();
	const w = $derived(data.warehouse);
	const base = $derived(`/storages/${w.id}`);
	const OCC = ['all', 'occupied', 'empty'] as const;
</script>

<svelte:head><title>{w.name} · Cold Storage · AFMS</title></svelte:head>

<a class="g-back" href="/storages">← Kembali</a>
<PageHeader title={w.name} subtitle="{w.code} · {lbl(WAREHOUSE_TYPE_LABEL, w.type)} · {w.location_count} lokasi" />

{#if data.sample}<SampleBanner what="cold storage" />{/if}

<div class="g-page">
	<div class="g-stats g-4">
		<StatCard label="Kapasitas" value={weight(w.capacity_weight_g)} />
		<StatCard label="Stok" value={weight(w.stock_weight_g)} />
		<StatCard label="Utilisasi" value={percent(w.utilization_percent)} tone={w.utilization_percent >= 90 ? 'danger' : w.utilization_percent >= 75 ? 'warning' : 'neutral'} />
		<StatCard label="LOT Berstok" value={String(w.stock_count)} sub="Hampir kedaluwarsa {w.near_expiry_count} · kedaluwarsa {w.expired_count}" href="/lots" />
	</div>
	<CapacityBar percent={w.utilization_percent} label="Utilisasi {w.name}" />

	<nav class="g-chips" aria-label="Saringan lokasi">
		{#each OCC as o (o)}
			<a href={o === 'all' ? base : `${base}?occupancy=${o}`} aria-current={data.occupancy === o ? 'true' : undefined}>{OCCUPANCY_LABEL[o]}</a>
		{/each}
	</nav>

	{#if w.zones.length === 0}
		<Card><p class="g-muted">Tidak ada lokasi yang cocok.</p></Card>
	{:else}
		{#each w.zones as z (z.name)}
			<Card>
				<h2 class="g-card-title">{z.name} <span class="g-muted">· {z.location_count} lokasi · {weight(z.stock_weight_g)}</span></h2>
				<div class="locs">
					{#each z.locations as l (l.id)}
						{@const pct = fillPercent(l.stock_weight_g, l.capacity_weight_g)}
						<section class="loc" aria-label="Lokasi {l.code}">
							<div class="lhead">
								<strong>{l.code}</strong>
								<span class="g-muted g-num">{weight(l.stock_weight_g)} / {weight(l.capacity_weight_g)}</span>
							</div>
							<CapacityBar percent={pct} label="Isi lokasi {l.code}" />
							{#if l.stocks.length === 0}
								<p class="g-muted">Kosong</p>
							{:else}
								<ul>
									{#each l.stocks as st (st.id)}
										<li>
											<a href="/lots/{st.id}">{stockNumber(st.number)}</a>
											<span>{st.product_name} · {weight(st.weight_g)}</span>
											<span class="g-muted">kedaluwarsa {date(st.expires_on)} ({daysToExpiryText(st.days_to_expiry)})</span>
											{#if st.status === 'expired' || st.status === 'near_expiry'}<Badge tone={stockStatusTone(st.status)}>{lbl(STOCK_STATUS_LABEL, st.status)}</Badge>{/if}
										</li>
									{/each}
								</ul>
							{/if}
						</section>
					{/each}
				</div>
			</Card>
		{/each}
	{/if}
</div>

<style>
	.locs {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.locs {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (min-width: 1100px) {
		.locs {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.loc {
		display: grid;
		gap: 8px;
		align-content: start;
		padding: 12px;
		background: var(--color-bg);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	.lhead {
		display: flex;
		justify-content: space-between;
		gap: 8px;
	}
	ul {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		gap: 2px;
		padding-top: 8px;
		border-top: var(--border-width) solid var(--color-border);
		font: 400 14px/20px var(--font-sans);
	}
	p {
		margin: 0;
	}
</style>
