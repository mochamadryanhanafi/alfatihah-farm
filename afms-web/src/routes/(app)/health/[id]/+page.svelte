<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { date as fmtDate, dateTime } from '#lib/format/index';
	import { HEALTH_STATUS_AFTER_LABEL, label, LIVESTOCK_STATUS_LABEL, locationText, medicineText, sexBreed } from '#lib/kesehatan/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const r = $derived(data.record);
	let busy = $state(false);
	const fail = $derived(form && 'fields' in form ? form : null);
	const done = $derived(form && 'success' in form && form.success ? form : null);
</script>

<PageHeader title="Detail Catatan Kesehatan" subtitle="{r.livestock.eartag} · {fmtDate(r.date)}">
	{#snippet actions()}
		<Button variant="secondary" href="/health">Kembali</Button>
		{#if r.allowed_actions?.includes('mark_recovered')}
			<form
				method="POST"
				action="?/recover"
				use:enhance={() => {
					busy = true;
					return async ({ update }) => {
						await update({ reset: false });
						busy = false;
						await invalidateAll();
					};
				}}
			>
				<Button type="submit" {busy}>Tandai Sembuh</Button>
			</form>
		{/if}
	{/snippet}
</PageHeader>

<FlashNotice messages={{ health: { text: 'Catatan kesehatan tersimpan.' } }} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint kesehatan belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if fail}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{fail.message}</span></p>
{/if}
{#if done}
	<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>{done.message}</span></p>
{/if}
{#if r.is_recovered}
	<p class="banner ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Sudah ditandai sembuh</strong>{#if r.recovered_at} · {dateTime(r.recovered_at)}{/if}{#if r.recovered_by} oleh {r.recovered_by.name}{/if}</span>
	</p>
{/if}

<div class="layout">
	<Card>
		<h2>Detail Catatan Kesehatan</h2>
		<dl>
			<div><dt>Tanggal</dt><dd>{fmtDate(r.date)}</dd></div>
			<div><dt>Jenis</dt><dd>{r.treatment_type.name}</dd></div>
			<div><dt>Penyakit/keluhan</dt><dd>{r.complaint ?? '—'}</dd></div>
			<div><dt>Tindakan</dt><dd>{r.action ?? '—'}</dd></div>
			<div><dt>Obat</dt><dd>{medicineText(r.medicine, r.dose)}</dd></div>
			<div><dt>Petugas</dt><dd>{r.officer.name}</dd></div>
			<div>
				<dt>Status setelah penanganan</dt>
				<dd><Badge tone={r.status_after === 'quarantine' ? 'warning' : 'success'}>{label(HEALTH_STATUS_AFTER_LABEL, r.status_after)}</Badge></dd>
			</div>
			{#if r.quarantine}<div><dt>Blok karantina</dt><dd>{locationText(r.quarantine.location)}</dd></div>{/if}
			<div><dt>Catatan</dt><dd>{r.result_notes ?? '—'}</dd></div>
		</dl>
		{#if r.recorded_by}
			<p class="trail">Dicatat oleh {r.recorded_by.name}{#if r.created_at} · {dateTime(r.created_at)}{/if}</p>
		{/if}
	</Card>

	<div class="side">
		<Card>
			<h2>Ternak</h2>
			<dl>
				<div><dt>Eartag</dt><dd><strong>{r.livestock.eartag}</strong></dd></div>
				<div><dt>Jenis ternak</dt><dd>{sexBreed(r.livestock.sex, r.livestock.breed_name)}</dd></div>
				<div><dt>Status</dt><dd>{label(LIVESTOCK_STATUS_LABEL, r.livestock.status)}</dd></div>
				<div><dt>Lokasi</dt><dd>{locationText(r.livestock.location)}</dd></div>
			</dl>
		</Card>
		<Card>
			<h2>Episode Karantina</h2>
			{#if r.quarantine}
				<p class="q">Lokasi karantina: <strong>{locationText(r.quarantine.location)}</strong></p>
				<a class="link" href="/quarantines/{r.quarantine.id}">Lihat episode karantina</a>
			{:else}
				<p class="q muted">Catatan ini tidak terkait episode karantina.</p>
			{/if}
		</Card>
	</div>
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.layout {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	.side {
		display: grid;
		gap: 12px;
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		gap: 10px;
		margin: 0;
	}
	dl div {
		display: grid;
		gap: 2px;
		grid-template-columns: minmax(120px, 1fr) 2fr;
		align-items: start;
	}
	dt {
		font: 500 13px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	.trail,
	.q {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.q {
		margin: 0 0 8px;
		color: var(--color-text);
		font-size: 14px;
	}
	.muted {
		color: var(--color-text-secondary);
	}
	.link {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		font: 600 14px/20px var(--font-sans);
	}
	@media (min-width: 900px) {
		.layout {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		}
	}
</style>
