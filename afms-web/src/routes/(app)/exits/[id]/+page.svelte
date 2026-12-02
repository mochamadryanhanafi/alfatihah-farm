<script lang="ts">
	import { date, dateTime, weight } from '#lib/format/index';
	import { EXIT_CATEGORY_LABEL, EXIT_SOURCE_LABEL, exitCategoryTone, label, locationText } from '#lib/ternak/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();

	const e = $derived(data.exit);
	const manual = $derived(e.source.type === 'manual');
	const refHref = $derived(e.source.type === 'mortality' && e.source.can_open && e.source.id ? `/mortalities/${e.source.id}` : null);
</script>

<PageHeader title={e.number} subtitle="Detail ternak keluar">
	{#snippet actions()}
		<Badge tone={exitCategoryTone(e.category)}>{label(EXIT_CATEGORY_LABEL, e.category)}</Badge>
	{/snippet}
</PageHeader>

<FlashNotice messages={{ exit: { text: 'Ternak keluar berhasil dicatat.' } }} />

<nav class="links" aria-label="Tautan terkait"><a href="/exits">&larr; Ternak Keluar</a></nav>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint Ternak Keluar belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="narrow">
	<Card>
		<h2 class="card-title">Detail Ternak Keluar</h2>
		<dl>
			<dt>Eartag</dt>
			<dd>{#if data.canViewLivestock}<a href="/animals/{e.livestock.id}">{e.livestock.eartag}</a>{:else}{e.livestock.eartag}{/if}</dd>
			<dt>Kategori Keluar</dt><dd>{label(EXIT_CATEGORY_LABEL, e.category)}</dd>
			<dt>Tanggal Keluar</dt><dd>{date(e.date)}</dd>
			<dt>Kandang Asal</dt><dd>{locationText(e.origin_location)}</dd>
			<dt>Bobot saat Keluar</dt><dd>{e.exit_weight_g === null ? '—' : weight(e.exit_weight_g)}</dd>
			{#if typeof e.last_weight_g === 'number'}<dt>Bobot Terakhir</dt><dd>{weight(e.last_weight_g)}</dd>{/if}
			{#if e.customer}<dt>Customer</dt><dd>{e.customer.name}</dd>{:else if e.source.customer_name}<dt>Customer</dt><dd>{e.source.customer_name}</dd>{/if}
			{#if e.cause}<dt>Alasan</dt><dd>Mati: {e.cause}</dd>{/if}
			{#if e.destination}<dt>Tujuan</dt><dd>{e.destination}</dd>{/if}
			{#if !manual}
				<dt>Referensi Transaksi</dt>
				<dd>
					{label(EXIT_SOURCE_LABEL, e.source.type)}
					{#if e.source.number}· {#if refHref}<a href={refHref}>{e.source.number}</a>{:else}{e.source.number}{/if}{/if}
				</dd>
			{/if}
			{#if e.pic}<dt>{manual ? 'Dicatat oleh' : 'PIC'}</dt><dd>{e.pic.name}</dd>{/if}
			{#if e.notes}<dt>Catatan</dt><dd>{e.notes}</dd>{/if}
		</dl>
		{#if e.recorded_at}
			<p class="trail">{manual ? 'Dicatat' : 'Tercatat otomatis oleh modul sumber'} · {dateTime(e.recorded_at)}</p>
		{/if}
	</Card>
	<!-- TODO(design): kartu Foto Bukti dan tombol Setujui di DESIGN.md §5.6 tidak punya field/aksi di kontrak 02 §4.8 (Exit baca-saja, tanpa foto). -->
</div>

<style>
	.links {
		margin: -8px 0 12px;
		font: 500 14px/20px var(--font-sans);
	}
	.links a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
	}
	.banner {
		margin: 0 0 12px;
	}
	.narrow {
		display: grid;
		gap: 12px;
		max-width: 720px;
	}
	.card-title {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		gap: 8px 16px;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.trail {
		margin: 16px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>
