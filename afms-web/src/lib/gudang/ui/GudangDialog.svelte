<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Dialog aksi berdampak Gudang: formulir → POST form action. Tombol terkunci selama proses, Idempotency-Key
	// baru per percobaan (tetap sama bila kirim ulang tanpa mengubah isian), semua galat tampil sekaligus,
	// fokus ke galat pertama, sukses memuat ulang data dari server.
	type Ctx = { errors: Record<string, string>; initial: Record<string, string>; busy: boolean };
	let {
		name,
		title,
		description,
		action,
		confirmLabel,
		variant = 'primary',
		trigger,
		hidden = {},
		children,
		success,
		footExtra,
		onsuccess,
		onclose
	}: {
		/** Id unik dialog di halaman. */
		name: string;
		title: string;
		description?: string;
		/** Nama form action, mis. "?/complete". */
		action: string;
		confirmLabel: string;
		variant?: 'primary' | 'danger';
		/** Tombol pemicu bawaan; tanpa ini dialog dibuka lewat `open()`. */
		trigger?: { label: string; variant?: 'primary' | 'secondary' | 'ghost' | 'danger' };
		hidden?: Record<string, string>;
		children?: Snippet<[Ctx]>;
		/** Bila ada: tampil menggantikan isian setelah sukses (mis. tautan unduh PDF); dialog tidak tertutup sendiri. */
		success?: Snippet<[{ data: Record<string, unknown>; close: () => void }]>;
		footExtra?: Snippet<[{ busy: boolean; submitWith: (extra: Record<string, string>) => void }]>;
		onsuccess?: (data: Record<string, unknown>) => void;
		onclose?: () => void;
	} = $props();

	let dlg = $state<HTMLDialogElement>();
	let formEl = $state<HTMLFormElement>();
	let busy = $state(false);
	let message = $state<string | null>(null);
	let errors = $state<Record<string, string>>({});
	let initial = $state<Record<string, string>>({});
	let done = $state<Record<string, unknown> | null>(null);
	let round = $state(0);
	let idem = $state(crypto.randomUUID());
	let extra = $state<Record<string, string>>({});

	export function open(init: Record<string, string> = {}) {
		message = null;
		errors = {};
		done = null;
		extra = {};
		initial = init;
		idem = crypto.randomUUID();
		round += 1;
		dlg?.showModal();
	}
	function close() {
		if (busy) return;
		dlg?.close();
	}
	function rotateKey() {
		idem = crypto.randomUUID();
	}
	function submitWith(e: Record<string, string>) {
		extra = e;
		tick().then(() => formEl?.requestSubmit());
	}
</script>

{#if trigger}<Button variant={trigger.variant ?? 'primary'} onclick={() => open()}>{trigger.label}</Button>{/if}

<dialog bind:this={dlg} aria-labelledby="dlg-{name}" oncancel={(e) => busy && e.preventDefault()} {onclose}>
	{#key round}
		<form
			bind:this={formEl}
			method="POST"
			{action}
			oninput={rotateKey}
			novalidate
			use:enhance={() => {
				busy = true;
				message = null;
				errors = {};
				return async ({ result, update }) => {
					busy = false;
					extra = {};
					if (result.type === 'failure') {
						const d = (result.data ?? {}) as { message?: string; fields?: { field: string; message: string }[] };
						message = d.message ?? 'Aksi gagal. Coba lagi.';
						errors = Object.fromEntries((d.fields ?? []).map((f) => [f.field, f.message]));
						await tick();
						(dlg?.querySelector('[aria-invalid="true"]') as HTMLElement | null)?.focus();
						return;
					}
					if (result.type === 'success') {
						const data = (result.data ?? {}) as Record<string, unknown>;
						onsuccess?.(data);
						if (success) {
							done = data;
							await invalidateAll();
							return;
						}
						dlg?.close();
						await update({ reset: false });
						return;
					}
					dlg?.close();
					await update();
				};
			}}
		>
			<h2 id="dlg-{name}">{title}</h2>
			{#if done && success}
				{@render success({ data: done, close })}
			{:else}
				{#if description}<p class="desc">{description}</p>{/if}
				<input type="hidden" name="idem" value={idem} />
				{#each Object.entries(hidden) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
				{#each Object.entries(extra) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
				{#if message}
					<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{message}</span></p>
				{/if}
				{#if children}<div class="body">{@render children({ errors, initial, busy })}</div>{/if}
				<div class="foot">
					<Button variant="secondary" onclick={close} disabled={busy}>Batal</Button>
					{#if footExtra}{@render footExtra({ busy, submitWith })}{/if}
					<Button type="submit" {variant} {busy}>{confirmLabel}</Button>
				</div>
			{/if}
		</form>
	{/key}
</dialog>

<style>
	dialog {
		width: min(560px, calc(100vw - 32px));
		max-height: calc(100vh - 32px);
		overflow: auto;
		padding: 20px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
	}
	dialog::backdrop {
		background: rgb(17 24 39 / 0.45);
	}
	form {
		display: grid;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 600 18px/24px var(--font-sans);
	}
	.desc {
		margin: 0;
		color: var(--color-text-secondary);
	}
	.body {
		display: grid;
		gap: 12px;
	}
	.foot {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
		flex-wrap: wrap;
	}
	.banner {
		margin: 0;
	}
</style>
