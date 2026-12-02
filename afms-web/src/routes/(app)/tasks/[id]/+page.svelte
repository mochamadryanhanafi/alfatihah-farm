<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { date, dateTime } from '#lib/format/index';
	import type { FormResult } from '#lib/tim/forms';
	import FileField from '#lib/impor/FileField.svelte';
	import { label, TASK_EVENT_LABEL, TASK_ROLE_LABEL, TASK_SOURCE_LABEL, SHIFT_LABEL } from '#lib/tim/labels';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimDialog from '#lib/tim/TimDialog.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimTaskStatus from '#lib/tim/TimTaskStatus.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form: rawForm } = $props();
	const form = $derived(rawForm as FormResult | null | undefined);
	const t = $derived(data.task);
	const can = (a: string) => Boolean(t?.allowed_actions?.includes(a));
	let busy = $state<string | null>(null);
	let dlg = $state<Record<string, boolean>>({ verify: false, reject: false, cancel: false, reopen: false });

	const submit = (key: string) => () => {
		busy = key;
		return async ({ result, update }: { result: { type: string }; update: () => Promise<void> }) => {
			await update();
			busy = null;
			// Sukses → tutup dialog; galat → dialog tetap terbuka agar pesan terbaca.
			if (result.type === 'success') dlg = { verify: false, reject: false, cancel: false, reopen: false };
		};
	};
	const err = (action: string, field: string) => (form && !form.ok && form.action === action ? form.errors?.[field] : undefined);
	// Galat server pada aksi dialog → buka kembali dialognya (mis. halaman dimuat ulang tanpa JS).
	$effect(() => {
		if (form && !form.ok && form.action && form.action in dlg) dlg[form.action] = true;
	});
</script>

{#if data.loadError || !t}
	<PageHeader title="Detail Tugas" />
	<TimLoadError title="Tugas tidak dapat dimuat" message={data.loadError ?? 'Data tidak ditemukan.'} href={page.url.pathname} />
{:else}
	<PageHeader title={t.title} subtitle={t.number}>
		{#snippet actions()}
			<TimTaskStatus status={t.status} />
			{#if can('edit')}<Button variant="secondary" href="/tasks/{t.id}/edit">Ubah Tugas</Button>{/if}
			<Button variant="ghost" href="/tasks">Kembali ke daftar</Button>
		{/snippet}
	</PageHeader>

	{#if data.sample}<TimSampleBanner what="Endpoint Tugas" />{/if}

	{#if page.url.searchParams.get('dibuat') === '1'}
		<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Tugas berhasil dibuat.</span></p>
	{:else if page.url.searchParams.get('diubah') === '1'}
		<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Tugas berhasil diubah.</span></p>
	{/if}
	<TimBanner result={form} />
	{#if t.rejection}
		<p class="banner danger" role="status">
			<Icon name="circle-alert" size={20} />
			<span><strong>Perlu perbaikan.</strong> {t.rejection.note} — {t.rejection.by_name}, {dateTime(t.rejection.at)}</span>
		</p>
	{/if}

	<div class="grid3">
		<StatCard label="Tanggal Tugas" value={date(t.date)} />
		<StatCard label="PIC" value={t.pic.name} />
		<StatCard label="Ketepatan Waktu" value={t.is_on_time === null ? '—' : t.is_on_time ? 'Tepat waktu' : 'Terlambat'} tone={t.is_on_time === false ? 'danger' : t.is_on_time ? 'success' : 'neutral'} />
	</div>

	{#if can('start') || can('complete') || can('verify') || can('reject') || can('cancel') || can('reopen')}
		<Card>
			<h3>Aksi</h3>
			<div class="actbar">
				{#if can('start')}
					<form method="POST" action="?/start" use:enhance={submit('start')}>
						<input type="hidden" name="id" value={t.id} />
						<Button type="submit" busy={busy === 'start'} disabled={busy !== null}>Mulai Kerjakan</Button>
					</form>
				{/if}
				{#if can('verify')}<Button onclick={() => (dlg.verify = true)}>Verifikasi</Button>{/if}
				{#if can('reject')}<Button variant="secondary" onclick={() => (dlg.reject = true)}>Tolak — Perlu Perbaikan</Button>{/if}
				{#if can('reopen')}<Button variant="secondary" onclick={() => (dlg.reopen = true)}>Buka Lagi</Button>{/if}
				{#if can('cancel')}<Button variant="danger" onclick={() => (dlg.cancel = true)}>Batalkan Tugas</Button>{/if}
			</div>

			{#if can('complete')}
				<form class="note" method="POST" action="?/complete" enctype="multipart/form-data" use:enhance={submit('complete')}>
					<input type="hidden" name="id" value={t.id} />
					<TimField label="Tandai Selesai — catatan" optional error={err('complete', 'note')}>
						{#snippet children(a)}<textarea id={a.id} name="note" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}></textarea>{/snippet}
					</TimField>
					<!-- TODO(design): label & petunjuk "Foto bukti" belum ada di DESIGN.md §7.2 (kartu Tandai Selesai: foto bukti, catatan). -->
					<FileField label="Foto bukti" name="photo" accept="image/jpeg,image/png,image/webp" hint="JPG, PNG, atau WebP, maksimal 5 MB." error={err('complete', 'photo_upload_id')} />
					<Button type="submit" busy={busy === 'complete'} disabled={busy !== null}>Selesai</Button>
				</form>
			{/if}
		</Card>

		{#if can('verify')}
			<TimDialog bind:open={dlg.verify} title="Verifikasi Tugas" description="Tugas yang diverifikasi dianggap selesai dan benar.">
				<form method="POST" action="?/verify" use:enhance={submit('verify')} class="dform">
					<input type="hidden" name="id" value={t.id} />
					<TimBanner result={form} action="verify" />
					<TimField label="Catatan" optional error={err('verify', 'note')}>
						{#snippet children(a)}<textarea id={a.id} name="note" rows="3" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}></textarea>{/snippet}
					</TimField>
					<Button type="submit" busy={busy === 'verify'} disabled={busy !== null}>Verifikasi</Button>
				</form>
			</TimDialog>
		{/if}
		{#if can('reject')}
			<TimDialog bind:open={dlg.reject} title="Tolak — Perlu Perbaikan" description="Tugas dikembalikan ke petugas untuk diselesaikan ulang.">
				<form method="POST" action="?/reject" use:enhance={submit('reject')} class="dform">
					<input type="hidden" name="id" value={t.id} />
					<TimBanner result={form} action="reject" />
					<TimField label="Catatan perbaikan" error={err('reject', 'note')}>
						{#snippet children(a)}<textarea id={a.id} name="note" rows="3" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}></textarea>{/snippet}
					</TimField>
					<Button type="submit" variant="danger" busy={busy === 'reject'} disabled={busy !== null}>Tolak</Button>
				</form>
			</TimDialog>
		{/if}
		{#if can('reopen')}
			<TimDialog bind:open={dlg.reopen} title="Buka Lagi" description="Status tugas kembali menjadi belum dikerjakan; riwayat lama tetap tersimpan.">
				<form method="POST" action="?/reopen" use:enhance={submit('reopen')} class="dform">
					<input type="hidden" name="id" value={t.id} />
					<TimBanner result={form} action="reopen" />
					<Button type="submit" busy={busy === 'reopen'} disabled={busy !== null}>Buka Lagi</Button>
				</form>
			</TimDialog>
		{/if}
		{#if can('cancel')}
			<TimDialog bind:open={dlg.cancel} title="Batalkan Tugas" description="Tugas yang dibatalkan tidak lagi dihitung dalam ringkasan dan performa.">
				<form method="POST" action="?/cancel" use:enhance={submit('cancel')} class="dform">
					<input type="hidden" name="id" value={t.id} />
					<TimBanner result={form} action="cancel" />
					<TimField label="Alasan" error={err('cancel', 'reason')}>
						{#snippet children(a)}<textarea id={a.id} name="reason" rows="3" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}></textarea>{/snippet}
					</TimField>
					<Button type="submit" variant="danger" busy={busy === 'cancel'} disabled={busy !== null}>Batalkan Tugas</Button>
				</form>
			</TimDialog>
		{/if}
	{/if}

	<div class="two">
		<div class="stack">
			{#if t.completion_note || t.proof_photo_url || t.verification}
				<Card>
					<h3>Penyelesaian</h3>
					<dl>
						{#if t.completed_at}<dt>Selesai pada</dt><dd>{dateTime(t.completed_at)}</dd>{/if}
						{#if t.completion_note}<dt>Catatan</dt><dd>{t.completion_note}</dd>{/if}
						{#if t.proof_photo_url}<dt>Foto bukti</dt><dd><a href={t.proof_photo_url} target="_blank" rel="noopener noreferrer">Buka foto bukti</a></dd>{/if}
						{#if t.verification}
							<dt>Diverifikasi</dt>
							<dd>{t.verification.by_name}, {dateTime(t.verification.at)}{t.verification.note ? ` — ${t.verification.note}` : ''}</dd>
						{/if}
					</dl>
				</Card>
			{/if}
			<Card>
				<h3>Detail Tugas</h3>
				<dl>
					<dt>Kategori</dt><dd>{t.category?.name ?? '—'}</dd>
					<dt>Kandang</dt><dd>{t.pen?.name ?? '—'}</dd>
					<dt>Blok</dt><dd>{t.block ? t.block.name : t.pen ? 'Semua blok' : '—'}</dd>
					{#if t.source}<dt>Sumber pekerjaan</dt><dd>{label(TASK_SOURCE_LABEL, t.source)}{t.template ? ` — ${t.template.name}` : ''}</dd>{/if}
					{#if t.description}<dt>Catatan pembuat</dt><dd>{t.description}</dd>{/if}
					{#if t.created_by}<dt>Dibuat oleh</dt><dd>{t.created_by.name}</dd>{/if}
					<dt>Mulai</dt><dd>{t.started_at ? dateTime(t.started_at) : '—'}</dd>
					{#if t.cancellation}<dt>Dibatalkan</dt><dd>{t.cancellation.by_name}, {dateTime(t.cancellation.at)} — {t.cancellation.reason}</dd>{/if}
				</dl>
			</Card>
		</div>
		<div class="stack">
			<Card>
				<h3>Petugas</h3>
				{#if t.assignees && t.assignees.length > 0}
					<ul class="plain">
						{#each t.assignees as a (a.employee_id)}
							<li><a href="/employees/{a.employee_id}">{a.name}</a> <span class="sub">{label(TASK_ROLE_LABEL, a.role)}{a.shift ? ` · Shift ${label(SHIFT_LABEL, a.shift)}` : ''}</span></li>
						{/each}
					</ul>
				{:else}
					<p class="sub">PIC: {t.pic.name}</p>
				{/if}
			</Card>
			<Card>
				<h3>Riwayat Status</h3>
				{#if t.history && t.history.length > 0}
					<ol class="timeline">
						{#each t.history as h (h.at + h.event)}
							<li>
								<strong>{label(TASK_EVENT_LABEL, h.event)}</strong>
								<span class="sub">{dateTime(h.at)}{h.actor_name ? ` · ${h.actor_name}` : ''}</span>
								{#if h.note}<span class="note-text">{h.note}</span>{/if}
							</li>
						{/each}
					</ol>
				{:else}
					<p class="sub">Belum ada riwayat.</p>
				{/if}
			</Card>
		</div>
	</div>
{/if}

<style>
	.grid3 {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.two {
		display: grid;
		grid-template-columns: 2fr 1fr;
		gap: 16px;
		margin-top: 16px;
	}
	.stack {
		display: grid;
		gap: 16px;
		align-content: start;
	}
	h3 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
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
	}
	.actbar {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.note {
		display: grid;
		gap: 6px;
		margin-top: 16px;
		padding-top: 16px;
		border-top: var(--border-width) solid var(--color-border);
		justify-items: start;
	}
	.dform {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	.dform :global(.f) {
		width: 100%;
	}
	.plain {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 8px;
	}
	.sub {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.timeline {
		margin: 0;
		padding: 0 0 0 18px;
		display: grid;
		gap: 12px;
	}
	.timeline li {
		display: grid;
		gap: 2px;
	}
	.note-text {
		font: 400 14px/20px var(--font-sans);
	}
	@media (max-width: 720px) {
		.grid3,
		.two {
			grid-template-columns: 1fr;
		}
	}
</style>
