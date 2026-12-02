<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { CUSTOMER_TYPE } from '../labels';
	import type { CustomerErrors, CustomerValues } from './customer-form';

	// Formulir Tambah/Ubah Customer (DESIGN.md §9.1: satu seksi Data Customer, 2 kolom). Semua galat field dari API tampil sekaligus.
	let {
		values,
		result,
		idem,
		version,
		cancelHref
	}: {
		values: CustomerValues;
		result?: { values?: CustomerValues; errors?: CustomerErrors; banner?: string; code?: string } | null;
		idem?: string;
		version?: number;
		cancelHref: string;
	} = $props();

	const v = $derived(result?.values ?? values);
	const errors = $derived(result?.errors ?? {});
	const uid = $props.id();
	// svelte-ignore state_referenced_locally
	let key = $state(idem ?? '');
	let busy = $state(false);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
	// Isian berubah → percobaan baru → kunci idempotensi baru (hanya Tambah Customer).
	const rotateKey = () => {
		if (idem !== undefined) key = crypto.randomUUID();
	};

	const text: { name: 'company' | 'phone' | 'whatsapp' | 'email' | 'tax_id'; label: string; mode?: 'tel' | 'email' }[] = [
		{ name: 'company', label: 'Perusahaan / Instansi' },
		{ name: 'phone', label: 'Nomor HP', mode: 'tel' },
		{ name: 'whatsapp', label: 'WhatsApp', mode: 'tel' },
		{ name: 'email', label: 'Email', mode: 'email' },
		{ name: 'tax_id', label: 'NPWP' }
	];
</script>

<form method="POST" use:enhance={onSubmit} oninput={rotateKey} novalidate>
	{#if idem !== undefined}<input type="hidden" name="idem" value={key} />{/if}
	{#if version !== undefined}<input type="hidden" name="version" value={version} />{/if}

	{#if result?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{result.banner}
				{#if result.code === 'stale_version'}<br /><a href="?">Muat ulang data customer</a>{/if}
			</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Data Customer</h2>
		<div class="grid">
			<div class="f">
				<label for="{uid}-name">Nama Customer</label>
				<input id="{uid}-name" name="name" value={v.name} maxlength="120" autocomplete="off" aria-invalid={errors.name ? 'true' : undefined} aria-describedby={errors.name ? `${uid}-name-e` : undefined} />
				{#if errors.name}<p class="err" id="{uid}-name-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.name}</p>{/if}
			</div>
			<div class="f">
				<label for="{uid}-type">Jenis</label>
				<select id="{uid}-type" name="type" aria-invalid={errors.type ? 'true' : undefined} aria-describedby={errors.type ? `${uid}-type-e` : undefined}>
					{#each Object.entries(CUSTOMER_TYPE) as [k, l] (k)}<option value={k} selected={v.type === k}>{l}</option>{/each}
				</select>
				{#if errors.type}<p class="err" id="{uid}-type-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.type}</p>{/if}
			</div>
			{#each text as t (t.name)}
				{@const e = errors[t.name]}
				<div class="f">
					<label for="{uid}-{t.name}">{t.label} <span class="opt">(opsional)</span></label>
					<input id="{uid}-{t.name}" name={t.name} value={v[t.name]} inputmode={t.mode} autocomplete="off" aria-invalid={e ? 'true' : undefined} aria-describedby={e ? `${uid}-${t.name}-e` : undefined} />
					{#if e}<p class="err" id="{uid}-{t.name}-e" role="alert"><Icon name="circle-alert" size={16} /> {e}</p>{/if}
				</div>
			{/each}
			<div class="f wide">
				<label for="{uid}-address">Alamat <span class="opt">(opsional)</span></label>
				<textarea id="{uid}-address" name="address" rows="2" aria-invalid={errors.address ? 'true' : undefined} aria-describedby={errors.address ? `${uid}-address-e` : undefined}>{v.address}</textarea>
				{#if errors.address}<p class="err" id="{uid}-address-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.address}</p>{/if}
			</div>
			<div class="f wide">
				<label for="{uid}-note">Catatan <span class="opt">(opsional)</span></label>
				<textarea id="{uid}-note" name="note" rows="2" aria-invalid={errors.note ? 'true' : undefined} aria-describedby={errors.note ? `${uid}-note-e` : undefined}>{v.note}</textarea>
				{#if errors.note}<p class="err" id="{uid}-note-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.note}</p>{/if}
			</div>
			<div class="f wide check">
				<label><input type="checkbox" name="is_active" checked={v.is_active} /> Customer aktif</label>
				{#if errors.is_active}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.is_active}</p>{/if}
			</div>
		</div>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan</Button>
		<Button variant="secondary" href={cancelHref}>Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 880px;
	}
	.banner {
		margin: 0;
	}
	.sec {
		margin: 0 0 16px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.opt {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
	.f {
		display: grid;
		gap: 4px;
		align-content: start;
	}
	label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	input:not([type='checkbox']),
	select,
	textarea {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text);
		width: 100%;
		min-width: 0;
	}
	textarea {
		padding: 10px;
		resize: vertical;
	}
	[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	.check label {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
	}
	.check input {
		width: 20px;
		height: 20px;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
