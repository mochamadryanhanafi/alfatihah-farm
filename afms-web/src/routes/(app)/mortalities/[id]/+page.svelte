<script lang="ts">
	import { enhance } from '$app/forms';
	import { date, dateTime, rupiah, weight } from '#lib/format/index';
	import { MORTALITY_STATUS_LABEL, SEX_LABEL, label, locationText, mortalityStatusTone } from '#lib/ternak/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const m = $derived(data.mortality);
	const canApprove = $derived(Boolean(m.allowed_actions?.includes('approve')));
	// 💰 hanya bila server mengirim field; jangan pernah "Rp 0".
	const hasLoss = $derived(typeof m.loss_amount === 'number');
	const hasPrice = $derived(typeof m.price_per_kg_amount === 'number');

	let busy = $state(false);
	let photoFailed = $state(false);
</script>

<PageHeader title={m.number} subtitle="Detail kematian ternak">
	{#snippet actions()}
		<Badge tone={mortalityStatusTone(m.status)}>{label(MORTALITY_STATUS_LABEL, m.status)}</Badge>
		{#if canApprove}
			<form
				method="POST"
				action="?/approve"
				use:enhance={() => {
					busy = true; // kunci tombol selama proses (cegah ketukan ganda)
					return async ({ update }) => {
						await update();
						busy = false;
					};
				}}
			>
				<Button type="submit" {busy}>Setujui</Button>
			</form>
		{/if}
	{/snippet}
</PageHeader>

<!-- TODO(design): teks sukses Catat Kematian belum ada di kontrak/DESIGN.md -->
<FlashNotice messages={{ mortality: { text: 'Kematian ternak dicatat.' } }} />

<nav class="links" aria-label="Tautan terkait"><a href="/mortalities">&larr; Kematian</a></nav>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint Kematian belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if form?.message}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}
{#if form?.approved}
	<!-- TODO(design): teks sukses persetujuan belum ada di DESIGN.md -->
	<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>Laporan kematian disetujui.</span></p>
{/if}
{#if m.approved_by}
	<p class="banner ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Disetujui oleh {m.approved_by.name}{m.approved_at ? ` · ${dateTime(m.approved_at)}` : ''}</span>
	</p>
{/if}

<div class="cols">
	<Card>
		<h2 class="card-title">Rincian Kematian</h2>
		<dl>
			<dt>Eartag</dt>
			<dd>{#if data.canViewLivestock}<a href="/animals/{m.livestock.id}">{m.livestock.eartag}</a>{:else}{m.livestock.eartag}{/if}</dd>
			<dt>Kelamin · Ras</dt><dd>{label(SEX_LABEL, m.livestock.sex)} · {m.livestock.breed_name ?? '—'}</dd>
			<dt>Tanggal Kematian</dt><dd>{date(m.date)}</dd>
			<dt>Kandang · Blok</dt><dd>{locationText(m.livestock.location)}</dd>
			<dt>Bobot Saat Mati</dt><dd>{weight(m.death_weight_g)}</dd>
			{#if hasPrice}<dt>Harga per Kg</dt><dd>{rupiah(m.price_per_kg_amount as number)}</dd>{/if}
			{#if hasLoss}<dt>Estimasi Kerugian</dt><dd>{rupiah(m.loss_amount as number)}</dd>{/if}
			<dt>Penyebab</dt><dd>{m.cause}</dd>
			<dt>Petugas</dt><dd>{m.officer.name}</dd>
			{#if m.notes}<dt>Catatan</dt><dd>{m.notes}</dd>{/if}
			{#if data.canViewExit && m.exit_id}<dt>Ternak Keluar</dt><dd><a href="/exits/{m.exit_id}">Lihat catatan keluar</a></dd>{/if}
		</dl>
		{#if m.reported_by}
			<p class="trail">Dilaporkan oleh {m.reported_by.name}{m.created_at ? ` · ${dateTime(m.created_at)}` : ''}</p>
		{/if}
	</Card>

	<div class="side">
		<Card>
			<h2 class="card-title">Status</h2>
			<p class="status"><Badge tone={mortalityStatusTone(m.status)}>{label(MORTALITY_STATUS_LABEL, m.status)}</Badge></p>
			<p class="hint">
				{#if m.status === 'approved'}Laporan sudah disetujui.{:else if m.status === 'reported'}Menunggu persetujuan.{/if}
			</p>
		</Card>
		<Card>
			<h2 class="card-title">Foto Bukti</h2>
			{#if m.photo_url && !photoFailed}
				<img src={m.photo_url} alt="Foto bukti kematian {m.livestock.eartag}" loading="lazy" onerror={() => (photoFailed = true)} />
			{:else if m.photo_url}
				<p class="hint">Foto bukti tidak dapat dimuat. <a href={m.photo_url} target="_blank" rel="noopener noreferrer">Buka tautan foto</a></p>
			{:else}
				<p class="hint">Tidak ada foto bukti.</p>
			{/if}
		</Card>
	</div>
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
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.cols {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	@media (min-width: 1000px) {
		.cols {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		}
	}
	.side {
		display: grid;
		gap: 12px;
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
	.trail,
	.hint {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.status {
		margin: 0;
	}
	img {
		display: block;
		max-width: 100%;
		border-radius: var(--radius-control);
	}
</style>
