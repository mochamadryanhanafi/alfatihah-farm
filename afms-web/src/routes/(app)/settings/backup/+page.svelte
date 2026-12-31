<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { dateTime } from '#lib/format/index';
	import { backupWarning, driveLabel, fileSize, statusLabel, type BackupItem } from '#lib/pengaturan/backup';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);
	const b = $derived(data.backup);
	const latest = $derived(b?.items.find((i) => i.status === 'succeeded' || i.status === 'partial'));

	// Selama backup berjalan, halaman memuat ulang sendiri sampai selesai.
	$effect(() => {
		if (!b?.is_running) return;
		const t = setInterval(() => void invalidateAll(), 5000);
		return () => clearInterval(t);
	});

	const columns: Column[] = [
		{ key: 'time', label: 'Waktu' },
		{ key: 'by', label: 'Dijalankan' },
		{ key: 'status', label: 'Status' },
		{ key: 'db', label: 'Database', align: 'right' },
		{ key: 'photo', label: 'Foto', align: 'right' },
		{ key: 'local', label: 'Di Server' },
		{ key: 'drive', label: 'Google Drive' }
	];
</script>

<!-- TODO(design): halaman Backup tidak ada di DESIGN.md lama; susunan dan teks di sini usulan (DESIGN.md §12.11). -->
<PageHeader title="Backup" subtitle="Salinan database dan foto seluruh farm, disimpan di server dan Google Drive." />

<Notices loadError={data.loadError ?? (b ? backupWarning(b, data.now) : null)} formError={form?.formError} />

{#if !b}
	<EmptyState icon="circle-alert" title="Riwayat backup tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/backup">Coba lagi</Button>
	</EmptyState>
{:else}
	<div class="stack">
		<Card>
			<div class="top">
				<dl>
					<div><dt>Terakhir berhasil</dt><dd>{b.last_success_at ? dateTime(b.last_success_at) : 'Belum pernah'}</dd></div>
					<div><dt>Jadwal otomatis</dt><dd>{b.enabled ? `Setiap hari mulai ${b.schedule_time.replace(':', '.')} WIB` : 'Tidak aktif'}</dd></div>
					<div><dt>Google Drive</dt><dd>{b.drive_enabled ? 'Terpasang' : 'Belum dipasang'}</dd></div>
					<div><dt>Foto tersimpan</dt><dd>{latest?.photo_count != null ? `${latest.photo_count.toLocaleString('id-ID')} foto · ${fileSize(latest.photo_size)}` : '—'}</dd></div>
				</dl>
				{#if b.enabled}
					<form method="POST" action="?/run" use:enhance={submitWith((v) => (busy = v))}>
						<Button type="submit" icon="save" busy={busy || b.is_running}>{b.is_running ? 'Backup Berjalan…' : 'Backup Sekarang'}</Button>
					</form>
				{/if}
			</div>
			<p class="note">Database di server disimpan {b.keep_days} hari. Berkas di Google Drive tidak dihapus otomatis, dan setiap foto hanya dikirim sekali.</p>
		</Card>

		<Card pad={false}>
			<h2>Riwayat Backup</h2>
			{#if b.items.length === 0}
				<EmptyState icon="circle-alert" title="Belum ada backup." />
			{:else}
				<DataTable {columns} rows={b.items} rowKey={(i: BackupItem) => i.id}>
					{#snippet cell(i: BackupItem, c)}
						{#if c.key === 'time'}
							{dateTime(i.created_at)}
						{:else if c.key === 'by'}
							{i.trigger === 'scheduled' ? 'Otomatis' : (i.requested_by?.name ?? 'Manual')}
						{:else if c.key === 'status'}
							{@const s = statusLabel(i.status)}
							<div>
								<Badge tone={s.tone}>{s.text}</Badge>
								{#if i.message}<span class="msg">{i.message}</span>{/if}
							</div>
						{:else if c.key === 'db'}
							{fileSize(i.database_size)}
						{:else if c.key === 'photo'}
							{i.new_photo_count === null ? '—' : `${i.new_photo_count.toLocaleString('id-ID')} baru`}
						{:else if c.key === 'local'}
							{i.local_available ? 'Tersimpan' : '—'}
						{:else}
							{driveLabel(i.drive_status)}
						{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
	</div>
{/if}

<style>
	.stack {
		display: grid;
		gap: 20px;
		grid-template-columns: minmax(0, 1fr);
	}
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 16px 24px;
	}
	dl {
		display: flex;
		flex-wrap: wrap;
		gap: 16px 32px;
		margin: 0;
	}
	dt,
	.note,
	.msg {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 2px 0 0;
		font-weight: 600;
	}
	.note {
		margin: 16px 0 0;
	}
	.msg {
		display: block;
		max-width: 44ch;
		margin-top: 4px;
	}
	h2 {
		margin: 0;
		padding: 16px 16px 12px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
</style>
