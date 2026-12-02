<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { tick } from 'svelte';
	import type { ItemValues } from '../createforms';
	import type { FormErrors } from '../formkit';
	import { ITEM_STATUS_LABEL } from '../labels';
	import type { Lookup } from '../types';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Field from './Field.svelte';

	// Formulir Item Stok (AFMS-305): dipakai oleh Item Baru (`feed/new`) dan Ubah Item (`feed/[id]/edit`).
	let {
		mode,
		values,
		categories,
		suppliers,
		idem,
		cancelHref,
		version,
		showPrice = false,
		lockedPrice,
		form
	}: {
		mode: 'create' | 'edit';
		values: ItemValues;
		categories: Lookup[];
		suppliers: Lookup[];
		idem: string;
		cancelHref: string;
		version?: number;
		/** 💰 Harga terakhir (hanya Item Baru dan hanya untuk peran yang menerima field uang). */
		showPrice?: boolean;
		/** 💰 Nilai Harga terakhir terkunci pada Ubah Item (hanya bila server mengirimnya). */
		lockedPrice?: string;
		form?: { values?: ItemValues; errors?: FormErrors; banner?: string; extra?: string[]; reload?: boolean } | null;
	} = $props();

	// svelte-ignore state_referenced_locally
	let key = $state(idem);
	let busy = $state(false);
	const errors: FormErrors = $derived((form?.errors ?? {}) as FormErrors);
	const v: ItemValues = $derived((form?.values ?? values) as ItemValues);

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

<form method="POST" use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={key} />
	{#if version !== undefined}<input type="hidden" name="version" value={version} />{/if}

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{form.banner}{#each form.extra ?? [] as m (m)}<br />{m}{/each}
				{#if form.reload}<br /><button type="button" class="link-btn" onclick={() => invalidateAll()}>Muat ulang data item</button>{/if}
			</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Data Item</h2>
		<div class="grid">
			<div class="wide">
				<Field label="Nama Item" error={errors.name}>
					{#snippet children(a)}<input id={a.id} name="name" type="text" maxlength="80" autocomplete="off" value={v.name} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			</div>
			<Field label="Kategori" error={errors.category_id}>
				{#snippet children(a)}
					<select id={a.id} name="category_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih kategori</option>
						{#each categories as c (c.id)}<option value={c.id} selected={c.id === v.category_id}>{c.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Supplier Bawaan (opsional)" error={errors.default_supplier_id}>
				{#snippet children(a)}
					<select id={a.id} name="default_supplier_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Tanpa supplier</option>
						{#each suppliers as s (s.id)}<option value={s.id} selected={s.id === v.default_supplier_id}>{s.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Satuan" error={errors.unit} hint={mode === 'edit' ? 'Satuan tidak dapat diubah bila item sudah punya transaksi.' : 'Contoh: kg, ml, botol, pcs.'}>
				{#snippet children(a)}<input id={a.id} name="unit" type="text" maxlength="10" autocomplete="off" value={v.unit} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Stok Minimum" error={errors.min_qty}>
				{#snippet children(a)}<input id={a.id} name="min_qty" type="text" inputmode="decimal" autocomplete="off" value={v.min_qty} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Satuan Kemasan (opsional)" error={errors.package_unit} hint="Contoh: karung.">
				{#snippet children(a)}<input id={a.id} name="package_unit" type="text" maxlength="10" autocomplete="off" value={v.package_unit} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Isi per Kemasan" error={errors.package_size_qty} hint="Dalam satuan dasar. Wajib bila satuan kemasan diisi.">
				{#snippet children(a)}<input id={a.id} name="package_size_qty" type="text" inputmode="decimal" autocomplete="off" value={v.package_size_qty} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			{#if showPrice && mode === 'create'}
				<Field label="Harga Terakhir (Rp, opsional)" error={errors.last_price} hint="Hanya menjadi bawaan harga di form Pembelian. Tidak menambah stok.">
					{#snippet children(a)}<input id={a.id} name="last_price" type="text" inputmode="numeric" autocomplete="off" value={v.last_price} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{:else if lockedPrice !== undefined}
				<Field label="Harga Terakhir" hint="Harga terakhir mengikuti pembelian terbaru.">
					{#snippet children(a)}<input id={a.id} type="text" value={lockedPrice} readonly aria-describedby={a.describedby} />{/snippet}
				</Field>
			{/if}
			<Field label="Status" error={errors.status}>
				{#snippet children(a)}
					<select id={a.id} name="status" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						{#each Object.entries(ITEM_STATUS_LABEL) as [k, text] (k)}<option value={k} selected={k === v.status}>{text}</option>{/each}
					</select>
				{/snippet}
			</Field>
		</div>
		<p class="note">Mendaftarkan item tidak menambah stok. Kode item dibuat server. Kategori baru dikelola lewat web (Master Data).</p>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>{mode === 'create' ? 'Simpan Item' : 'Simpan Perubahan'}</Button>
		<Button variant="secondary" href={cancelHref}>Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 800px;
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
	.note {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.link-btn {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		text-decoration: underline;
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
