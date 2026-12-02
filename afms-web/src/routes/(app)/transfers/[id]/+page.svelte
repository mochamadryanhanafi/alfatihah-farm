<script lang="ts">
	import { date, dateTime, weight } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { nf, placeLabel } from '#lib/kandang/helpers';
	import {
		HEALTH_LABEL,
		label,
		QUARANTINE_REASON_LABEL,
		quarantineEffectText,
		RESULT_LABEL,
		TRANSFER_REASON_LABEL,
		TRANSFER_STATUS_LABEL,
		TRANSFER_TYPE_LABEL
	} from '#lib/kandang/labels';
	import Stepper from '#lib/kandang/Stepper.svelte';
	import { transferStepIndex } from '#lib/kandang/transferforms';
	import Field from '#lib/kandang/ui/Field.svelte';
	import FormDialog from '#lib/kandang/ui/FormDialog.svelte';
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { tick } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const t = $derived(data.transfer);
	const canReceive = $derived(Boolean(t.allowed_actions?.includes('receive')));
	// BUG-API: GET detail berstatus `received` mengirim allowed_actions [] padahal kontrak 07 §6.16 menyebut `complete` (received + transfer.manage).
	// Sementara tombol juga tampil untuk status `received` bila izin transfer.manage ada; server tetap menegakkan.
	const canComplete = $derived(Boolean(t.allowed_actions?.includes('complete')) || (t.status === 'received' && data.canManage));
	const res = (name: string) => (form && form.action === name ? form : null);
	const rcv = $derived(res('receive'));
	const pending = $derived((t.items ?? []).filter((i) => i.result === 'in_transit'));
	const checked = $derived(new Set((rcv?.values?.livestock_ids ?? '').split(',').filter(Boolean)));
	let completeOpen = $state(false);
	let rbusy = $state(false);
	let rkey = $state(crypto.randomUUID());
	$effect(() => {
		if (form?.action === 'complete' && (form.banner || (form.errors && Object.keys(form.errors).length))) completeOpen = true;
	});
	const onReceive: SubmitFunction = () => {
		rbusy = true;
		return async ({ update }) => {
			await update({ reset: false });
			rbusy = false;
			rkey = crypto.randomUUID();
			await tick();
			document.querySelector<HTMLElement>('form.receive [aria-invalid="true"]')?.focus();
		};
	};

	// TODO(design): DESIGN §6.2 menyebut stepper Draft → Dikirim → Diterima → Selesai, tetapi kontrak hanya punya
	// status `recorded` (langsung selesai dari aplikasi) dan `sent` (mutasi lama). Pemetaan: recorded → semua selesai; sent → "Dikirim".
	const STEPS = ['Draft', 'Dikirim', 'Diterima', 'Selesai'];
	const current = $derived(transferStepIndex(t.status));

	const cols = [
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'block', label: 'Blok saat ini' },
		{ key: 'weight', label: 'Bobot', align: 'right' as const },
		{ key: 'health', label: 'Kondisi' },
		{ key: 'result', label: 'Hasil' }
	];
</script>

<a class="k-back" href="/transfers">← Kembali</a>
<PageHeader title={t.number} subtitle="{label(TRANSFER_TYPE_LABEL, t.type)} · {date(t.date)}">
	{#snippet actions()}
		<Badge tone={t.status === 'recorded' || t.status === 'completed' ? 'success' : 'warning'}>{label(TRANSFER_STATUS_LABEL, t.status)}</Badge>
		{#if canComplete}<Button onclick={() => (completeOpen = true)}>Selesaikan Mutasi</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint mutasi belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.saved}
	<!-- Teks toast dari kontrak 03 §5.2.3, disusun dari data server (bukan dari URL). -->
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>Mutasi {t.number} disimpan: {t.livestock_count} ekor dipindahkan ke {t.dest_pen.name}{t.dest_block ? ' / ' + t.dest_block.name : ''}.</span></p>
{/if}
{#if form?.ok}
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>{form.ok}</span></p>
{/if}
{#if t.status === 'sent'}
	<p class="banner k-banner warning" role="status">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks banner mutasi lama di web -->
		<span>Mutasi lama, status Dikirim.{#if canReceive} Konfirmasi penerimaan ternak di bawah; penerimaan sebagian diperbolehkan.{/if}{#if pending.length > 0} Sisa {pending.length} ekor belum diterima.{/if}</span>
	</p>
{:else if t.status === 'received'}
	<p class="banner k-banner warning" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Seluruh ternak sudah diterima.{#if canComplete} Selesaikan mutasi untuk menutupnya.{/if}</span>
	</p>
{/if}

<div class="k-page">
	<div class="k-grid3">
		<StatCard label="Jumlah Ternak" value="{nf(t.livestock_count)} ekor" />
		<StatCard label="Asal" value={placeLabel(t.source_pen, t.source_block)} />
		<StatCard label="Tujuan" value={placeLabel(t.dest_pen, t.dest_block)} />
	</div>

	<Card>
		<Stepper steps={STEPS} {current} />
	</Card>

	<div class="k-split third">
		<div class="k-page">
			<Card>
				<div class="k-card-head"><h2>Informasi Mutasi</h2></div>
				<dl class="k-dl">
					<div><dt>Nomor</dt><dd>{t.number}</dd></div>
					<div><dt>Tanggal</dt><dd>{date(t.date)}</dd></div>
					<div><dt>Jenis Mutasi</dt><dd>{label(TRANSFER_TYPE_LABEL, t.type)}</dd></div>
					<div>
						<dt>Alasan Mutasi</dt>
						<dd>
							{label(TRANSFER_REASON_LABEL, t.reason)}
							{#if t.reason === 'quarantine' && t.quarantine_reason}<Badge tone="warning">Karantina · {label(QUARANTINE_REASON_LABEL, t.quarantine_reason)}</Badge>{/if}
							{#if t.reason === 'other' && t.reason_note}<div class="k-muted">{t.reason_note}</div>{/if}
						</dd>
					</div>
					<div><dt>PIC</dt><dd>{t.pic.name}</dd></div>
					{#if t.notes}<div><dt>Catatan</dt><dd>{t.notes}</dd></div>{/if}
					{#if t.created_by && t.created_at}<div><dt>Dicatat</dt><dd>Dicatat oleh {t.created_by.name} · {dateTime(t.created_at)}</dd></div>{/if}
				</dl>
			</Card>

			{#if t.quarantine_effect !== 'none' || (t.quarantine_items && t.quarantine_items.length > 0)}
				<Card>
					<div class="k-card-head"><h2>Karantina</h2></div>
					<p style="margin:0 0 8px">{quarantineEffectText(t.quarantine_effect, t.quarantine_count)}</p>
					{#if t.quarantine_items && t.quarantine_items.length > 0}
						<ul class="k-list">
							{#each t.quarantine_items as q (q.livestock_id)}
								<li>
									<strong>{q.eartag}</strong>
									{#if q.quarantine_days !== undefined}<span class="sub">{q.quarantine_days} hari dikarantina</span>{/if}
								</li>
							{/each}
						</ul>
					{/if}
				</Card>
			{/if}
		</div>

		<div class="k-page">
		{#if canReceive && pending.length > 0}
			<Card>
				<div class="k-card-head"><h2>Konfirmasi Penerimaan</h2></div>
				<form class="receive" method="POST" action="?/receive" use:enhance={onReceive} oninput={() => (rkey = crypto.randomUUID())} novalidate>
					<input type="hidden" name="idem" value={rkey} />
					<input type="hidden" name="transfer_date" value={t.date} />
					{#if rcv?.banner}
						<p class="banner danger" role="alert">
							<Icon name="circle-alert" size={20} />
							<span>{rcv.banner}{#each rcv.extra ?? [] as m (m)}<br />{m}{/each}{#if rcv.reload}<br /><button type="button" class="link-btn" onclick={() => invalidateAll()}>Muat ulang data</button>{/if}</span>
						</p>
					{/if}
					<fieldset>
						<legend>Centang ternak yang diterima</legend>
						<ul class="checks">
							{#each pending as it (it.livestock_id)}
								<li><label><input type="checkbox" name="livestock_ids" value={it.livestock_id} checked={checked.has(it.livestock_id)} /> <span>{it.eartag}</span></label></li>
							{/each}
						</ul>
						{#if rcv?.errors?.livestock_ids}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {rcv.errors.livestock_ids}</p>{/if}
					</fieldset>
					<!-- TODO(design): tab Scan (kamera) belum dibuat; sementara Centang dan Tempel eartag. -->
					<Field label="Atau tempel eartag (pisahkan dengan spasi, koma, atau baris baru)" error={rcv?.errors?.eartags}>
						{#snippet children(a)}<textarea id={a.id} name="eartags" rows="2" aria-invalid={a.invalid} aria-describedby={a.describedby}>{rcv?.values?.eartags ?? ""}</textarea>{/snippet}
					</Field>
					<Field label="Tanggal terima (kosong = hari ini)" error={rcv?.errors?.received_date}>
						{#snippet children(a)}<input id={a.id} name="received_date" type="date" min={t.date} max={data.today} value={rcv?.values?.received_date ?? ""} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
					</Field>
					<Field label="Catatan (opsional)" error={rcv?.errors?.note}>
						{#snippet children(a)}<textarea id={a.id} name="note" rows="2" maxlength="255" aria-invalid={a.invalid} aria-describedby={a.describedby}>{rcv?.values?.note ?? ""}</textarea>{/snippet}
					</Field>
					<div><Button type="submit" busy={rbusy}>Konfirmasi Penerimaan</Button></div>
				</form>
			</Card>
		{/if}
		<Card pad={false}>
			<div class="k-pad k-card-head"><h2>Daftar Ternak</h2></div>
			{#if !t.items}
				<p class="k-table-note">Rincian ternak belum tersedia.</p>
			{:else if t.items.length === 0}
				<p class="k-table-note">Tidak ada ternak pada mutasi ini.</p>
			{:else}
				<DataTable columns={cols} rows={t.items} rowKey={(r) => r.livestock_id}>
					{#snippet cell(r, c)}
						{#if c.key === 'eartag'}<a href="/animals/{r.livestock_id}">{r.eartag}</a>
						{:else if c.key === 'block'}{r.current_block ? r.current_block.code : "—"}
						{:else if c.key === 'weight'}{r.weight_g === null ? '—' : weight(r.weight_g)}
						{:else if c.key === 'health'}<Badge tone={r.health_status === 'sick' ? 'danger' : 'success'}>{label(HEALTH_LABEL, r.health_status)}</Badge>
						{:else}<Badge tone={r.result === 'in_transit' ? 'warning' : 'neutral'}>{label(RESULT_LABEL, r.result)}</Badge>{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
		</div>
	</div>
</div>

<FormDialog bind:open={completeOpen} title="Selesaikan mutasi?" description="Mutasi yang sudah diterima seluruhnya akan ditutup." action="?/complete" submitLabel="Selesaikan" result={res('complete')}>
	<Field label="Catatan (opsional)" error={res('complete')?.errors?.note}>
		{#snippet children(a)}<textarea id={a.id} name="note" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{res('complete')?.values?.note ?? ""}</textarea>{/snippet}
	</Field>
</FormDialog>

<style>
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.receive {
		display: grid;
		gap: 12px;
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		padding: 0;
		margin-bottom: 8px;
		font: 500 13px/18px var(--font-sans);
	}
	.checks {
		display: grid;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.checks label {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 8px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.link-btn {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font: 600 14px/20px var(--font-sans);
		text-decoration: underline;
		cursor: pointer;
	}
</style>

