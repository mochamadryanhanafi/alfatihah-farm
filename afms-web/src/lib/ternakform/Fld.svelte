<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Label + kontrol + galat per field (ikon + teks, bukan hanya warna). Kontrol memakai `id`/`describedby`/`invalid` dari snippet.
	let {
		label,
		error,
		hint,
		required = false,
		wide = false,
		children
	}: {
		label: string;
		error?: string;
		hint?: string;
		required?: boolean;
		wide?: boolean;
		children: Snippet<[{ id: string; describedby: string | undefined; invalid: 'true' | undefined }]>;
	} = $props();
	const uid = $props.id();
	const describedby = $derived([error ? `${uid}-e` : '', hint ? `${uid}-h` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="f" class:wide>
	<label for="{uid}-c">{label}{#if required}<span class="req" aria-hidden="true"> *</span>{/if}</label>
	{@render children({ id: `${uid}-c`, describedby, invalid: error ? 'true' : undefined })}
	{#if hint}<p class="hint" id="{uid}-h">{hint}</p>{/if}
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
	.req {
		color: var(--color-danger);
	}
	.f :global(input:not([type='checkbox']):not([type='radio']):not([type='file'])),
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
	.f :global(input[type='file']) {
		min-height: var(--size-control);
		padding: 6px 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
		width: 100%;
		box-sizing: border-box;
	}
	.f :global(textarea) {
		padding: 10px;
		resize: vertical;
	}
	.f :global([aria-invalid='true']) {
		border-color: var(--color-danger);
	}
	.f :global(input[readonly]) {
		background: var(--color-surface-muted);
	}
	.hint {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
</style>
