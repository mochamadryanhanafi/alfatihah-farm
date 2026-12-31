<script lang="ts">
	import { enhance } from '$app/forms';
	import { dateTime } from '#lib/format/index';
	import { submitWith } from '#lib/pengaturan/enhance';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import { label, LANGUAGE_LABEL, USER_STATUS_LABEL, USER_STATUS_TONE } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import SetupLink from '#lib/pengaturan/SetupLink.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import UserForm from '#lib/pengaturan/UserForm.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busyReset = $state(false);
	let busyInvite = $state(false);
	let busyRequire = $state(false);
	let mode = $state('send_invitation');

	const u = $derived(data.user);
	// Tiga aksi berbagi `form`; form utama hanya memakai hasil aksi `save` (nilai isian utama, bukan `mode`).
	const mainForm = $derived(form?.values && 'name' in form.values ? form : null);
	const resetForm = $derived(form?.values && 'mode' in form.values ? form : null);
	const setupUrl = $derived(form && 'setupUrl' in form ? form.setupUrl : null);
</script>

<a class="back" href="/settings/users">← Kembali</a>
<PageHeader title="Ubah User" subtitle={u?.name} />

<Notices
	sample={data.sample}
	loadError={data.loadError}
	formError={form?.formError}
	success={setupUrl ? null : form && 'resetDone' in form ? 'Atur ulang kata sandi diproses.' : form && 'inviteSent' in form ? 'Undangan dikirim ulang.' : form && 'changeRequired' in form ? 'Pengguna harus verifikasi email dan ganti password saat login berikutnya.' : null}
	sampleText="Data asli user belum ada, jadi akun tidak dapat disimpan."
/>

{#if setupUrl}<SetupLink url={setupUrl} failed={form && 'setupFailed' in form ? form.setupFailed : false} />{/if}

{#if !u}
	<EmptyState icon="circle-alert" title="User tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/users">Kembali ke daftar</Button>
	</EmptyState>
{:else if !data.canManage}
	<Card>
		<dl class="ro">
			<div><dt>Nama</dt><dd>{u.name}</dd></div>
			<div><dt>Email</dt><dd>{u.email}</dd></div>
			<div><dt>Verifikasi Email</dt><dd>{u.email_verified_at ? `Terverifikasi ${dateTime(u.email_verified_at)}` : 'Belum terverifikasi'}</dd></div>
			<div><dt>No. HP</dt><dd>{u.phone ?? '—'}</dd></div>
			<div><dt>Bahasa</dt><dd>{label(LANGUAGE_LABEL, u.language)}</dd></div>
			<div><dt>Role</dt><dd>{u.memberships.map((m) => `${m.role.name} (${m.farm.name})`).join(', ') || '—'}</dd></div>
			<div><dt>Login Terakhir</dt><dd>{u.last_login_at ? dateTime(u.last_login_at) : 'Belum pernah'}</dd></div>
			<div><dt>Status</dt><dd><Badge tone={USER_STATUS_TONE[u.status] ?? 'neutral'}>{label(USER_STATUS_LABEL, u.status)}</Badge></dd></div>
		</dl>
	</Card>
{:else}
	<div class="stack">
		{#key u.version}
			<UserForm mode="edit" user={u} farms={data.farms} roles={data.roles} rolesNote={data.rolesNote} form={mainForm} action="?/save" />
		{/key}

		{#if u.allowed_actions.includes('reset_password') || u.allowed_actions.includes('resend_invitation')}
			<FormSection title="Password" cols={1}>
				<p class="note">
					{u.email_verified_at ? `Email terverifikasi ${dateTime(u.email_verified_at)}.` : 'Email belum terverifikasi.'}
					{#if u.must_change_password}Menunggu pemilik akun mengganti password.{/if}
				</p>
				{#if u.status === 'invited' && u.invitation}
					<p class="note">Undangan dikirim {dateTime(u.invitation.sent_at)}; berlaku sampai {dateTime(u.invitation.expires_at)}.</p>
				{/if}
				{#if u.allowed_actions.includes('resend_invitation')}
					<form method="POST" action="?/invite" use:enhance={submitWith((b) => (busyInvite = b))}>
						<Button type="submit" variant="secondary" busy={busyInvite}>Kirim Ulang Undangan</Button>
					</form>
				{/if}
				{#if u.allowed_actions.includes('reset_password')}
					<form method="POST" action="?/reset" novalidate use:enhance={submitWith((b) => (busyReset = b))} class="reset">
						<PgField
							label="Atur ulang password"
							name="mode"
							kind="select"
							options={[
								{ value: 'send_invitation', label: 'Kirim tautan atur ulang (disarankan)' },
								{ value: 'set_password', label: 'Tentukan password sekarang' }
							]}
							value={mode}
							oninput={(e) => (mode = (e.currentTarget as HTMLSelectElement).value)}
						/>
						{#if mode === 'set_password'}
							<PgField label="Password" name="password" kind="password" autocomplete="new-password" error={resetForm?.errors?.password} />
							<PgField label="Ulangi Password" name="password_confirmation" kind="password" autocomplete="new-password" error={resetForm?.errors?.password_confirmation} />
						{/if}
						<div><Button type="submit" busy={busyReset}>Proses</Button></div>
						<p class="note">Mengatur ulang password mencabut semua sesi user.</p>
					</form>
				{/if}
				{#if u.allowed_actions.includes('require_password_change')}
					<form method="POST" action="?/requireChange" use:enhance={submitWith((b) => (busyRequire = b))} class="reset">
						<div><Button type="submit" variant="secondary" busy={busyRequire}>Wajibkan Ganti Password</Button></div>
						<p class="note">Password tidak berubah, tetapi user keluar dari semua perangkat dan harus verifikasi email serta membuat password baru saat login berikutnya.</p>
					</form>
				{/if}
			</FormSection>
		{/if}
	</div>
{/if}

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
	.stack {
		display: grid;
		gap: 20px;
	}
	.reset {
		display: grid;
		gap: 16px;
		max-width: 420px;
	}
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.ro {
		display: grid;
		gap: 12px;
		margin: 0;
	}
	dt {
		font: 500 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 2px 0 0;
	}
</style>
