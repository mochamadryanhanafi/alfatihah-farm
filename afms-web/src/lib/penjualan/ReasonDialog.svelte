<script lang="ts">
	import ActionDialog from './ActionDialog.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Dialog konfirmasi aksi berisiko (void/batal) dengan alasan wajib (07 §5.1: 5–500 karakter, divalidasi API,
	// galat tampil di bawah kolom). `version` ikut terkirim bila dokumen punya `version`.
	let {
		name,
		label,
		title,
		description,
		action,
		confirmLabel,
		version,
		variant = 'danger',
		triggerVariant = 'danger',
		reasonLabel = 'Alasan'
	}: {
		name: string;
		label: string;
		title: string;
		description?: string;
		action: string;
		confirmLabel: string;
		version?: number;
		variant?: 'primary' | 'secondary' | 'danger';
		triggerVariant?: 'primary' | 'secondary' | 'ghost' | 'danger';
		reasonLabel?: string;
	} = $props();

	const hidden = $derived<Record<string, string>>(version === undefined ? {} : { version: String(version) });
</script>

<ActionDialog {name} {label} {title} {description} {action} {confirmLabel} {variant} {triggerVariant} {hidden}>
	{#snippet children({ errors })}
		<div class="field">
			<label for="reason-{name}">{reasonLabel}</label>
			<textarea
				id="reason-{name}"
				name="reason"
				rows="3"
				{@attach (el) => {
					if (errors.reason) el.focus();
				}}
				aria-invalid={errors.reason ? 'true' : undefined}
				aria-describedby={errors.reason ? `reason-err-${name}` : undefined}
			></textarea>
			{#if errors.reason}
				<p class="err" id="reason-err-{name}" role="alert"><Icon name="circle-alert" size={16} /> {errors.reason}</p>
			{/if}
		</div>
	{/snippet}
</ActionDialog>

<style>
	.field {
		display: grid;
		gap: 6px;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	textarea {
		padding: 8px 12px;
		min-height: 88px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
		resize: vertical;
	}
	textarea[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	textarea:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 0;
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
