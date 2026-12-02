<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	let {
		open = $bindable(false),
		title,
		children
	}: { open: boolean; title: string; children: Snippet } = $props();

	let el: HTMLDialogElement | undefined = $state();

	$effect(() => {
		if (!el) return;
		if (open && !el.open) el.showModal();
		if (!open && el.open) el.close();
	});

	const uid = $props.id();
</script>

<dialog bind:this={el} aria-labelledby="{uid}-t" onclose={() => (open = false)}>
	<div class="head">
		<h2 id="{uid}-t">{title}</h2>
		<button type="button" class="x" aria-label="Tutup" onclick={() => (open = false)}><Icon name="x" /></button>
	</div>
	<div class="body">{@render children()}</div>
</dialog>

<style>
	dialog {
		width: min(520px, calc(100vw - 32px));
		max-height: calc(100dvh - 32px);
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		overflow: auto;
	}
	dialog::backdrop {
		background: rgb(17 24 39 / 0.45);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 16px 20px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	h2 {
		margin: 0;
		font: 600 18px/24px var(--font-sans);
	}
	.x {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.body {
		padding: 20px;
	}
</style>
