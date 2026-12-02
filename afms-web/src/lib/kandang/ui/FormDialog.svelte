<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import type { SubmitFunction } from '$app/forms';
	import { tick, type Snippet } from 'svelte';
	import type { ActionResult } from '../formkit';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Dialog form aksi (modal bawaan <dialog>): judul, banner galat server, tombol terkunci selama proses,
	// kunci idempotensi per percobaan (hidden `idem`, dibuat ulang saat isian berubah), fokus ke galat pertama.
	let {
		open = $bindable(false),
		title,
		description,
		action,
		submitLabel,
		variant = 'primary',
		result = null,
		hidden = {},
		wide = false,
		children
	}: {
		open?: boolean;
		title: string;
		description?: string;
		/** Nama form action SvelteKit, mis. `?/adjust`. */
		action: string;
		submitLabel: string;
		variant?: 'primary' | 'danger';
		/** Hasil action untuk dialog ini (bukan milik dialog lain). */
		result?: ActionResult | null;
		hidden?: Record<string, string>;
		wide?: boolean;
		children: Snippet;
	} = $props();

	let dlg: HTMLDialogElement | undefined = $state();
	let busy = $state(false);
	let key = $state(crypto.randomUUID());
	const uid = $props.id();

	$effect(() => {
		if (!dlg) return;
		if (open && !dlg.open) {
			key = crypto.randomUUID();
			dlg.showModal();
		} else if (!open && dlg.open) dlg.close();
	});

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ result: r, update }) => {
			await update({ reset: false });
			busy = false;
			if (r.type === 'success' || r.type === 'redirect') {
				open = false;
				return;
			}
			await tick();
			dlg?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
		};
	};
</script>

<dialog bind:this={dlg} class:wide aria-labelledby="{uid}-t" onclose={() => (open = false)} oncancel={(e) => busy && e.preventDefault()}>
	<form method="POST" {action} use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
		<input type="hidden" name="idem" value={key} />
		{#each Object.entries(hidden) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
		<header>
			<h2 id="{uid}-t">{title}</h2>
			<button type="button" class="x" aria-label="Tutup" onclick={() => (open = false)} disabled={busy}><Icon name="x" size={20} /></button>
		</header>
		{#if description}<p class="desc">{description}</p>{/if}
		{#if result?.banner}
			<p class="banner danger" role="alert">
				<Icon name="circle-alert" size={20} />
				<span>
					{result.banner}
					{#each result.extra ?? [] as m (m)}<br />{m}{/each}
					{#if result.reload}<br /><button type="button" class="reload" onclick={() => invalidateAll()}>Muat ulang data</button>{/if}
				</span>
			</p>
		{/if}
		<div class="body">{@render children()}</div>
		<footer>
			<Button variant="secondary" onclick={() => (open = false)} disabled={busy}>Batal</Button>
			<Button type="submit" {variant} {busy}>{submitLabel}</Button>
		</footer>
	</form>
</dialog>

<style>
	dialog {
		width: min(480px, calc(100vw - 32px));
		max-height: calc(100vh - 32px);
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		overflow: auto;
	}
	dialog.wide {
		width: min(640px, calc(100vw - 32px));
	}
	dialog::backdrop {
		background: rgb(0 0 0 / 0.4);
	}
	form {
		display: grid;
		gap: 12px;
		padding: 20px;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 600 18px/28px var(--font-sans);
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
	.desc {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.banner {
		margin: 0;
	}
	.reload {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font: 600 14px/20px var(--font-sans);
		text-decoration: underline;
		cursor: pointer;
	}
	.body {
		display: grid;
		gap: 12px;
	}
	footer {
		display: flex;
		justify-content: flex-end;
		flex-wrap: wrap;
		gap: 8px;
	}
</style>
