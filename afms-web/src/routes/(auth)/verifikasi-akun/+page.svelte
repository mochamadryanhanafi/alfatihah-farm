<script lang="ts">
	import { enhance } from '$app/forms';
	import { tick } from 'svelte';
	import AuthCard from '#lib/ui/AuthCard.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';
	import type { CodeResult } from '#lib/umum/emailCode';
	import EmailCodeField from '#lib/umum/EmailCodeField.svelte';

	let { data, form } = $props();
	let busy = $state<'code' | 'finish' | null>(null);
	let sent = $state<CodeResult | null>(null);
	let code = $state('');
	let next = $state('');
	let confirm = $state('');
	const errors = $derived<Record<string, string>>(form?.action === 'finish' ? form.errors : {});
	$effect(() => {
		if (form?.action === 'code') sent = form.code;
	});
</script>

<!-- TODO(design): halaman Verifikasi Akun belum ada di DESIGN.md lama (§13.7). -->
<AuthCard title="Verifikasi & Buat Password Baru">
	{#if data.loadError || !data.email}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.loadError}</span></p>
		<Button variant="secondary" href="/verifikasi-akun" block>Coba lagi</Button>
	{:else}
		<p class="sub">Halo, {data.name}. Password Anda saat ini dibuatkan admin. Pastikan email ini milik Anda, lalu buat password sendiri.</p>
		{#if form?.action === 'finish' && form.banner}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.banner}</span></p>
		{/if}
		<form
			id="kirim-kode"
			class="hidden"
			method="POST"
			action="?/code"
			use:enhance={() => {
				busy = 'code';
				return async ({ update }) => {
					await update({ reset: false, invalidateAll: false });
					busy = null;
				};
			}}
		></form>
		<form
			method="POST"
			action="?/finish"
			novalidate
			use:enhance={({ formElement }) => {
				busy = 'finish';
				return async ({ result, update }) => {
					await update({ reset: false });
					busy = null;
					if (result.type !== 'failure') return;
					await tick();
					formElement.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
				};
			}}
		>
			<EmailCodeField formId="kirim-kode" email={data.email} result={sent} error={errors.email_code} busy={busy === 'code'} bind:value={code} />
			<TextField label="Password Baru" name="new_password" type="password" reveal bind:value={next} autocomplete="new-password" error={errors.new_password} />
			<TextField label="Ulangi Password Baru" name="confirm" type="password" reveal bind:value={confirm} autocomplete="new-password" error={errors.confirm} />
			<Button type="submit" block busy={busy === 'finish'}>Simpan dan Masuk</Button>
		</form>
		<p class="sub">Email salah atau tidak bisa dibuka? Hubungi admin farm untuk memperbaikinya.</p>
		<form method="POST" action="/logout"><Button type="submit" variant="ghost" block>Keluar</Button></form>
	{/if}
</AuthCard>

<style>
	form.hidden {
		display: none;
	}
</style>
