<script lang="ts">
	import { date, dateTime, percent, weight } from '#lib/format/index';
	import { CARCASS_STATUS_LABEL, carcassLocationText, carcassStatusTone, lbl, locationText, SEX_LABEL } from '#lib/gudang/labels';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import '#lib/gudang/gudang.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import LabelDialog from '#lib/gudang/ui/LabelDialog.svelte';
	import type { LabelHistory } from '#lib/gudang/types';

	let { data } = $props();
	const c = $derived(data.carcass);
	const dash = '—';
	const histCols: Column[] = [
		{ key: 'at', label: 'Waktu', min: '140px' },
		{ key: 'by', label: 'Oleh' },
		{ key: 'copies', label: 'Salinan', align: 'right' },
		{ key: 'kind', label: 'Jenis' },
		{ key: 'reason', label: 'Alasan' }
	];
</script>

<svelte:head><title>{c.number} · Karkas · AFMS</title></svelte:head>

<a class="g-back" href="/carcasses">← Kembali</a>
<PageHeader title={c.number} subtitle="Eartag asal {c.eartag} · dipotong {date(c.slaughter_date)}">
	{#snippet actions()}
		<div class="g-actions">
			<Badge tone={carcassStatusTone(c.status)}>{lbl(CARCASS_STATUS_LABEL, c.status)}</Badge>
			{#if data.canLabel}<LabelDialog name="label" kind="carcass" ids={[c.id]} triggerLabel="Cetak Label" title="Cetak Label Karkas" />{/if}
		</div>
	{/snippet}
</PageHeader>
<!-- TODO(design): QR karkas pada kartu belum ada (label dicetak lewat PDF dari server). -->

{#if data.sample}<SampleBanner what="karkas" />{/if}

<div class="g-page">
	<div class="g-stats g-3">
		<StatCard label="Bobot Karkas" value={weight(c.carcass_weight_g)} />
		<StatCard label="Bobot Hidup" value={weight(c.live_weight_g)} />
		{#if c.yield_percent !== undefined}<StatCard label="Rendemen" value={percent(c.yield_percent)} />{/if}
	</div>

	<div class="g-split">
		<Card>
			<h2 class="g-card-title">Karkas</h2>
			<dl class="g-dl">
				<div><dt>No. Karkas</dt><dd>{c.number}</dd></div>
				<div><dt>Eartag Asal</dt><dd>{c.eartag}</dd></div>
				<div><dt>Tanggal Potong</dt><dd>{date(c.slaughter_date)}</dd></div>
				<div><dt>Status Stok</dt><dd>{lbl(CARCASS_STATUS_LABEL, c.status)}</dd></div>
				<div><dt>Lokasi Penyimpanan</dt><dd>{carcassLocationText(c)}</dd></div>
				{#if c.slaughter_batch}
					<div>
						<dt>Batch Potong</dt>
						<dd>{#if data.links.slaughter}<a href="/slaughter/{c.slaughter_batch.id}">{c.slaughter_batch.number}</a>{:else}{c.slaughter_batch.number}{/if}</dd>
					</div>
				{/if}
			</dl>
		</Card>

		<div class="g-page">
			{#if c.livestock}
				{@const l = c.livestock}
				<Card>
					<h2 class="g-card-title">Asal Ternak</h2>
					<dl class="g-dl">
						<div><dt>Eartag</dt><dd>{l.eartag}</dd></div>
						<div><dt>Jenis Kelamin</dt><dd>{lbl(SEX_LABEL, l.sex)}</dd></div>
						<div><dt>Ras</dt><dd>{l.breed_name}</dd></div>
						<div><dt>Supplier</dt><dd>{l.supplier_name ?? dash}</dd></div>
						<div><dt>Tanggal Masuk</dt><dd>{date(l.entry_date)}</dd></div>
						<div><dt>Kandang Terakhir</dt><dd>{l.last_pen_name} · {l.last_block_name}</dd></div>
						<div><dt>Bobot Masuk</dt><dd>{weight(l.entry_weight_g)}</dd></div>
					</dl>
				</Card>
			{/if}

			<Card>
				<h2 class="g-card-title">LOT yang Memuat Karkas Ini</h2>
				{#if c.storage}
					{@const st = c.storage}
					<dl class="g-dl">
						<div>
							<dt>No. LOT</dt>
							<dd>{#if data.links.inventory}<a href="/lots/{st.product_stock_id}">No. {st.product_stock_number}</a>{:else}No. {st.product_stock_number}{/if}</dd>
						</div>
						<div><dt>Produk</dt><dd>{st.product_name}</dd></div>
						<div><dt>Lokasi</dt><dd>{locationText(st.location)}</dd></div>
						<div><dt>Tanggal Terima</dt><dd>{date(st.received_on)}</dd></div>
						<div><dt>Berat</dt><dd>{weight(st.weight_g)}</dd></div>
					</dl>
				{:else}
					<p class="g-muted">Karkas ini belum diterima ke cold storage.</p>
				{/if}
			</Card>
		</div>
	</div>

	{#if data.canLabel}
		<Card pad={false}>
			<div class="g-card-head"><h2 class="g-card-title">Riwayat Cetak Label</h2></div>
			{#if data.historyError}
				<p class="g-note">Riwayat cetak label tidak dapat dimuat.</p>
			{:else if data.history.length === 0}
				<p class="g-note">Belum pernah dicetak.</p>
			{:else}
				<DataTable columns={histCols} rows={data.history} rowKey={(r: LabelHistory) => r.id}>
					{#snippet cell(r: LabelHistory, col: Column)}
						{#if col.key === 'at'}{dateTime(r.printed_at)}
						{:else if col.key === 'by'}{r.printed_by.name}
						{:else if col.key === 'copies'}{r.copies}
						{:else if col.key === 'kind'}{r.is_reprint ? 'Cetak ulang' : 'Cetak pertama'}
						{:else}{r.reason ?? dash}{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
	{/if}
</div>
