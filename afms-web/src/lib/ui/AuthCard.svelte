<script lang="ts">
	import type { Snippet } from 'svelte';

	// Kartu tunggal di tengah layar untuk halaman akun di luar kerangka aplikasi.
	let { title, children }: { title: string; children: Snippet } = $props();
</script>

<svelte:head><title>{title} · AFMS</title></svelte:head>

<main>
	<div class="card">
		<h1>{title}</h1>
		{@render children()}
	</div>
</main>

<style>
	main {
		display: grid;
		place-items: center;
		min-height: 100vh;
		padding: 32px 16px;
	}
	.card {
		width: 100%;
		max-width: 460px;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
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
	.card :global(p) {
		margin: 0;
	}
	.card :global(form) {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 16px;
	}
	.card :global(.sub) {
		color: var(--color-text-secondary);
		overflow-wrap: anywhere;
	}
	.card :global(.banner.ok) {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	@media (max-width: 480px) {
		.card {
			padding: 24px 20px;
		}
	}
</style>
