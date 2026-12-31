<script lang="ts">
	import { enhance } from '$app/forms';
	import { dateTime } from '#lib/format/index';
	import { emailStatus, emailWarning, PORTS } from '#lib/pengaturan/email';
	import { submitWith } from '#lib/pengaturan/enhance';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state<'sender' | 'policy' | 'test' | null>(null);
	let editing = $state(false);
	const e = $derived(data.email);
	const open = $derived(editing || !e?.configured);
	let host = $state('');
	let port = $state('465');

	const lock = (k: 'sender' | 'policy' | 'test') => (v: boolean) => (busy = v ? k : null);
	const edit = () => {
		host = e?.host ?? '';
		port = String(e?.port ?? 465);
		editing = true;
	};
	const success = $derived(
		form?.done
			? { sender: 'Pengaturan tersimpan. Kirim email percobaan untuk mengaktifkannya.', policy: 'Keamanan akun disimpan.', test: 'Email percobaan diterima server email. Periksa kotak masuk, termasuk folder spam.' }[form.done]
			: null
	);
</script>

<!-- TODO(design): halaman Email tidak ada di DESIGN.md lama; susunan dan teks di sini usulan (DESIGN.md §12.12). -->
<PageHeader title="Email" subtitle="Alamat pengirim undangan, kode verifikasi, dan pemberitahuan untuk semua farm." />

<Notices loadError={data.loadError ?? (e && !form ? emailWarning(e) : null)} formError={form?.formError} {success} />

{#if !e}
	<EmptyState icon="circle-alert" title="Pengaturan email tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/email">Coba lagi</Button>
	</EmptyState>
{:else}
	{@const status = emailStatus(e)}
	<div class="stack">
		<Card>
			<div class="top">
				<h2>Pengirim</h2>
				<Badge tone={status.tone}>{status.text}</Badge>
			</div>
			{#if !open}
				<dl>
					<div><dt>Dikirim dari</dt><dd>{e.sender_name} · {e.sender_email}</dd></div>
					<div><dt>Server</dt><dd>{e.host} : {e.port}</dd></div>
					<div><dt>Username</dt><dd>{e.username}</dd></div>
					<div><dt>Terakhir terkirim</dt><dd>{e.last_sent_at ? dateTime(e.last_sent_at) : 'Belum pernah'}</dd></div>
				</dl>
				<div class="acts">
					<Button variant="secondary" icon="pencil" onclick={edit}>Ubah Pengirim</Button>
				</div>
			{:else}
				<form method="POST" action="?/sender" novalidate autocomplete="off" use:enhance={submitWith(lock('sender'), (r) => r.type === 'success' && (editing = false))}>
					<div class="gmail">
						<Button variant="secondary" onclick={() => ((host = 'smtp.gmail.com'), (port = '465'))}>Pakai Gmail</Button>
						<p class="note">Gmail memerlukan App Password (16 huruf), bukan password akun biasa. Buat di Akun Google → Keamanan setelah Verifikasi 2 Langkah aktif.</p>
					</div>
					<div class="grid">
						<PgField label="Server email" name="host" required value={host} placeholder="smtp.gmail.com" autocomplete="off" error={form?.errors?.host} oninput={(ev) => (host = (ev.target as HTMLInputElement).value)} />
						<PgField label="Port" name="port" kind="select" options={PORTS} value={port} error={form?.errors?.port} oninput={(ev) => (port = (ev.target as HTMLSelectElement).value)} />
						<PgField label="Username" name="username" required value={e.username ?? ''} autocomplete="off" error={form?.errors?.username} hint="Biasanya sama dengan alamat email pengirim." />
						<PgField label="Password email" name="password" kind="password" required={!e.password_set} autocomplete="new-password" error={form?.errors?.password} hint={e.password_set ? 'Kosongkan bila server, port, dan username tidak berubah.' : undefined} />
						<PgField label="Email pengirim" name="sender_email" kind="email" required value={e.sender_email ?? ''} autocomplete="off" error={form?.errors?.sender_email} />
						<PgField label="Nama pengirim" name="sender_name" required value={e.sender_name ?? ''} placeholder="Alfatihah Farm" autocomplete="off" error={form?.errors?.sender_name} />
					</div>
					<div class="confirm">
						<PgField label="Password akun Anda" name="current_password" kind="password" required autocomplete="current-password" error={form?.errors?.current_password} hint="Diminta karena tautan kata sandi semua pengguna dikirim lewat alamat ini." />
					</div>
					<div class="acts">
						<Button type="submit" busy={busy === 'sender'} disabled={busy !== null}>Simpan</Button>
						{#if editing}<Button variant="ghost" onclick={() => (editing = false)}>Batal</Button>{/if}
					</div>
				</form>
			{/if}
		</Card>

		{#if e.configured && !open}
			<Card>
				<h2>Email Percobaan</h2>
				<p class="note">Email baru dipakai setelah satu percobaan berhasil.{#if e.tested_at}{' '}Terakhir berhasil {dateTime(e.tested_at)}.{/if}</p>
				<form class="narrow" method="POST" action="?/test" novalidate use:enhance={submitWith(lock('test'))}>
					<PgField label="Kirim ke" name="to" kind="email" autocomplete="off" error={form?.errors?.to} hint="Kosongkan untuk mengirim ke email akun Anda." />
					<div class="acts"><Button type="submit" busy={busy === 'test'} disabled={busy !== null}>Kirim Email Percobaan</Button></div>
				</form>
			</Card>

			<Card>
				<h2>Keamanan Akun</h2>
				{#if !e.active}<p class="note">Bisa dinyalakan setelah email percobaan berhasil.</p>{/if}
				{#key `${e.require_first_login}${e.require_change_code}`}
					<form class="narrow" method="POST" action="?/policy" novalidate use:enhance={submitWith(lock('policy'))}>
						<PgField
							label="Wajib verifikasi email dan ganti password saat login pertama"
							name="require_first_login"
							kind="checkbox"
							checked={e.require_first_login}
							disabled={!e.active && !e.require_first_login}
							hint={`Berlaku untuk akun yang passwordnya dibuatkan admin. Saat ini ${e.first_login_pending} akun aktif akan diminta. Di aplikasi Android akun itu baru bisa masuk setelah selesai lewat web.`}
						/>
						<PgField
							label="Wajib kode email saat ubah password"
							name="require_change_code"
							kind="checkbox"
							checked={e.require_change_code}
							disabled={!e.active && !e.require_change_code}
							hint="Nyalakan setelah aplikasi Android diperbarui. Versi lama belum punya kolom kode, jadi ubah password di sana akan ditolak."
						/>
						<PgField label="Password akun Anda" name="current_password" kind="password" required autocomplete="current-password" error={form?.errors?.policy_current_password} />
						<div class="acts"><Button type="submit" busy={busy === 'policy'} disabled={busy !== null || (!e.active && !e.require_first_login && !e.require_change_code)}>Simpan</Button></div>
					</form>
				{/key}
			</Card>
		{/if}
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
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	dl {
		display: flex;
		flex-wrap: wrap;
		gap: 16px 32px;
		margin: 16px 0 0;
	}
	dl > div {
		min-width: 0;
	}
	dt,
	.note {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 2px 0 0;
		font-weight: 600;
		overflow-wrap: anywhere;
	}
	.note {
		max-width: 68ch;
		margin: 8px 0 0;
	}
	form {
		display: grid;
		gap: 16px;
		margin-top: 16px;
	}
	.narrow,
	.confirm {
		max-width: 480px;
	}
	.gmail {
		display: grid;
		gap: 4px;
		justify-items: start;
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: repeat(auto-fit, minmax(min(280px, 100%), 1fr));
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
	}
	dl + .acts {
		margin-top: 16px;
	}
</style>
