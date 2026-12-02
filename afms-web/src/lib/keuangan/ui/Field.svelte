<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import './form.css';

	// Satu field formulir: label + kontrol + teks bantu + galat (ikon + teks, bukan hanya warna).
	let {
		label,
		error,
		hint,
		optional = false,
		wide = false,
		children
	}: {
		label: string;
		error?: string;
		hint?: string;
		optional?: boolean;
		wide?: boolean;
		/** Kontrol: menerima id/aria untuk dipasang pada input. */
		children: Snippet<[{ id: string; invalid: boolean; describedby: string | undefined }]>;
	} = $props();

	const uid = $props.id();
	const describedby = $derived(error ? `${uid}-e` : hint ? `${uid}-h` : undefined);
</script>

<div class="f" class:wide>
	<label for={uid}>{label}{#if optional} <span class="opt">(opsional)</span>{/if}</label>
	{@render children({ id: uid, invalid: !!error, describedby })}
	{#if hint && !error}<p class="hint" id="{uid}-h">{hint}</p>{/if}
	{#if error}<p class="err" id="{uid}-e" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.f {
		display: grid;
		gap: 4px;
		align-content: start;
	}
	label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.opt {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.hint {
		margin: 0;
		font: 400 12px/16px var(--font-sans);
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
