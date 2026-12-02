<script lang="ts">
	import { date, dateTime } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { nf, placeLabel, signedInt } from '#lib/kandang/helpers';
	import { label, SUPPLY_STATUS_LABEL, supplyTone } from '#lib/kandang/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const h = $derived(data.handover);
	const dash = (v: string | null | undefined) => (v && v.trim() ? v : '-');
</script>

<a class="k-back" href="/handovers">← Kembali</a>
<PageHeader title={h.number} subtitle="{placeLabel(h.pen, h.block)}{h.block ? '' : ' · seluruh kandang'} · {date(h.date)} {h.handover_time}" />

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint serah terima belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}

{#if data.saved}
	<!-- Teks banner hasil dari kontrak 03 §5.3.2 (aturan 5), disusun dari data server (bukan dari URL). -->
	<p class="banner ok k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span>{h.number} tersimpan{h.difference === 0 ? '. Hitung fisik sesuai dengan sistem.' : ` dengan selisih ${signedInt(h.difference)} ekor terhadap sistem. Selisih dicatat untuk ditindaklanjuti.`}</span>
	</p>
{/if}

{#if h.difference !== 0}
	<!-- TODO(design): teks banner variance belum ada di DESIGN.md; kontrak hanya memberi nomor dokumen SELISIH -->
	<p class="banner k-banner warning" role="status">
		<Icon name="circle-alert" size={20} />
		<span>
			Hitung fisik berselisih {signedInt(h.difference)} ekor terhadap sistem.
			{#if h.variance}Selisih dicatat sebagai dokumen <strong>{h.variance.number}</strong>.{/if}
		</span>
	</p>
{/if}

<div class="k-page">
	<div class="k-grid3">
		<StatCard label="Jumlah Sistem" value="{nf(h.system_count)} ekor" sub="saat disimpan" />
		<StatCard label="Jumlah Fisik" value="{nf(h.physical_count)} ekor" />
		<StatCard label="Selisih" value={h.difference === 0 ? 'Sesuai (0)' : `${signedInt(h.difference)} ekor`} tone={h.difference < 0 ? 'danger' : h.difference > 0 ? 'warning' : 'success'} />
	</div>

	<Card>
		<div class="k-card-head"><h2>Detail Serah Terima</h2></div>
		<dl class="k-dl cols">
			<div><dt>Nomor</dt><dd>{h.number}</dd></div>
			<div><dt>Tanggal</dt><dd>{date(h.date)} · {h.handover_time}</dd></div>
			<div><dt>Shift</dt><dd>{h.from_shift.name} ({h.from_shift.start_time}–{h.from_shift.end_time}) → {h.to_shift.name} ({h.to_shift.start_time}–{h.to_shift.end_time})</dd></div>
			<div><dt>Kandang/Blok</dt><dd>{placeLabel(h.pen, h.block)}{h.block ? '' : ' (seluruh kandang)'}</dd></div>
			<div><dt>Menyerahkan</dt><dd>{h.giver.name}</dd></div>
			<div><dt>Menerima</dt><dd>{h.receiver.name}</dd></div>
			<div><dt>Sakit</dt><dd>{nf(h.sick_count)} ekor</dd></div>
			<div><dt>Karantina</dt><dd>{nf(h.quarantine_count)} ekor</dd></div>
			<div><dt>Mati</dt><dd>{nf(h.dead_count)} ekor</dd></div>
			<div><dt>Pakan</dt><dd><Badge tone={supplyTone(h.feed_status)}>{label(SUPPLY_STATUS_LABEL, h.feed_status)}</Badge></dd></div>
			<div><dt>Air</dt><dd><Badge tone={supplyTone(h.water_status)}>{label(SUPPLY_STATUS_LABEL, h.water_status)}</Badge></dd></div>
			<div><dt>Masalah</dt><dd>{dash(h.issue)}</dd></div>
			<div><dt>Tindak lanjut</dt><dd>{dash(h.follow_up)}</dd></div>
			<div><dt>Catatan</dt><dd>{dash(h.notes)}</dd></div>
			{#if h.created_at}<div><dt>Waktu input</dt><dd>{dateTime(h.created_at)}</dd></div>{/if}
		</dl>
	</Card>
</div>

<style>
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	@media (min-width: 720px) {
		.cols {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			column-gap: 24px;
		}
	}
</style>
