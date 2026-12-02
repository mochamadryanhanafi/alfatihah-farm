<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';

	let {
		label,
		error,
		hint,
		children
	}: {
		label: string;
		error?: string;
		hint?: string;
		/** Menerima id kontrol agar label & pesan galat tersambung. */
		children: Snippet<[{ id: string; describedby: string | undefined; invalid: boolean }]>;
	} = $props();

	const uid = $props.id();
	const describedby = $derived(error ? `${uid}-err` : hint ? `${uid}-hint` : undefined);
</script>

<div class="field">
	<label for={uid}>{label}</label>
	{@render children({ id: uid, describedby, invalid: Boolean(error) })}
	{#if hint && !error}<p class="hint" id="{uid}-hint">{hint}</p>{/if}
	{#if error}<p class="err" id="{uid}-err" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.field {
		display: grid;
		gap: 6px;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	/* Kontrol isian: beri class="kf-in" pada input/select/textarea di dalam snippet. */
	.field :global(.kf-in) {
		min-height: var(--size-control);
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
	}
	.field :global(textarea.kf-in) {
		padding: 8px 12px;
		min-height: 80px;
		resize: vertical;
	}
	.field :global(.kf-in:focus-visible) {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 0;
	}
	.field :global(.kf-in[aria-invalid='true']) {
		border: 2px solid var(--color-danger);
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
