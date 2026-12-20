<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		subtitle,
		actions
	}: {
		title: string;
		subtitle?: string;
		/** Slot tombol aksi di kanan (DESIGN.md §2 Header halaman). */
		actions?: Snippet;
	} = $props();
</script>

<header class="ph">
	<div class="titles">
		<h1>{title}</h1>
		{#if subtitle}<p>{subtitle}</p>{/if}
	</div>
	{#if actions}<div class="actions">{@render actions()}</div>{/if}
</header>

<style>
	.ph {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 16px;
		margin-bottom: 20px;
		flex-wrap: wrap;
	}
	/* Judul lebih besar & tebal dengan garis aksen brand (DESIGN.md §1 "Penegasan"). */
	h1 {
		margin: 0;
		font: 800 24px/30px var(--font-sans);
		letter-spacing: -0.02em;
		color: var(--color-text);
	}
	.titles::after {
		content: '';
		display: block;
		width: 44px;
		height: 4px;
		margin-top: 10px;
		border-radius: 2px;
		background: var(--gradient-primary);
	}
	p {
		margin: 4px 0 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media (min-width: 1024px) {
		h1 {
			font-size: 30px;
			line-height: 36px;
		}
		p {
			font-size: 15px;
			line-height: 22px;
		}
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
