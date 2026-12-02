<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Satu field formulir: label + kontrol + galat di bawahnya (ikon + teks, bukan hanya warna).
	// Kontrol menerima id & atribut aria dari snippet agar galat terbaca pembaca layar dan fokus bisa dipindah.
	let {
		label,
		error,
		optional = false,
		hint,
		wide = false,
		children
	}: {
		label: string;
		error?: string;
		optional?: boolean;
		hint?: string;
		wide?: boolean;
		children: Snippet<[{ id: string; invalid: 'true' | undefined; describedby: string | undefined }]>;
	} = $props();

	const uid = $props.id();
	const describedby = $derived(error ? `${uid}-e` : hint ? `${uid}-h` : undefined);
</script>

<div class="f" class:wide>
	<label for={uid}>{label}{#if optional} <span class="opt">(opsional)</span>{/if}</label>
	{@render children({ id: uid, invalid: error ? 'true' : undefined, describedby })}
	{#if hint && !error}<p class="hint" id="{uid}-h">{hint}</p>{/if}
	{#if error}<p class="err" id="{uid}-e" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.f {
		display: grid;
		gap: 4px;
		align-content: start;
		min-width: 0;
	}
	@media (min-width: 720px) {
		.wide {
			grid-column: 1 / -1;
		}
	}
	label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.opt,
	.hint {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.hint {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.f :global(input),
	.f :global(select),
	.f :global(textarea) {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text);
		width: 100%;
		box-sizing: border-box;
	}
	.f :global(textarea) {
		padding: 10px;
		resize: vertical;
	}
	.f :global([aria-invalid='true']) {
		border: 2px solid var(--color-danger);
	}
</style>
