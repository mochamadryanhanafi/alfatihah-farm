<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { dateTime } from '#lib/format/index';
	import { backupWarning, driveLabel, fileSize, newSecret, statusLabel, type BackupItem } from '#lib/pengaturan/backup';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);
	let saving = $state(false);
	let editing = $state(false);
	let secret = $state('');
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

<Notices loadError={data.loadError ?? (b ? backupWarning(b, data.now) : null)} formError={form?.formError} success={form && 'driveSaved' in form ? 'Google Drive tersimpan. Tekan Backup Sekarang untuk mencobanya.' : null} />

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

		{#if b.enabled}
			<Card>
				<h2 class="flush">Google Drive</h2>
				{#if b.drive_source === 'server'}
					<p class="note">Sudah diatur di server (.env.prod), jadi tidak bisa diubah dari sini.</p>
				{:else if b.drive_source === 'app' && !editing}
					<div class="top">
						<p class="note">Sudah terpasang. Alamat dan kuncinya tidak ditampilkan lagi.</p>
						<Button variant="secondary" icon="pencil" onclick={() => (editing = true)}>Ganti Tujuan</Button>
					</div>
				{:else}
					<ol class="note">
						<li>Ubah akses umum folder Drive menjadi <strong>Dibatasi</strong>.</li>
						<li>Tekan <strong>Buat Kunci</strong>, lalu salin.</li>
						<li>Di script.google.com, tempel isi <code>deploy/drive-penerima.gs</code> dan simpan kunci tadi sebagai script property <code>SECRET</code>.</li>
						<li>Jalankan <code>cekFolder</code>, lalu Deploy sebagai Web app (Execute as: Me, akses: Anyone) dan salin alamatnya ke sini.</li>
					</ol>
					<form
						class="drive"
						method="POST"
						action="?/drive"
						novalidate
						autocomplete="off"
						use:enhance={submitWith(
							(v) => (saving = v),
							(r) => {
								if (r.type !== 'success') return;
								editing = false;
								secret = '';
							}
						)}
					>
						<div class="key">
							<PgField label="Kunci" name="secret" required value={secret} error={form?.errors?.secret} autocomplete="off" oninput={(e) => (secret = (e.target as HTMLInputElement).value)} />
							<Button variant="secondary" onclick={() => (secret = newSecret())}>Buat Kunci</Button>
						</div>
						<PgField label="Alamat web app" name="url" required placeholder="https://script.google.com/macros/s/…/exec" error={form?.errors?.url} autocomplete="off" />
						<PgField label="Password akun Anda" name="current_password" kind="password" required error={form?.errors?.current_password} autocomplete="current-password" hint="Diminta karena tujuan ini menerima seluruh database." />
						<div class="acts">
							<Button type="submit" busy={saving}>Simpan</Button>
							{#if editing}<Button variant="ghost" onclick={() => (editing = false)}>Batal</Button>{/if}
						</div>
					</form>
				{/if}
			</Card>
		{/if}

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
	h2.flush {
		padding: 0;
	}
	h2.flush + .top {
		margin-top: 4px;
	}
	ol {
		padding-left: 20px;
	}
	ol.note {
		margin: 12px 0 16px;
	}
	code {
		overflow-wrap: anywhere;
	}
	.drive {
		display: grid;
		gap: 16px;
		max-width: 640px;
	}
	.key {
		display: grid;
		gap: 8px;
		justify-items: start;
	}
	.key > :global(.field) {
		width: 100%;
	}
	.acts {
		display: flex;
		gap: 12px;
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
