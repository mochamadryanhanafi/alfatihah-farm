<script lang="ts">
	import Icon from './Icon.svelte';

	let {
		label,
		name,
		type = 'text',
		value = $bindable(''),
		error,
		autocomplete,
		inputmode,
		required = false,
		reveal = false
	}: {
		label: string;
		name: string;
		type?: 'text' | 'email' | 'password';
		value?: string;
		/** Pesan galat persis dari API/dokumen; tampil di bawah field dengan ikon (bukan hanya warna). */
		error?: string;
		autocomplete?: AutoFill;
		inputmode?: 'numeric' | 'email' | 'tel';
		required?: boolean;
		/** Tombol lihat/sembunyikan (untuk password). */
		reveal?: boolean;
	} = $props();

	const uid = $props.id();
	let shown = $state(false);
	const actualType = $derived(reveal && shown ? 'text' : type);
</script>

<div class="field">
	<label for={uid}>{label}</label>
	<div class="control" class:invalid={!!error}>
		<input id={uid} {name} type={actualType} bind:value {autocomplete} {inputmode} {required} aria-invalid={error ? 'true' : undefined} aria-describedby={error ? `${uid}-err` : undefined} />
		{#if reveal}
			<button type="button" class="reveal" onclick={() => (shown = !shown)} aria-label={shown ? 'Sembunyikan password' : 'Tampilkan password'} aria-pressed={shown}>
				<Icon name={shown ? 'eye-off' : 'eye'} />
			</button>
		{/if}
	</div>
	{#if error}
		<p class="err" id="{uid}-err" role="alert"><Icon name="circle-alert" size={16} /> {error}</p>
	{/if}
</div>

<style>
	.field {
		display: grid;
		/* minmax(0, …): lebar bawaan <input> tidak boleh memaksa kolom melebar (luapan di layar 320px). */
		grid-template-columns: minmax(0, 1fr);
		gap: 6px;
	}
	label {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.control {
		display: flex;
		align-items: center;
		min-height: var(--size-control);
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.control:focus-within {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 0;
		border-color: var(--color-brand-600);
	}
	.control.invalid {
		border: 2px solid var(--color-danger);
	}
	input {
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
	.reveal {
		display: grid;
		place-items: center;
		width: 40px;
		height: 38px;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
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
