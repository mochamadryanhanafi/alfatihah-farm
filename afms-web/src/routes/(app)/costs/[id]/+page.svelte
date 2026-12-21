<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { untrack } from 'svelte';
	import { can } from '#lib/auth/can';
	import { date, dateTime, rupiah } from '#lib/format/index';
	import { EXPENSE_GROUP_LABEL, EXPENSE_SOURCE_LABEL, EXPENSE_STATUS_LABEL, expenseStatusTone, label, sourceTone } from '#lib/keuangan/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const e = $derived(data.expense);
	const canEdit = $derived(e.allowed_actions.includes('edit'));
	const canVoid = $derived(e.allowed_actions.includes('void'));
	// Biaya di periode CLOSED dikoreksi lewat Adjustment (07 §6.15: allowed_actions memuat `adjust`).
	const canAdjust = $derived(data.adjustable && can(data.permissions, 'period.adjust'));

	let dlg: HTMLDialogElement | undefined = $state();
	let busy = $state(false);
	let idem = $state(crypto.randomUUID());
	// Buka modal lagi bila server menolak (galat alasan/banner) agar pesan terlihat.
	$effect(() => {
		if (form && (form.error || form.banner)) untrack(() => dlg?.showModal());
	});

	const onVoid: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
		};
	};

	const alloc = $derived([
		['Kandang', e.allocation.pen?.name],
		['Ternak (eartag)', e.allocation.livestock?.eartag],
		['Mitra', e.allocation.partner?.name],
		['Produk', e.allocation.product?.name]
	] as [string, string | undefined][]);
</script>

<PageHeader title={e.number} subtitle={e.description ?? undefined}>
	{#snippet actions()}
		<Button variant="secondary" href="/costs">Kembali</Button>
		{#if canEdit}<Button href="/costs/{e.id}/edit">Ubah Biaya</Button>{/if}
		{#if canAdjust}<Button variant="secondary" href="/period-locks/adjustments/new?kind=expense_correction&source_id={e.id}&source_number={e.number}">Ajukan Koreksi</Button>{/if}
		{#if canVoid}<Button variant="danger" onclick={() => dlg?.showModal()}>Batalkan</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.flash === 'posted'}
	<p class="banner ok" role="status">Biaya {e.number} sebesar {rupiah(e.amount)} berhasil diposting.</p>
{:else if data.flash === 'updated'}
	<!-- TODO(design): teks sukses ubah biaya belum ada di dokumen -->
	<p class="banner ok" role="status">Biaya {e.number} berhasil diperbarui.</p>
{:else if data.flash === 'voided'}
	<!-- TODO(design): teks sukses void belum ada di dokumen -->
	<p class="banner ok" role="status">Biaya {e.number} berhasil dibatalkan.</p>
{/if}

<div class="badges">
	<Badge tone={expenseStatusTone(e.status)}>{label(EXPENSE_STATUS_LABEL, e.status)}</Badge>
	<Badge tone={sourceTone(e.source)}>{label(EXPENSE_SOURCE_LABEL, e.source)}</Badge>
</div>

{#if e.status === 'void'}
	<p class="banner danger" role="note">
		<Icon name="circle-alert" size={20} />
		<span>
			Biaya ini sudah dibatalkan{e.void_reason ? `: ${e.void_reason}` : '.'}
			{#if e.voided_at}<br />Dibatalkan {dateTime(e.voided_at)}.{/if}
			Nilainya tidak dihitung di total biaya.
		</span>
	</p>
{:else if e.source === 'system'}
	<p class="banner info" role="note">
		<Icon name="circle-alert" size={20} />
		<span>Biaya ini dibuat otomatis oleh sistem ({e.source_ref ?? '—'}) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.</span>
	</p>
{/if}

<div class="stats">
	<StatCard label="Nominal" value={rupiah(e.amount)} tone={e.status === 'void' ? 'danger' : 'neutral'} />
	<StatCard label="Tanggal" value={date(e.date)} />
	<StatCard label="Kategori" value={e.category.name} sub={label(EXPENSE_GROUP_LABEL, e.group)} />
	<StatCard label="Sumber" value={label(EXPENSE_SOURCE_LABEL, e.source)} sub={e.source_ref ?? undefined} />
</div>

<div class="cols">
	<Card>
		<h2 class="sec">Informasi</h2>
		<dl>
			<dt>Nomor</dt>
			<dd>{e.number}</dd>
			<dt>Tanggal</dt>
			<dd>{date(e.date)}</dd>
			<dt>Kategori</dt>
			<dd>{e.category.name}</dd>
			<dt>Kelompok</dt>
			<dd>{label(EXPENSE_GROUP_LABEL, e.group)}</dd>
			<dt>Supplier</dt>
			<dd>{e.supplier?.name ?? '—'}</dd>
			<dt>Keterangan</dt>
			<dd>{e.description ?? '—'}</dd>
			{#if e.created_by !== undefined}
				<dt>Dibuat oleh</dt>
				<dd>{e.created_by?.name ?? 'Sistem'}</dd>
			{/if}
			{#if e.created_at}
				<dt>Dibuat</dt>
				<dd>{dateTime(e.created_at)}</dd>
			{/if}
		</dl>
	</Card>
	<Card>
		<h2 class="sec">Alokasi Biaya</h2>
		<table>
			<tbody>
				{#each alloc as [k, val] (k)}
					<tr><th scope="row">{k}</th><td>{val ?? '—'}</td></tr>
				{/each}
			</tbody>
		</table>
	</Card>
</div>

{#if canVoid}
	<dialog bind:this={dlg} aria-labelledby="void-title" class="modal">
		<form method="POST" action="?/void" use:enhance={onVoid}>
			<h2 id="void-title">Batalkan Biaya {e.number}</h2>
			<p class="muted">Biaya manual yang dibatalkan keluar dari semua total dan tidak dapat dikembalikan. Nomor dokumen tetap tercatat.</p>
			<input type="hidden" name="version" value={e.version ?? ''} />
			<input type="hidden" name="idem" value={idem} />
			{#if form?.banner}
				<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.banner}</span></p>
			{/if}
			<label for="void-reason">Alasan</label>
			<textarea id="void-reason" name="reason" rows="3" oninput={() => (idem = crypto.randomUUID())} aria-invalid={form?.error ? 'true' : undefined} aria-describedby={form?.error ? 'void-reason-e' : undefined}>{form?.reason ?? ''}</textarea>
			{#if form?.error}<p class="err" id="void-reason-e" role="alert"><Icon name="circle-alert" size={16} /> {form.error}</p>{/if}
			<div class="actions">
				<Button type="submit" variant="danger" {busy}>Batalkan Biaya</Button>
				<Button variant="secondary" onclick={() => dlg?.close()}>Batal</Button>
			</div>
		</form>
	</dialog>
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
	.badges {
		display: flex;
		gap: 8px;
		margin-bottom: 12px;
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 12px;
	}
	@media (min-width: 960px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.cols {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 960px) {
		.cols {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
	.sec {
		margin: 0 0 12px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	dl {
		display: grid;
		grid-template-columns: max-content 1fr;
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
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	table th,
	table td {
		padding: 10px 0;
		border-bottom: var(--border-width) solid var(--color-border);
		text-align: left;
	}
	table th {
		width: 40%;
		font-weight: 500;
		color: var(--color-text-secondary);
	}
	.modal {
		width: min(480px, calc(100vw - 32px));
		padding: 20px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		color: var(--color-text);
	}
	.modal form {
		display: grid;
		gap: 8px;
	}
	.modal h2 {
		margin: 0;
		font: 600 18px/24px var(--font-sans);
	}
	.muted {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.modal label {
		font: 500 13px/18px var(--font-sans);
	}
	textarea {
		padding: 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.actions {
		display: flex;
		gap: 8px;
		margin-top: 8px;
	}
</style>
