<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	// Field formulir Gudang: label + kontrol + galat (ikon + teks, bukan hanya warna) dengan aria-invalid.
	// Galat ditampilkan persis dari server/kontrak; fokus ke galat pertama diurus pemanggil (`[aria-invalid="true"]`).
	type Opt = { value: string; label: string; disabled?: boolean };
	let {
		name,
		label,
		type = 'text',
		value = $bindable(''),
		error,
		hint,
		options = [],
		placeholder,
		optional = false,
		inputmode,
		rows = 2,
		min,
		max,
		suffix,
		oninput,
		wide = false
	}: {
		name: string;
		label: string;
		type?: 'text' | 'date' | 'select' | 'textarea';
		value?: string;
		error?: string;
		hint?: string;
		options?: Opt[];
		placeholder?: string;
		optional?: boolean;
		inputmode?: 'decimal' | 'numeric' | 'text';
		rows?: number;
		min?: string;
		max?: string;
		suffix?: string;
		oninput?: () => void;
		wide?: boolean;
	} = $props();

	const uid = $props.id();
	const describedby = $derived([error ? `${uid}-e` : '', hint ? `${uid}-h` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="gf" class:wide>
	<label for="{uid}-c">{label}{#if optional}<span class="opt"> (opsional)</span>{/if}</label>
	<div class="ctl">
		{#if type === 'select'}
			<select id="{uid}-c" {name} bind:value class:bad={!!error} aria-invalid={error ? 'true' : undefined} aria-describedby={describedby} {oninput} onchange={oninput}>
				{#each options as o (o.value)}<option value={o.value} disabled={o.disabled}>{o.label}</option>{/each}
			</select>
		{:else if type === 'textarea'}
			<textarea id="{uid}-c" {name} {rows} bind:value class:bad={!!error} aria-invalid={error ? 'true' : undefined} aria-describedby={describedby} {placeholder} {oninput}></textarea>
		{:else}
			<input id="{uid}-c" {name} {type} {inputmode} {min} {max} {placeholder} autocomplete="off" bind:value class:bad={!!error} aria-invalid={error ? 'true' : undefined} aria-describedby={describedby} {oninput} />
		{/if}
		{#if suffix}<span class="suf">{suffix}</span>{/if}
	</div>
	{#if hint}<p class="hint" id="{uid}-h">{hint}</p>{/if}
	{#if error}<p class="err" id="{uid}-e" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.gf {
		display: grid;
		gap: 4px;
		align-content: start;
		min-width: 0;
	}
	label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.opt {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.ctl {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	input,
	select,
	textarea {
		flex: 1;
		min-width: 0;
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text);
	}
	textarea {
		padding: 10px;
		resize: vertical;
	}
	.bad {
		border-color: var(--color-danger);
		border-width: 2px;
	}
	.suf {
		color: var(--color-text-secondary);
		font: 400 14px/20px var(--font-sans);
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
