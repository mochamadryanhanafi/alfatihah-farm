<script lang="ts">
	import { navigating } from '$app/state';
	import { percent, weight } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import BlockMap from '#lib/kandang/BlockMap.svelte';
	import { nf, utilTone } from '#lib/kandang/helpers';
	import UtilBar from '#lib/kandang/UtilBar.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.pensSummary);
	const warnAt = $derived(s?.utilization_warning_pct ?? 95);
	const over = $derived(data.pens.filter((p) => p.utilization_pct >= warnAt));
	const near = $derived(data.pens.filter((p) => p.utilization_pct >= 75 && p.utilization_pct < warnAt));
	const blocksOf = (penId: string) => data.blocks.filter((b) => b.pen.id === penId);
</script>

<PageHeader title="Kandang" subtitle={data.pens.length ? `${data.pens.map((p) => p.name).join(', ')} — kapasitas dan populasi dihitung otomatis dari data ternak.` : 'Kapasitas dan populasi dihitung otomatis dari data ternak.'} />
<!-- TODO(design): aksi header "Kelola Master Kandang" tidak dibuat — master kandang/blok web-only dan belum ada endpoint di kontrak 03 §1. -->

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli kandang belum ada, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="k-page" class:loading aria-busy={loading}>
	{#if data.pensError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Data kandang tidak dapat dimuat" description={data.pensError}>
				<a class="k-retry" href="/barns">Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if data.pens.length === 0}
		<Card pad={false}>
			<!-- TODO(design): teks kosong halaman Data Kandang belum ada di DESIGN.md -->
			<EmptyState icon="warehouse" title="Belum ada kandang" description="Kandang dikelola lewat master kandang. Hubungi admin farm bila kandang belum terdaftar." />
		</Card>
	{:else}
		{#if s}
			<div class="k-grid4">
				<StatCard label="Kandang & Kapasitas" value="{nf(s.pen_count)} kandang" sub="Kapasitas {nf(s.capacity)} ekor · {nf(s.block_count)} blok" />
				<StatCard label="Populasi" value="{nf(s.population)} ekor" sub="dari kapasitas {nf(s.capacity)} ekor" />
				<StatCard
					label="Utilisasi"
					value={percent(s.utilization_pct)}
					sub="batas peringatan {s.utilization_warning_pct}%"
					tone={utilTone(s.utilization_pct) === 'success' ? 'neutral' : utilTone(s.utilization_pct)}
				/>
				<StatCard label="Blok Kosong" value={nf(s.empty_block_count)} sub="kapasitas {nf(s.empty_block_capacity)} ekor" href="/barns?view=empty#denah" />
			</div>
		{/if}

		{#if over.length > 0}
			<!-- TODO(design): teks banner peringatan utilisasi belum ada di DESIGN.md (hanya "amber/merah bila melewati batas") -->
			<p class="banner danger" role="alert">
				<Icon name="circle-alert" size={20} />
				<span><strong>Utilisasi melewati batas peringatan {warnAt}%:</strong> {over.map((p) => `${p.name} (${percent(p.utilization_pct)})`).join(', ')}.</span>
			</p>
		{:else if near.length > 0}
			<p class="banner k-banner warning" role="status">
				<Icon name="circle-alert" size={20} />
				<span><strong>Utilisasi mendekati batas peringatan {warnAt}%:</strong> {near.map((p) => `${p.name} (${percent(p.utilization_pct)})`).join(', ')}.</span>
			</p>
		{/if}

		<ul class="pens">
			{#each data.pens as p, i (p.id)}
				<li>
					<a class="pen" href="/barns/{p.id}">
						<span class="name"><strong>{p.name}</strong><span class="k-muted">{p.code}</span></span>
						<span class="pop"><b>{nf(p.population)}</b>/{nf(p.capacity)} ekor <span class="pct">{percent(p.utilization_pct)}</span></span>
						<UtilBar pct={p.utilization_pct} label="Utilisasi {p.name}" />
						<span class="mini">
							<span><span class="k-muted">Blok</span><b>{nf(p.block_count)}</b></span>
							<span><span class="k-muted">Rata² Bobot</span><b>{p.avg_weight_g === null ? '—' : weight(p.avg_weight_g)}</b></span>
							<span><span class="k-muted">Sakit</span><b>{nf(p.sick_count)}</b></span>
						</span>
					</a>
				</li>
			{/each}
		</ul>

		<section id="denah" aria-labelledby="denah-h">
			<div class="k-card-head">
				<h2 id="denah-h" class="k-sec" style="margin:0">Denah Blok</h2>
				<div class="tabs" role="group" aria-label="Tampilan denah">
					<a href="/barns#denah" class:on={data.view === 'all'} aria-current={data.view === 'all' ? 'true' : undefined}>Semua blok</a>
					<a href="/barns?view=empty#denah" class:on={data.view === 'empty'} aria-current={data.view === 'empty' ? 'true' : undefined}>Blok kosong ({s ? nf(s.empty_block_count) : 0})</a>
				</div>
			</div>
			{#if data.blocksError}
				<Card pad={false}>
					<EmptyState icon="circle-alert" title="Denah blok tidak dapat dimuat" description={data.blocksError}>
						<a class="k-retry" href="/barns{data.view === 'empty' ? '?view=empty' : ''}#denah">Coba lagi</a>
					</EmptyState>
				</Card>
			{:else}
				<div class="denah">
					{#each data.pens as p, i (p.id)}
						<Card>
							<div class="k-card-head">
								<h3>{p.name} <span class="k-muted">· {p.code}</span></h3>
								<!-- TODO(design): aksi "Cetak QR Blok" web-only (kontrak 03 §5.1.4: tidak ada endpoint) — tidak dirender. -->
							</div>
							<BlockMap blocks={blocksOf(p.id)} legend={i === 0} emptyText={data.view === 'empty' ? 'Tidak ada blok kosong di kandang ini.' : 'Kandang ini belum punya blok.'} />
						</Card>
					{/each}
				</div>
			{/if}
		</section>
	{/if}
</div>

<style>
	.pens {
		display: grid;
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
		grid-template-columns: minmax(0, 1fr);
	}
	.pen {
		display: grid;
		gap: 10px;
		padding: 16px;
		height: 100%;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		color: var(--color-text);
		text-decoration: none;
	}
	.pen:hover {
		border-color: var(--color-brand-600);
	}
	.name {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
	}
	.name strong {
		font: 600 16px/24px var(--font-sans);
	}
	.pop {
		font: 400 14px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.pop b {
		font: 700 24px/32px var(--font-sans);
	}
	.pct {
		margin-left: 8px;
		font-weight: 600;
	}
	.mini {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
		padding-top: 10px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.mini span {
		display: grid;
		gap: 2px;
		font: 400 12px/16px var(--font-sans);
	}
	.mini b {
		font: 600 14px/20px var(--font-sans);
	}
	.tabs {
		display: flex;
		gap: 4px;
		padding: 4px;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.tabs a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.denah {
		display: grid;
		gap: 12px;
	}
	@media (min-width: 640px) {
		.pens {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (min-width: 1000px) {
		.pens {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
