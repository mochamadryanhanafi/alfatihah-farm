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

	// Fitur & motto dari DESIGN.md §13.5.
	const features = ['Operasional Domba', 'Manajemen Kandang', 'Penjualan & Invoice', 'Performa Tim Kandang'];
</script>

<svelte:head><title>Masuk · AFMS</title></svelte:head>

<div class="split">
	<aside class="identity">
		<div class="logo"><img src="/brand/logo.png" alt="Alfatihah Farm" width="280" height="106" /></div>
		<h2>Sistem Manajemen Farm</h2>
		<!-- TODO(design): paragraf tagline dan foto peternakan di DESIGN.md §13.5 belum ada teks/asetnya. -->
		<ul class="features">
			{#each features as f (f)}<li>{f}</li>{/each}
		</ul>
		<p class="motto">Dikelola Amanah, Tumbuh Berkah</p>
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
		display: flex;
		flex-direction: column;
		gap: 20px;
		justify-content: center;
		padding: 48px;
		background: var(--color-warm);
		border-right: var(--border-width) solid var(--color-warm-border);
	}
	.logo {
		width: fit-content;
		padding: 8px 12px;
		background: var(--color-surface); /* logo berlatar putih buram: hanya di atas permukaan putih */
		border-radius: var(--radius-card);
	}
	.logo img {
		display: block;
		max-width: 100%;
		height: auto;
	}
	h2 {
		font: 700 28px/36px var(--font-sans);
	}
	.features {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
		max-width: 480px;
	}
	.features li {
		padding: 14px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-warm-border);
		border-radius: var(--radius-card);
		font: 600 14px/20px var(--font-sans);
	}
	.motto {
		margin: 0;
		font: italic 400 15px/22px var(--font-sans);
		color: var(--color-text-secondary);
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
			padding: 24px 16px;
			border-right: 0;
			border-bottom: var(--border-width) solid var(--color-warm-border);
		}
		.features {
			display: none; /* HP: identitas diringkas; fitur di desktop */
		}
	}
</style>
