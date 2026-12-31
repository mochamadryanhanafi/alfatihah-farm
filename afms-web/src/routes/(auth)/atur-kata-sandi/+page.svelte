<script lang="ts">
	import { enhance } from '$app/forms';
	import AuthCard from '#lib/ui/AuthCard.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';

	let { data, form } = $props();
	let busy = $state(false);
</script>

<!-- TODO(design): judul dan teks halaman Atur Kata Sandi belum ada di DESIGN.md. -->
<AuthCard title="Atur Kata Sandi">
	{#if form && 'done' in form && form.done}
		<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>Kata sandi berhasil diatur. Silakan masuk dengan akun Anda.</span></p>
		<Button href="/login" block>Masuk</Button>
	{:else if data.invalid || (form && 'expired' in form && form.expired)}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.invalid ?? form?.message}</span></p>
		<Button href="/lupa-password" block>Minta tautan baru</Button>
		<Button variant="secondary" href="/login" block>Ke halaman masuk</Button>
	{:else}
		{#if data.who}<p class="sub">Halo, {data.who.name} ({data.who.email_masked}). Tentukan kata sandi baru untuk akun Anda.</p>{/if}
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
			<input type="hidden" name="token" value={data.token} />
			<TextField label="Password Baru" name="new_password" type="password" autocomplete="new-password" reveal error={form?.errors?.new_password} />
			<TextField label="Ulangi Password" name="new_password_confirmation" type="password" autocomplete="new-password" reveal error={form?.errors?.new_password_confirmation} />
			<Button type="submit" block {busy}>Simpan Kata Sandi</Button>
		</form>
	{/if}
</AuthCard>
