<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import './form.css';

	// Dialog aksi tulis (modul keuangan): form action SvelteKit di dalam <dialog>.
	// - Tombol terkunci selama proses (anti ketukan ganda); `Idempotency-Key` baru tiap dialog dibuka
	//   dan tiap isian berubah / setelah galat definitif dari server (kunci sama dipakai ulang hanya
	//   untuk percobaan ulang tanpa perubahan, mis. galat jaringan).
	// - Galat server tampil di banner dalam dialog; galat field dari `fields` di bawah field terkait.
	// - Sukses → dialog tertutup dan data halaman dimuat ulang dari server.
	// - `secondary`: tombol kedua (mis. Pratinjau/Periksa) yang menjalankan action lain tanpa menutup
	//   dialog; hasil `data` action itu diberikan ke isi dialog lewat `extra`.
	let {
		title,
		description,
		action,
		confirmLabel,
		variant = 'primary',
		hidden = {},
		trigger,
		secondary,
		confirmDisabled = false,
		children,
		footerExtra
	}: {
		title: string;
		description?: string;
		/** Nama form action, mis. "?/void". */
		action: string;
		confirmLabel: string;
		variant?: 'primary' | 'secondary' | 'danger';
		hidden?: Record<string, string>;
		/** Bila diisi, komponen merender tombol pemicu sendiri. */
		trigger?: {
			label: string;
			variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
			link?: boolean;
			ariaLabel?: string;
			/** `link` + `icon` diisi → pemicu jadi ikon-saja (kolom Aksi tabel), bukan teks. `label`/`ariaLabel` tetap dipakai sbg teks aksesibel. */
			icon?: string;
		};
		secondary?: { label: string; action: string };
		confirmDisabled?: boolean;
		children?: Snippet<[{ errors: Record<string, string>; busy: boolean; extra: Record<string, unknown> | null; clearExtra: () => void }]>;
		footerExtra?: Snippet;
	} = $props();

	const uid = $props.id();
	let dlg = $state<HTMLDialogElement>();
	let busy = $state(false);
	let message = $state<string | null>(null);
	let stale = $state(false);
	let errors = $state<Record<string, string>>({});
	let extra = $state<Record<string, unknown> | null>(null);
	let idem = $state(crypto.randomUUID());

	export function open() {
		message = null;
		stale = false;
		errors = {};
		extra = null;
		idem = crypto.randomUUID();
		dlg?.showModal();
	}
	/** "?/nama" + query halaman saat ini (tab, saringan) agar sukses tidak mengalihkan ke URL tanpa query. */
	function target(a: string): string {
		const u = new URLSearchParams(page.url.searchParams.toString());
		for (const k of [...u.keys()]) if (k.startsWith('/')) u.delete(k);
		const name = a.startsWith('?') ? a.slice(1) : a;
		const q = u.toString();
		return '?' + (q ? q + '&' : '') + name;
	}
	function close() {
		if (!busy) dlg?.close();
	}
</script>

{#if trigger}
	{#if trigger.link && trigger.icon}
		<button type="button" class="action-link" class:danger={trigger.variant === 'danger'} aria-label={trigger.ariaLabel ?? trigger.label} title={trigger.ariaLabel ?? trigger.label} onclick={open}>
			<Icon name={trigger.icon} size={18} />
		</button>
	{:else if trigger.link}
		<button type="button" class="kf-linkbtn" class:danger={trigger.variant === 'danger'} aria-label={trigger.ariaLabel} onclick={open}>{trigger.label}</button>
	{:else}
		<Button variant={trigger.variant ?? variant} onclick={open}>{trigger.label}</Button>
	{/if}
{/if}

<dialog bind:this={dlg} aria-labelledby="{uid}-t" oncancel={(e) => busy && e.preventDefault()}>
	<form
		method="POST"
		action={target(action)}
		novalidate
		oninput={() => (idem = crypto.randomUUID())}
		use:enhance={({ submitter }) => {
			const isSecondary = submitter?.dataset.kind === 'secondary';
			busy = true;
			message = null;
			stale = false;
			errors = {};
			return async ({ result, update }) => {
				busy = false;
				if (result.type === 'failure' || result.type === 'error') {
					const d = (result.type === 'failure' ? (result.data ?? {}) : { message: result.error.message }) as {
						message?: string;
						code?: string;
						fields?: Record<string, string>;
					};
					message = d.message ?? 'Aksi gagal. Coba lagi.';
					stale = d.code === 'stale_version';
					errors = d.fields ?? {};
					if (d.code !== 'network') idem = crypto.randomUUID();
					await tick();
					dlg?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
					return;
				}
				if (isSecondary && result.type === 'success') {
					extra = (result.data ?? {}) as Record<string, unknown>;
					return;
				}
				dlg?.close();
				await update();
			};
		}}
	>
		<h2 id="{uid}-t">{title}</h2>
		{#if description}<p class="desc">{description}</p>{/if}
		<input type="hidden" name="idem" value={idem} />
		{#each Object.entries(hidden) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
		{#if message}
			<p class="banner danger" role="alert">
				<Icon name="circle-alert" size={20} />
				<span>{message}{#if stale} <button type="button" class="kf-linkbtn" onclick={() => location.reload()}>Muat ulang</button>{/if}</span>
			</p>
		{/if}
		{#if children}<div class="body">{@render children({ errors, busy, extra, clearExtra: () => (extra = null) })}</div>{/if}
		<div class="foot">
			<Button variant="secondary" onclick={close} disabled={busy}>Batal</Button>
			{#if secondary}
				<button class="sec" type="submit" formaction={target(secondary.action)} data-kind="secondary" disabled={busy} formnovalidate>{secondary.label}</button>
			{/if}
			{#if footerExtra}{@render footerExtra()}{/if}
			<Button type="submit" {variant} {busy} disabled={confirmDisabled}>{confirmLabel}</Button>
		</div>
	</form>
</dialog>

<style>
	dialog {
		width: min(560px, calc(100vw - 32px));
		max-height: calc(100vh - 32px);
		padding: 20px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		text-align: left;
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
		font: 400 14px/20px var(--font-sans);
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
	.sec {
		min-height: var(--size-control);
		padding: 0 16px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		cursor: pointer;
	}
	.sec:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>
