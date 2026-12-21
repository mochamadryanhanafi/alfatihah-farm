<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';

	let {
		label,
		name,
		accept,
		error,
		hint,
		required = false,
		disabled = false,
		onchange,
		transform
	}: {
		label: string;
		name: string;
		accept?: string;
		/** Pesan galat persis dari dokumen/API; tampil dengan ikon (bukan hanya warna). */
		error?: string;
		hint?: string;
		required?: boolean;
		disabled?: boolean;
		onchange?: (file: File | null) => void;
		/** Mengganti berkas terpilih sebelum dikirim (mis. WebP → PNG); hasilnya ditaruh kembali di input. */
		transform?: (file: File) => Promise<File>;
	} = $props();

	async function picked(input: HTMLInputElement) {
		let file = input.files?.[0] ?? null;
		if (file && transform) {
			const next = await transform(file);
			if (next !== file && typeof DataTransfer === 'function') {
				const dt = new DataTransfer();
				dt.items.add(next);
				input.files = dt.files;
				file = next;
			}
		}
		onchange?.(file);
	}

	const uid = $props.id();
	const invalid = $derived(error ? 'true' : undefined);
	const describedby = $derived([error ? `${uid}-err` : '', hint ? `${uid}-hint` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="field">
	<label for={uid}>{label}{#if required}<span class="req" aria-hidden="true"> *</span>{/if}</label>
	<input id={uid} type="file" {name} {accept} {disabled} class:invalid={!!error} aria-invalid={invalid} aria-describedby={describedby} onchange={(e) => picked(e.currentTarget as HTMLInputElement)} />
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
	input[type='file'] {
		min-height: var(--size-control);
		padding: 6px 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: 400 14px/20px var(--font-sans);
	}
	input.invalid {
		border: 2px solid var(--color-danger);
	}
	input:focus-visible {
		outline: 2px solid var(--color-brand-600);
	}
	.hint,
	.err {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
	}
	.hint {
		color: var(--color-text-secondary);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		color: var(--color-danger);
	}
</style>
