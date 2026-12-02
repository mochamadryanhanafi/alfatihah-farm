<script lang="ts">
	import { date, percent, weight } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import BlockMap from '#lib/kandang/BlockMap.svelte';
	import { nf, placeLabel, signedInt } from '#lib/kandang/helpers';
	import { label, TRANSFER_TYPE_LABEL } from '#lib/kandang/labels';
	import UtilBar from '#lib/kandang/UtilBar.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const p = $derived(data.pen);
</script>

<a class="k-back" href="/barns">← Kembali</a>
<PageHeader title={p.name} subtitle={p.farm_name ? `${p.code} · ${p.farm_name}` : p.code} />

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint kandang belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="k-page">
	<div class="k-grid4">
		<StatCard label="Populasi" value="{nf(p.population)} ekor" sub="dari kapasitas {nf(p.capacity)} ekor" />
		<StatCard label="Utilisasi" value={percent(p.utilization_pct)} sub="{nf(p.filled_block_count)} dari {nf(p.block_count)} blok terisi" />
		<StatCard label="Rata-rata Bobot" value={p.avg_weight_g === null ? '—' : weight(p.avg_weight_g)} sub="Total {weight(p.total_weight_g)}" />
		<StatCard label="Sakit / Dikarantina" value="{nf(p.sick_count)} / {nf(p.quarantined_count)}" tone={p.sick_count > 0 ? 'warning' : 'neutral'} sub="ekor" />
	</div>
	<UtilBar pct={p.utilization_pct} label="Utilisasi {p.name}" showText />

	<Card>
		<div class="k-card-head">
			<h2>Blok Kandang</h2>
			<!-- TODO(design): "Cetak QR" web-only (kontrak 03 §5.1.4) — tidak dirender. -->
		</div>
		{#if p.unassigned_count > 0}<p class="k-muted" style="margin:0 0 12px">{nf(p.unassigned_count)} ekor belum punya blok.</p>{/if}
		<BlockMap blocks={p.blocks} emptyText="Kandang ini belum punya blok." />
	</Card>

	<div class="k-split eq">
		<Card>
			<div class="k-card-head">
				<h3>Mutasi Terbaru</h3>
				<a href="/transfers?pen_id={p.id}">Lihat semua</a>
			</div>
			{#if data.transfers === null}
				<p class="k-muted">Tidak tersedia untuk akun Anda.</p>
			{:else if data.transfers.length === 0}
				<p class="k-muted">Belum ada mutasi untuk kandang ini.</p>
			{:else}
				<ul class="k-list">
					{#each data.transfers as t (t.id)}
						<li>
							<span><a href="/transfers/{t.id}">{t.number}</a> <Badge>{label(TRANSFER_TYPE_LABEL, t.type)}</Badge></span>
							<span class="sub">{placeLabel(t.source_pen, t.source_block)} → {placeLabel(t.dest_pen, t.dest_block)} · {nf(t.livestock_count)} ekor · {date(t.date)}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
		<Card>
			<div class="k-card-head">
				<h3>Serah Terima Shift Terbaru</h3>
				<a href="/handovers?pen_id={p.id}">Lihat semua</a>
			</div>
			{#if data.handovers === null}
				<p class="k-muted">Tidak tersedia untuk akun Anda.</p>
			{:else if data.handovers.length === 0}
				<p class="k-muted">Belum ada serah terima untuk kandang ini.</p>
			{:else}
				<ul class="k-list">
					{#each data.handovers as h (h.id)}
						<li>
							<span><a href="/handovers/{h.id}">{h.number}</a> {#if h.difference !== 0}<Badge tone="danger">Selisih {signedInt(h.difference)}</Badge>{:else}<Badge tone="success">Sesuai</Badge>{/if}</span>
							<span class="sub">{h.from_shift.name} → {h.to_shift.name} · {date(h.date)} {h.handover_time}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	</div>

	<Card>
		<div class="k-card-head">
			<h3>Lihat Juga</h3>
		</div>
		<!-- TODO(design): kartu "Ternak di Kandang" (tabel 10 kolom) dan "Pergerakan Terakhir" milik modul Ternak; di sini hanya tautan. -->
		<div class="k-pill-row">
			{#if data.canViewAnimals}<a class="k-link" href="/animals?pen_id={p.id}">Ternak di {p.name}</a>{/if}
			<a class="k-link" href="/transfers?pen_id={p.id}">Mutasi</a>
			<a class="k-link" href="/handovers?pen_id={p.id}">Serah Terima Shift</a>
		</div>
	</Card>
</div>
