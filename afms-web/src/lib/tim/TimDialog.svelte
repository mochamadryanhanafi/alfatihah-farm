<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from '#lib/ui/Button.svelte';

	// Dialog aksi (konfirmasi / alasan / isian singkat) memakai <dialog> bawaan: fokus terkunci, Esc menutup.
	// `open` dikendalikan induk (juga tetap terbuka bila ada galat dari server agar pesan terbaca).
	let {
		open = $bindable(false),
		title,
		description,
		children
	}: {
		open: boolean;
		title: string;
		description?: string;
		children: Snippet;
	} = $props();

	let el: HTMLDialogElement | undefined = $state();
	const uid = $props.id();

	$effect(() => {
		if (!el) return;
		if (open && !el.open) el.showModal();
		if (!open && el.open) el.close();
	});
</script>

<dialog bind:this={el} aria-labelledby="{uid}-t" onclose={() => (open = false)} oncancel={() => (open = false)}>
	<div class="box">
		<h2 id="{uid}-t">{title}</h2>
		{#if description}<p class="desc">{description}</p>{/if}
		{@render children()}
		<div class="close"><Button variant="ghost" onclick={() => (open = false)}>Tutup</Button></div>
	</div>
</dialog>

<style>
	dialog {
		width: min(520px, calc(100vw - 32px));
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
	}
	dialog::backdrop {
		background: rgb(0 0 0 / 0.4);
	}
	.box {
		display: grid;
		gap: 12px;
		padding: 20px;
	}
	h2 {
		margin: 0;
		font: 700 18px/26px var(--font-sans);
	}
	.desc {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.close {
		display: flex;
		justify-content: flex-end;
		margin-top: -4px;
	}
</style>
