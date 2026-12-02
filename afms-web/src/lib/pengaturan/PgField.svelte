<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	export interface Option {
		value: string;
		label: string;
	}

	let {
		label,
		name,
		kind = 'text',
		value = '',
		checked = false,
		options = [],
		error,
		hint,
		required = false,
		readonly = false,
		disabled = false,
		rows = 3,
		inputmode,
		autocomplete,
		placeholder,
		suffix,
		oninput
	}: {
		label: string;
		name: string;
		kind?: 'text' | 'textarea' | 'select' | 'checkbox' | 'time' | 'date' | 'password' | 'email' | 'tel';
		value?: string;
		checked?: boolean;
		options?: Option[];
		/** Pesan galat persis dari dokumen/API; tampil di bawah field dengan ikon (bukan hanya warna). */
		error?: string;
		hint?: string;
		required?: boolean;
		readonly?: boolean;
		disabled?: boolean;
		rows?: number;
		inputmode?: 'text' | 'decimal' | 'numeric' | 'tel' | 'email';
		autocomplete?: AutoFill;
		placeholder?: string;
		/** Satuan di kanan kolom (mis. "kg", "%"). */
		suffix?: string;
		oninput?: (e: Event) => void;
	} = $props();

	const uid = $props.id();
	const invalid = $derived(error ? 'true' : undefined);
	const describedby = $derived([error ? `${uid}-err` : '', hint ? `${uid}-hint` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="field" class:check={kind === 'checkbox'}>
	{#if kind === 'checkbox'}
		<label class="cb" for={uid}>
			<input id={uid} type="checkbox" {name} {checked} {disabled} aria-invalid={invalid} aria-describedby={describedby} {oninput} />
			<span>{label}</span>
		</label>
	{:else}
		<label for={uid}>{label}{#if required}<span class="req" aria-hidden="true"> *</span>{/if}</label>
		{#if kind === 'textarea'}
			<textarea id={uid} {name} {rows} {value} {readonly} {disabled} {placeholder} class:invalid={!!error} aria-invalid={invalid} aria-describedby={describedby} {oninput}></textarea>
		{:else if kind === 'select'}
			<select id={uid} {name} {disabled} class:invalid={!!error} aria-invalid={invalid} aria-describedby={describedby} {oninput}>
				{#each options as o (o.value)}<option value={o.value} selected={o.value === value}>{o.label}</option>{/each}
			</select>
		{:else}
			<div class="ctl" class:invalid={!!error}>
				<input id={uid} {name} type={kind} {value} {readonly} {disabled} {inputmode} {autocomplete} {placeholder} aria-invalid={invalid} aria-describedby={describedby} {oninput} />
				{#if suffix}<span class="suffix">{suffix}</span>{/if}
			</div>
		{/if}
	{/if}
	{#if hint}<p class="hint" id="{uid}-hint">{hint}</p>{/if}
	{#if error}<p class="err" id="{uid}-err" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>{/if}
</div>

<style>
	.field {
		display: grid;
		gap: 6px;
		align-content: start;
		min-width: 0;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.req {
		color: var(--color-danger);
	}
	.ctl,
	select,
	textarea {
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
	}
	.ctl {
		display: flex;
		align-items: center;
		min-height: var(--size-control);
	}
	.ctl:focus-within,
	select:focus,
	textarea:focus {
		outline: 2px solid var(--color-brand-600);
		border-color: var(--color-brand-600);
	}
	.invalid {
		border: 2px solid var(--color-danger);
	}
	input[type='text'],
	input[type='time'],
	input[type='date'],
	input[type='email'],
	input[type='tel'],
	input[type='password'] {
		flex: 1;
		min-width: 0;
		height: 38px;
		padding: 0 12px;
		border: 0;
		background: transparent;
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
	}
	input:focus {
		outline: none;
	}
	input:disabled,
	input[readonly],
	select:disabled,
	textarea:disabled,
	textarea[readonly] {
		background: var(--color-surface-muted);
	}
	select {
		min-height: var(--size-control);
		padding: 0 10px;
		font: 400 15px/20px var(--font-sans);
	}
	textarea {
		padding: 8px 12px;
		font: 400 15px/22px var(--font-sans);
		resize: vertical;
	}
	.suffix {
		padding: 0 12px;
		color: var(--color-text-secondary);
		font: 400 14px/20px var(--font-sans);
	}
	.cb {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		cursor: pointer;
	}
	.cb input {
		width: 20px;
		height: 20px;
		accent-color: var(--color-brand-600);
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
