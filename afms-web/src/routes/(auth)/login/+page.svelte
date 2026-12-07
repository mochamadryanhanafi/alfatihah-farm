<script lang="ts">
	import { enhance } from '$app/forms';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import TextField from '#lib/ui/TextField.svelte';

	let { data, form } = $props();

	let busy = $state(false);
	let help = $state(false);
	// svelte-ignore state_referenced_locally
	let email = $state(form?.email ?? '');
</script>

<svelte:head><title>Masuk · AFMS</title></svelte:head>

<div class="split">
	<aside class="identity">
		<img class="farm-photo" src="/login/login-img.png" alt="Tim Alfatihah Farm di kandang" width="1672" height="941" />
	</aside>

	<main class="panel">
		<div class="card">
			<h1>Masuk ke Sistem</h1>
			<p class="sub">Silakan masuk menggunakan akun Anda.</p>

			{#if form?.message}
				<div class="banner danger" role="alert">
					<Icon name="circle-alert" size={20} />
					<span>{form.message}</span>
				</div>
			{/if}

			<form
				method="POST"
				use:enhance={() => {
					busy = true;
					return async ({ update }) => {
						await update({ reset: false });
						busy = false;
					};
				}}
			>
				<input type="hidden" name="next" value={data.next} />
				<TextField label="Email" name="email" type="email" bind:value={email} autocomplete="username" error={form?.fields?.email} />
				<TextField label="Password" name="password" type="password" autocomplete="current-password" reveal error={form?.fields?.password} />

				<div class="row">
					<label class="check"><input type="checkbox" name="remember" /> Ingat saya</label>
					<button type="button" class="link" aria-expanded={help} onclick={() => (help = !help)}>Lupa password?</button>
				</div>
				{#if help}
					<p class="banner info" role="status">Lupa password? Hubungi admin farm.</p>
				{/if}

				<Button type="submit" block {busy}>Masuk</Button>
			</form>
			<p class="foot">AFMS · Alfatihah Farm</p>
		</div>
	</main>
</div>

<style>
	.split {
		display: grid;
		grid-template-columns: 55fr 45fr;
		min-height: 100vh;
	}
	.identity {
		position: relative;
		overflow: hidden;
		border-right: var(--border-width) solid var(--color-warm-border);
	}
	.farm-photo {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.panel {
		display: grid;
		place-items: center;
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
		font: 700 24px/32px var(--font-sans);
	}
	.sub {
		margin: -8px 0 0;
		color: var(--color-text-secondary);
	}
	form {
		display: grid;
		gap: 16px;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.check {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
	}
	.link {
		border: 0;
		background: transparent;
		padding: 4px;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-brand-700);
		cursor: pointer;
		text-decoration: underline;
	}
	.foot {
		margin: 0;
		text-align: center;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media (max-width: 900px) {
		.split {
			grid-template-columns: 1fr;
		}
		.identity {
			height: 220px;
			border-right: 0;
			border-bottom: var(--border-width) solid var(--color-warm-border);
		}
	}
</style>
