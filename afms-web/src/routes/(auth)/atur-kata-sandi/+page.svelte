<script lang="ts">
	import { enhance } from '$app/forms';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';

	let { data, form } = $props();
	let busy = $state(false);
</script>

<svelte:head><title>Atur Kata Sandi · AFMS</title></svelte:head>

<main class="panel">
	<div class="card">
		<!-- TODO(design): judul dan teks halaman Atur Kata Sandi belum ada di DESIGN.md. -->
		<h1>Atur Kata Sandi</h1>

		{#if form && 'done' in form && form.done}
			<p class="banner ok" role="status"><Icon name="circle-alert" size={20} /><span>Kata sandi berhasil diatur. Silakan masuk dengan akun Anda.</span></p>
			<Button href="/login" block>Masuk</Button>
		{:else if data.invalid || (form && 'expired' in form && form.expired)}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.invalid ?? form?.message}</span></p>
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
	</div>
</main>

<style>
	.panel {
		display: grid;
		place-items: center;
		min-height: 100vh;
		padding: 32px 16px;
	}
	.card {
		width: 100%;
		max-width: 460px;
		display: grid;
		gap: 16px;
		padding: 32px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	h1 {
		margin: 0;
		font: 700 24px/32px var(--font-sans);
	}
	.sub {
		margin: 0;
		color: var(--color-text-secondary);
	}
	form {
		display: grid;
		gap: 16px;
	}
	.banner {
		margin: 0;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
</style>
