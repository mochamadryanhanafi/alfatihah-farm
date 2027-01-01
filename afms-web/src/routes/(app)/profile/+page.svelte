<script lang="ts">
	import { enhance } from '$app/forms';
	import { tick, untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import TextField from '#lib/ui/TextField.svelte';
	import type { CodeResult } from '#lib/umum/emailCode';
	import EmailCodeField from '#lib/umum/EmailCodeField.svelte';

	let { data, form } = $props();

	const me = $derived(data.me);
	// svelte-ignore state_referenced_locally
	let name = $state(data.me.name);
	// svelte-ignore state_referenced_locally
	let phone = $state(data.me.phone ?? '');
	// svelte-ignore state_referenced_locally
	let language = $state(data.me.language as string);
	// Setelah simpan berhasil layout memuat ulang `me`; selaraskan isian.
	$effect(() => {
		void data.me.version;
		untrack(() => {
			name = data.me.name;
			phone = data.me.phone ?? '';
			language = data.me.language;
		});
	});

	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	let code = $state('');
	let sent = $state<CodeResult | null>(null);
	let sendingCode = $state(false);
	$effect(() => {
		if (form?.action === 'code') sent = form.code;
	});
	let savingProfile = $state(false);
	let savingPassword = $state(false);
	let sendingLink = $state(false);

	const errs = (f: unknown): Record<string, string | undefined> =>
		f && typeof f === 'object' && 'errors' in f ? ((f as { errors?: Record<string, string> }).errors ?? {}) : {};
	const pErr = $derived(form?.action === 'profile' ? errs(form) : {});
	const wErr = $derived(form?.action === 'password' ? errs(form) : {});
	const pForm = $derived(form?.action === 'profile' ? form : null);
	const wForm = $derived(form?.action === 'password' ? form : null);

	async function focusFirstError(scope: HTMLElement) {
		await tick();
		scope.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
	}
</script>

<PageHeader title="Profil & Password" subtitle="{me.name} · {me.email}" />

{#if me.password_code_required}
	<form
		id="kirim-kode"
		class="hidden"
		method="POST"
		action="?/code"
		use:enhance={() => {
			sendingCode = true;
			return async ({ update }) => {
				await update({ reset: false, invalidateAll: false });
				sendingCode = false;
			};
		}}
	></form>
{/if}

<form
	id="lupa-password"
	class="hidden"
	method="POST"
	action="?/forgot"
	use:enhance={() => {
		sendingLink = true;
		return async ({ update }) => {
			await update({ reset: false, invalidateAll: false });
			sendingLink = false;
		};
	}}
></form>

<div class="cols">
	<Card>
		<form
			method="POST"
			action="?/profile"
			novalidate
			use:enhance={({ formElement }) => {
				savingProfile = true;
				return async ({ result, update }) => {
					await update({ reset: false });
					savingProfile = false;
					if (result.type === 'failure') await focusFirstError(formElement);
				};
			}}
		>
			<h2>Informasi Utama</h2>
			{#if pForm?.banner}
				<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{pForm.banner}</span></p>
			{:else if pForm?.ok}
				<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{pForm.ok}</span></p>
			{/if}
			<input type="hidden" name="version" value={me.version} />
			<input type="hidden" name="orig_name" value={me.name} />
			<input type="hidden" name="orig_phone" value={me.phone ?? ''} />
			<input type="hidden" name="orig_language" value={me.language} />

			<TextField label="Nama" name="name" bind:value={name} autocomplete="name" error={pErr.name} />
			<TextField label="No. HP" name="phone" bind:value={phone} autocomplete="tel" error={pErr.phone} />
			<div class="field">
				<label for="email">Email</label>
				<input id="email" class="ro" type="email" value={me.email} readonly aria-describedby="email-help" />
				<p class="help" id="email-help">Email hanya bisa diubah oleh admin.</p>
			</div>
			<div class="field">
				<label for="language">Bahasa</label>
				<select id="language" name="language" bind:value={language} aria-invalid={pErr.language ? 'true' : undefined}>
					<option value="id">Indonesia</option>
					<option value="en">English</option>
				</select>
				{#if pErr.language}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {pErr.language}</p>{/if}
			</div>
			<div class="actions"><Button type="submit" busy={savingProfile}>Simpan</Button></div>
		</form>
	</Card>

	<Card>
		<form
			method="POST"
			action="?/password"
			novalidate
			use:enhance={({ formElement }) => {
				savingPassword = true;
				return async ({ result, update }) => {
					await update({ reset: false });
					savingPassword = false;
					if (result.type === 'success') {
						current = '';
						next = '';
						confirm = '';
						code = '';
						sent = null;
					} else if (result.type === 'failure') await focusFirstError(formElement);
				};
			}}
		>
			<h2>Password</h2>
			{#if wForm?.banner}
				<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{wForm.banner}</span></p>
			{:else if wForm?.ok}
				<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{wForm.ok}</span></p>
			{/if}
			<TextField label="Password Saat Ini" name="current_password" type="password" reveal bind:value={current} autocomplete="current-password" error={wErr.current_password} />
			<TextField label="Password Baru" name="new_password" type="password" reveal bind:value={next} autocomplete="new-password" error={wErr.new_password} />
			<TextField label="Ulangi Password Baru" name="confirm" type="password" reveal bind:value={confirm} autocomplete="new-password" error={wErr.confirm} />
			{#if me.password_code_required}
				<EmailCodeField formId="kirim-kode" email={me.email} result={sent} error={wErr.email_code} busy={sendingCode} bind:value={code} />
			{/if}
			<div class="actions split">
				<Button type="submit" variant="ghost" form="lupa-password" busy={sendingLink}>Lupa password?</Button>
				<Button type="submit" busy={savingPassword}>Simpan</Button>
			</div>
		</form>
	</Card>
</div>

<style>
	.cols {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
		max-width: 1000px;
	}
	@media (min-width: 900px) {
		.cols {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			align-items: start;
		}
	}
	form {
		display: grid;
		gap: 16px;
	}
	form.hidden {
		display: none;
	}
	h2 {
		margin: 0;
		font: 600 16px/24px var(--font-sans);
	}
	.banner {
		margin: 0;
	}
	.field {
		display: grid;
		gap: 6px;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.ro,
	select {
		min-height: var(--size-control);
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
	}
	.ro {
		background: var(--color-surface-muted);
		color: var(--color-text-secondary);
	}
	select:focus {
		outline: 2px solid var(--color-brand-600);
		border-color: var(--color-brand-600);
	}
	select[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	.help {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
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
		justify-content: flex-end;
	}
	.actions.split {
		flex-wrap: wrap;
		gap: 8px;
		justify-content: space-between;
	}
</style>
