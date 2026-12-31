<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		variant = 'primary',
		type = 'button',
		href,
		file = false,
		busy = false,
		disabled = false,
		form,
		block = false,
		icon,
		onclick,
		children
	}: {
		variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
		type?: 'button' | 'submit';
		href?: string;
		/**
		 * Tautan ke berkas dari endpoint server (+server.ts, mis. PDF): dibuka di tab baru sebagai navigasi biasa.
		 * Tanpa ini router SvelteKit mencoba memuat rute sebagai halaman (…/__data.json) dan menampilkan 404.
		 */
		file?: boolean;
		/** Proses berjalan: tombol dikunci dan menampilkan indikator (cegah ketukan ganda). */
		busy?: boolean;
		disabled?: boolean;
		/** ID form lain yang dikirim tombol ini (atribut `form`). */
		form?: string;
		block?: boolean;
		/** Opsional: nama ikon (lucide, lihat ui/icons.ts) ditampilkan di depan teks tombol. Dekoratif — teks tombol tetap wajib menjelaskan aksinya. */
		icon?: string;
		onclick?: (e: MouseEvent) => void;
		children: Snippet;
	} = $props();
</script>

{#if href}
	<a class="btn {variant}" class:block {href} target={file ? '_blank' : undefined} rel={file ? 'noopener' : undefined} data-sveltekit-reload={file ? '' : undefined}>
		{#if icon}<Icon name={icon} size={18} />{/if}
		{@render children()}
	</a>
{:else}
	<button class="btn {variant}" class:block {type} {form} disabled={disabled || busy} aria-busy={busy} {onclick}>
		{#if busy}<span class="spin"><Icon name="loader-circle" size={18} /></span>{:else if icon}<Icon name={icon} size={18} />{/if}
		{@render children()}
	</button>
{/if}

<style>
	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		min-height: var(--size-control);
		padding: 0 16px;
		border: var(--border-width) solid transparent;
		border-radius: var(--radius-control);
		font: 700 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
		white-space: nowrap;
	}
	.block {
		width: 100%;
	}
	.primary {
		background: var(--gradient-primary);
		color: var(--color-on-brand);
		box-shadow: var(--shadow-primary);
	}
	.primary:hover:not(:disabled) {
		background: var(--gradient-primary-hover);
	}
	.secondary {
		background: var(--color-surface);
		color: var(--color-text);
		border-color: var(--color-text-strong);
	}
	.secondary:hover:not(:disabled) {
		background: var(--color-brand-tint);
		border-color: var(--color-brand-700);
		color: var(--color-brand-700);
	}
	.ghost:hover:not(:disabled) {
		background: var(--color-brand-tint);
	}
	.ghost {
		background: transparent;
		color: var(--color-brand-700);
	}
	.danger {
		background: var(--color-danger-solid);
		color: var(--color-on-brand);
	}
	.btn:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}
	.btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
		box-shadow: none;
	}
	.spin {
		display: inline-flex;
		animation: spin 0.9s linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.spin {
			animation: none;
		}
	}
</style>
