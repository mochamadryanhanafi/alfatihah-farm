<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { tick } from 'svelte';
	import { date as fmtDate } from '#lib/format/index';
	import FormField from '#lib/kesehatan/FormField.svelte';
	import KesehatanDialog from '#lib/kesehatan/KesehatanDialog.svelte';
	import {
		DESTINATION_LABEL,
		HEALTH_STATUS_AFTER_LABEL,
		label,
		LIVESTOCK_STATUS_LABEL,
		locationText,
		medicineText,
		QUARANTINE_STATUS_LABEL,
		sexBreed
	} from '#lib/kesehatan/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const q = $derived(data.q);
	const active = $derived(q.status === 'active');
	const tone = $derived(q.status === 'dead' ? 'danger' : q.status === 'cleared' ? 'success' : 'warning');
	const canEnd = $derived(q.allowed_actions?.includes('end') ?? false);

	// Asal: blok asal bila ada; bila null episode berasal dari Ternak Masuk.
	// TODO(design): label stat "Asal" dan "Hasil" belum didefinisikan di kontrak/DESIGN.md
	const origin = $derived(q.origin_location ? locationText(q.origin_location) : q.source === 'intake' ? 'Ternak Masuk' : '—');
	const result = $derived(q.status === 'dead' ? 'Mati' : q.status === 'cleared' ? (q.is_health_cleared ? 'Sehat (clearance)' : 'Selesai (belum clearance)') : '—');

	let open = $state(false);
	let busy = $state(false);
	let destPen = $state('');
	let ev = $state({ end_date: '', is_health_cleared: '', destination: '', notes: '' });
	const fe = $derived(form && 'fields' in form ? form : null);
	const endErr = $derived(fe?.form === 'end' ? fe : null);
	const ef = $derived<Record<string, string>>(endErr?.fields ?? {});
	const done = $derived(form && 'success' in form && form.success ? form : null);

	function openEnd() {
		ev = { end_date: '', is_health_cleared: '', destination: '', notes: '' };
		destPen = '';
		open = true;
	}
	$effect(() => {
		if (!form) return;
		if ('success' in form && form.success) open = false;
		else if ('fields' in form && form.form === 'end') {
			open = true;
			tick().then(() => document.querySelector<HTMLElement>('dialog[open] [aria-invalid="true"]')?.focus());
		}
	});

	const columns: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'complaint', label: 'Penyakit/keluhan' },
		{ key: 'action', label: 'Tindakan' },
		{ key: 'medicine', label: 'Obat' },
		{ key: 'officer', label: 'Petugas' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
</script>

<PageHeader title="Karantina {q.livestock.eartag}" subtitle="{sexBreed(q.livestock.sex, q.livestock.breed_name)} · mulai {fmtDate(q.start_date)}">
	{#snippet actions()}
		{#if active}<Badge tone="warning">Hari ke-{q.duration_days}</Badge>{:else}<Badge {tone}>{label(QUARANTINE_STATUS_LABEL, q.status)}</Badge>{/if}
		<Button variant="secondary" href="/quarantines">Kembali</Button>
		{#if canEnd}<Button onclick={openEnd}>Akhiri Karantina</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint karantina belum tersedia di API, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if done}
	<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>{done.message}</span></p>
{/if}

<div class="stats">
	<StatCard label={active ? 'Hari ke' : 'Total Hari'} value={String(q.duration_days)} tone={active ? 'warning' : 'neutral'} />
	<StatCard label="Blok Karantina" value={locationText(q.quarantine_location)} />
	<StatCard label="Asal" value={origin} />
	<StatCard label="Hasil" value={result} tone={q.status === 'dead' ? 'danger' : q.status === 'cleared' ? 'success' : 'neutral'} />
</div>

<div class="layout">
	<Card>
		<h2>Detail Karantina</h2>
		<dl>
			<div><dt>Eartag</dt><dd><strong>{q.livestock.eartag}</strong></dd></div>
			<div><dt>Jenis ternak</dt><dd>{sexBreed(q.livestock.sex, q.livestock.breed_name)}</dd></div>
			<div><dt>Status ternak</dt><dd>{label(LIVESTOCK_STATUS_LABEL, q.livestock.status)}</dd></div>
			<div><dt>Kondisi</dt><dd>{q.complaint ?? '—'}</dd></div>
			<div><dt>Tanggal mulai</dt><dd>{fmtDate(q.start_date)}</dd></div>
			<div><dt>Tanggal selesai</dt><dd>{q.end_date ? fmtDate(q.end_date) : '—'}</dd></div>
			<div><dt>Petugas</dt><dd>{q.officer?.name ?? '—'}</dd></div>
			{#if !active}
				<div><dt>Setelah karantina</dt><dd>{label(DESTINATION_LABEL, q.destination)}</dd></div>
				{#if q.end_transfer}<div><dt>Mutasi otomatis</dt><dd>{q.end_transfer.number}</dd></div>{/if}
				<div><dt>Catatan akhir</dt><dd>{q.end_notes ?? '—'}</dd></div>
			{/if}
		</dl>
	</Card>

	<Card pad={false}>
		<div class="card-head"><h2>Catatan Kesehatan Selama Karantina</h2></div>
		{#if !q.health_records || q.health_records.length === 0}
			<EmptyState icon="stethoscope" title="Belum ada catatan kesehatan" description="Penanganan selama karantina akan tampil di sini." />
		{:else}
			<DataTable {columns} rows={q.health_records} rowKey={(r) => r.id}>
				{#snippet cell(r, col)}
					{#if col.key === 'date'}{fmtDate(r.date)}
					{:else if col.key === 'type'}{r.treatment_type.name}
					{:else if col.key === 'complaint'}{r.complaint ?? '—'}
					{:else if col.key === 'action'}{r.action ?? '—'}
					{:else if col.key === 'medicine'}{medicineText(r.medicine, r.dose)}
					{:else if col.key === 'officer'}{r.officer?.name ?? '—'}
					{:else if col.key === 'status'}
						{#if r.status_after}<Badge tone={r.status_after === 'quarantine' ? 'warning' : 'success'}>{label(HEALTH_STATUS_AFTER_LABEL, r.status_after)}</Badge>{:else}—{/if}
					{:else if col.key === 'act'}<a class="link" href="/health/{r.id}">Detail</a>
					{/if}
				{/snippet}
			</DataTable>
		{/if}
	</Card>
</div>

{#if canEnd}
<KesehatanDialog bind:open title="Akhiri Karantina">
	<form
		method="POST"
		action="?/end"
		class="form"
		novalidate
		use:enhance={() => {
			busy = true;
			return async ({ update }) => {
				await update({ reset: false });
				busy = false;
				await invalidateAll();
			};
		}}
	>
		<p class="ctx"><strong>{q.livestock.eartag}</strong> · mulai {fmtDate(q.start_date)} · hari ke-{q.duration_days} · {locationText(q.quarantine_location)}</p>
		{#if endErr?.message}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{endErr.message}</span></p>
		{/if}
		<FormField label="Tanggal Selesai" error={ef.end_date} hint="Kosongkan untuk memakai hari ini.">
			{#snippet children(f)}
				<input class="kf-in" type="date" name="end_date" id={f.id} min={q.start_date} max={data.today} bind:value={ev.end_date} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby} />
			{/snippet}
		</FormField>
		<FormField label="Health Clearance" error={ef.is_health_cleared}>
			{#snippet children(f)}
				<select class="kf-in" name="is_health_cleared" id={f.id} bind:value={ev.is_health_cleared} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby}>
					<option value="">Pilih…</option>
					<option value="true">Ya, sudah sehat</option>
					<option value="false">Belum</option>
				</select>
			{/snippet}
		</FormField>
		<FormField label="Setelah karantina" error={ef.destination}>
			{#snippet children(f)}
				<select class="kf-in" name="destination" id={f.id} bind:value={ev.destination} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby}>
					<option value="">Pilih…</option>
					{#if q.origin_location}<option value="origin_block">{DESTINATION_LABEL.origin_block}</option>{/if}
					<option value="other_pen">{DESTINATION_LABEL.other_pen}</option>
					<option value="stay">{DESTINATION_LABEL.stay}</option>
				</select>
			{/snippet}
		</FormField>
		{#if ev.destination === 'other_pen'}
			<FormField label="Kandang Tujuan" error={ef.destination_pen_id}>
				{#snippet children(f)}
					<LookupPicker id={f.id} name="destination_pen_id" lookup="pens" placeholder="Cari kandang" describedby={f.describedby} invalid={f.invalid ? 'true' : undefined} onselect={(o) => { destPen = o?.id ?? ''; }} />
				{/snippet}
			</FormField>
			<FormField label="Blok Tujuan" error={ef.destination_block_id} hint="Bukan blok karantina.">
				{#snippet children(f)}
					{#key destPen}
						{#if destPen}
							<LookupPicker id={f.id} name="destination_block_id" lookup="blocks" params={{ pen_id: destPen, with_occupancy: 'true' }} filter={(o) => o.meta?.is_quarantine !== true} placeholder="Cari blok" describedby={f.describedby} invalid={f.invalid ? 'true' : undefined} />
						{:else}
							<input class="kf-in" type="text" disabled placeholder="Pilih kandang dulu" />
						{/if}
					{/key}
				{/snippet}
			</FormField>
		{/if}
		<FormField label="Catatan" error={ef.notes}>
			{#snippet children(f)}
				<textarea class="kf-in" name="notes" id={f.id} maxlength="255" bind:value={ev.notes} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby}></textarea>
			{/snippet}
		</FormField>
		<div class="btns">
			<Button type="submit" {busy}>Simpan</Button>
			<Button variant="secondary" onclick={() => (open = false)}>Batal</Button>
		</div>
	</form>
</KesehatanDialog>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 12px;
	}
	.layout {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	h2 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.card-head {
		padding: 16px 16px 0;
	}
	.card-head h2 {
		margin: 0 0 12px;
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
	.link {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		font: 600 14px/20px var(--font-sans);
	}
	.form {
		display: grid;
		gap: 16px;
	}
	.ctx {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.btns {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	@media (min-width: 900px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.layout {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
</style>
