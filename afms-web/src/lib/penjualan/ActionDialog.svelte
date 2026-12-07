<script lang="ts">
	import type { Snippet } from 'svelte';
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Aksi berdampak: tombol → dialog konfirmasi → POST form action. Tombol terkunci selama proses
	// (anti ketukan ganda); galat server tampil di dalam dialog; sukses menutup dialog dan memuat ulang data.
	let {
		name,
		label,
		title,
		description,
		action,
		confirmLabel,
		variant = 'primary',
		triggerVariant,
		triggerIcon,
		hidden = {},
		openInitially = false,
		children
	}: {
		/** Id unik dialog di halaman. */
		name: string;
		label: string;
		title: string;
		description?: string;
		/** Nama form action, mis. "?/depart". */
		action: string;
		confirmLabel: string;
		variant?: 'primary' | 'secondary' | 'danger';
		triggerVariant?: 'primary' | 'secondary' | 'ghost' | 'danger';
		/** Diisi → pemicu jadi ikon-saja (kolom Aksi tabel), bukan tombol teks. `label` tetap dipakai sbg teks aksesibel (aria-label/tooltip). */
		triggerIcon?: string;
		hidden?: Record<string, string>;
		openInitially?: boolean;
		/** Isian tambahan di dalam dialog (mis. form penerimaan). */
		children?: Snippet<[{ errors: Record<string, string> }]>;
	} = $props();

	let dlg = $state<HTMLDialogElement>();
	let busy = $state(false);
	let message = $state<string | null>(null);
	let code = $state<string | null>(null);
	let errors = $state<Record<string, string>>({});

	function open() {
		message = null;
		code = null;
		errors = {};
		dlg?.showModal();
	}
	function close() {
		if (!busy) dlg?.close();
	}
	$effect(() => {
		// svelte-ignore state_referenced_locally
		if (openInitially && dlg && !dlg.open) dlg.showModal();
	});
</script>

{#if triggerIcon}
	<button type="button" class="action-link" class:danger={(triggerVariant ?? variant) === 'danger'} aria-label={label} title={label} onclick={open}>
		<Icon name={triggerIcon} size={18} />
	</button>
{:else}
	<Button variant={triggerVariant ?? variant} onclick={open}>{label}</Button>
{/if}

<dialog bind:this={dlg} aria-labelledby="dlg-{name}" oncancel={(e) => busy && e.preventDefault()}>
	<form
		method="POST"
		{action}
		use:enhance={() => {
			busy = true;
			message = null;
			code = null;
			errors = {};
			return async ({ result, update }) => {
				busy = false;
				if (result.type === 'failure') {
					const d = (result.data ?? {}) as { message?: string; code?: string; fields?: { field: string; message: string }[] };
					message = d.message ?? 'Aksi gagal. Coba lagi.';
					code = d.code ?? null;
					errors = Object.fromEntries((d.fields ?? []).map((f) => [f.field, f.message]));
					return;
				}
				dlg?.close();
				await update();
			};
		}}
	>
		<h2 id="dlg-{name}">{title}</h2>
		{#if description}<p class="desc">{description}</p>{/if}
		{#each Object.entries(hidden) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
		{#if message}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{message}</span></p>
			{#if code === 'stale_version'}
				<!-- TODO(design): teks tombol muat ulang untuk 409 stale_version belum ada di DESIGN.md. -->
				<div class="reload">
					<Button
						variant="secondary"
						onclick={async () => {
							dlg?.close();
							await invalidateAll();
						}}>Muat ulang data</Button
					>
				</div>
			{/if}
		{/if}
		{#if children}<div class="body">{@render children({ errors })}</div>{/if}
		<div class="foot">
			<Button variant="secondary" onclick={close} disabled={busy}>Batal</Button>
			<Button type="submit" {variant} {busy}>{confirmLabel}</Button>
		</div>
	</form>
</dialog>

<style>
	dialog {
		width: min(560px, calc(100vw - 32px));
		max-height: calc(100vh - 32px);
		overflow-y: auto;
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
	.reload {
		display: flex;
	}
</style>
