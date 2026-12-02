<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import { PARTNER_SCHEME_LABEL } from './labels';
	import { partnerFieldErrors, type PartnerValues } from './partner-form';
	import Field from './ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import './ui/form.css';

	// Formulir Mitra: 3 seksi — Identitas Mitra · Skema Pembayaran · Rekening Bank (DESIGN.md §10.1).
	let {
		values,
		result,
		idem,
		hidden = {},
		cancelHref,
		schemeNote
	}: {
		values: PartnerValues;
		result?: { values?: Record<string, string>; fields?: Record<string, string>; message?: string; code?: string } | null;
		idem?: string;
		hidden?: Record<string, string>;
		cancelHref: string;
		/** Catatan di bawah Skema (mis. tak bisa diubah selama ada kontrak aktif). */
		schemeNote?: string;
	} = $props();

	const v = $derived((result?.values as PartnerValues | undefined) ?? values);
	const err = $derived(partnerFieldErrors(result?.fields ?? {}));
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
</script>

<form method="POST" use:enhance={onSubmit} oninput={() => idem !== undefined && (key = crypto.randomUUID())} novalidate>
	{#if idem !== undefined}<input type="hidden" name="idem" value={key} />{/if}
	{#each Object.entries(hidden) as [k, val] (k)}<input type="hidden" name={k} value={val} />{/each}

	{#if result?.message}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>{result.message}{#if result.code === 'stale_version'} <button type="button" class="kf-linkbtn" onclick={() => location.reload()}>Muat ulang</button>{/if}</span>
		</p>
	{/if}

	<Card>
		<h2 class="kf-sec">Identitas Mitra</h2>
		<div class="kf-grid two">
			<Field label="Nama Mitra" error={err.name}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="name" type="text" autocomplete="off" value={v.name} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Nama PIC" optional error={err.pic_name}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="pic_name" type="text" autocomplete="off" value={v.pic_name} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Telepon" optional error={err.phone} hint="8–15 digit">
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="phone" type="text" inputmode="tel" autocomplete="off" value={v.phone} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Email" optional error={err.email}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="email" type="text" inputmode="email" autocomplete="off" value={v.email} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Alamat" optional wide error={err.address}>
				{#snippet children(a)}
					<textarea class="kf-textarea" id={a.id} name="address" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>{v.address}</textarea>
				{/snippet}
			</Field>
			<Field label="Catatan" optional wide error={err.notes}>
				{#snippet children(a)}
					<textarea class="kf-textarea" id={a.id} name="notes" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>{v.notes}</textarea>
				{/snippet}
			</Field>
		</div>
	</Card>

	<Card>
		<h2 class="kf-sec">Skema Pembayaran</h2>
		<div class="kf-grid two">
			<Field label="Skema" error={err.scheme} hint={schemeNote}>
				{#snippet children(a)}
					<select class="kf-select" id={a.id} name="scheme" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
						<option value="">Pilih skema</option>
						{#each Object.entries(PARTNER_SCHEME_LABEL) as [k, l] (k)}
							<option value={k} selected={k === v.scheme}>{l}</option>
						{/each}
					</select>
				{/snippet}
			</Field>
		</div>
	</Card>

	<Card>
		<h2 class="kf-sec">Rekening Bank <span class="opt">(opsional)</span></h2>
		<div class="kf-grid two">
			<Field label="Nama Bank" error={err.bank_name}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="bank_name" type="text" autocomplete="off" value={v.bank_name} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Nomor Rekening" error={err.account_number}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="account_number" type="text" inputmode="numeric" autocomplete="off" value={v.account_number} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Atas Nama" wide error={err.account_holder}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="account_holder" type="text" autocomplete="off" value={v.account_holder} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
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
	.opt {
		font-weight: 400;
		letter-spacing: 0;
		text-transform: none;
		color: var(--color-text-secondary);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
