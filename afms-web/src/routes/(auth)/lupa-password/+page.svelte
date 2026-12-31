<script lang="ts">
	import { enhance } from '$app/forms';
	import AuthCard from '#lib/ui/AuthCard.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';

	let { form } = $props();
	let busy = $state(false);
	// svelte-ignore state_referenced_locally
	let email = $state(form?.email ?? '');
</script>

<!-- TODO(design): halaman Lupa Password belum ada di DESIGN.md lama (§13.6). -->
<AuthCard title="Lupa Password">
	{#if form?.sent}
		<p class="banner ok" role="status"><Icon name="check" size={20} /><span>Bila email itu terdaftar, tautan untuk mengatur ulang kata sandi sudah dikirim. Tautan berlaku 30 menit.</span></p>
		<p class="sub">Belum menerima email? Periksa folder spam, lalu hubungi admin farm.</p>
		<Button variant="secondary" href="/login" block>Ke halaman masuk</Button>
	{:else}
		<p class="sub">Masukkan email akun Anda. Kami kirimkan tautan untuk mengatur ulang kata sandi.</p>
		{#if form?.message}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
		{/if}
		<form
			method="POST"
			novalidate
			use:enhance={() => {
				busy = true;
				return async ({ update }) => {
					await update({ reset: false });
					busy = false;
				};
			}}
		>
			<TextField label="Email" name="email" type="email" bind:value={email} autocomplete="username" error={form?.error} />
			<Button type="submit" block {busy}>Kirim Tautan</Button>
			<Button variant="ghost" href="/login" block>Ke halaman masuk</Button>
		</form>
	{/if}
</AuthCard>
