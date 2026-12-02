<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import type { CostErrors, CostValues } from './form';
	import type { LookupItem } from './types';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Formulir Input/Ubah Biaya (DESIGN.md §10.2: seksi Data Biaya · Alokasi Biaya). Validasi dilakukan
	// server-side saat simpan (semua galat sekaligus) dan bekerja juga tanpa JS.
	let {
		values,
		result,
		categories,
		partners,
		lookupSample = false,
		idem,
		hidden = {},
		cancelHref
	}: {
		values: CostValues;
		result?: { values?: CostValues; errors?: CostErrors; banner?: string; extra?: string[] } | null;
		categories: LookupItem[];
		partners: LookupItem[];
		lookupSample?: boolean;
		/** Kunci idempotensi awal (hanya Input Biaya). */
		idem?: string;
		/** Field tersembunyi tetap (mis. `version`, `orig`). */
		hidden?: Record<string, string>;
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

	/** Isian berubah → percobaan baru → kunci idempotensi baru (kirim ulang tanpa ubah isian memakai kunci sama). */
	function rotateKey() {
		if (idem !== undefined) key = crypto.randomUUID();
	}

	const grouped = $derived(
		categories.reduce<Record<string, LookupItem[]>>((acc, c) => {
			(acc[c.sublabel ?? ''] ??= []).push(c);
			return acc;
		}, {})
	);
</script>

<form method="POST" use:enhance={onSubmit} oninput={rotateKey} novalidate>
	{#if idem !== undefined}<input type="hidden" name="idem" value={key} />{/if}
	{#each Object.entries(hidden) as [k, val] (k)}<input type="hidden" name={k} value={val} />{/each}

	{#if result?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{result.banner}
				{#each result.extra ?? [] as m (m)}<br />{m}{/each}
			</span>
		</p>
	{/if}
	{#if lookupSample}
		<p class="banner info" role="status">
			<Icon name="circle-alert" size={20} />
			<!-- TODO(design): teks catatan data contoh pada pilihan formulir -->
			<span>Daftar kategori/mitra di bawah adalah <strong>data contoh</strong> karena endpoint lookup belum tersedia di API.</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Data Biaya</h2>
		<div class="grid">
			<div class="f">
				<label for="{uid}-date">Tanggal</label>
				<input id="{uid}-date" name="date" type="date" value={v.date} aria-invalid={errors.date ? 'true' : undefined} aria-describedby={errors.date ? `${uid}-date-e` : undefined} class:bad={errors.date} />
				{#if errors.date}<p class="err" id="{uid}-date-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.date}</p>{/if}
			</div>
			<div class="f">
				<label for="{uid}-cat">Kategori</label>
				<select id="{uid}-cat" name="category_id" aria-invalid={errors.category_id ? 'true' : undefined} aria-describedby={errors.category_id ? `${uid}-cat-e` : undefined} class:bad={errors.category_id}>
					<option value="">Pilih kategori</option>
					{#each Object.entries(grouped) as [grp, items] (grp)}
						<optgroup label={grp || 'Lainnya'}>
							{#each items as c (c.id)}
								<option value={c.id} selected={c.id === v.category_id} disabled={c.disabled}>{c.label}</option>
							{/each}
						</optgroup>
					{/each}
				</select>
				{#if errors.category_id}<p class="err" id="{uid}-cat-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.category_id}</p>{/if}
			</div>
			<div class="f">
				<label for="{uid}-amt">Nominal (Rp)</label>
				<input id="{uid}-amt" name="amount" type="text" inputmode="numeric" autocomplete="off" placeholder="Contoh: 275000" value={v.amount} aria-invalid={errors.amount ? 'true' : undefined} aria-describedby={errors.amount ? `${uid}-amt-e` : undefined} class:bad={errors.amount} />
				{#if errors.amount}<p class="err" id="{uid}-amt-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.amount}</p>{/if}
			</div>
			<div class="f wide">
				<label for="{uid}-desc">Keterangan <span class="opt">(opsional, maksimal 200 karakter)</span></label>
				<textarea id="{uid}-desc" name="description" rows="2" aria-invalid={errors.description ? 'true' : undefined} aria-describedby={errors.description ? `${uid}-desc-e` : undefined} class:bad={errors.description}>{v.description}</textarea>
				{#if errors.description}<p class="err" id="{uid}-desc-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.description}</p>{/if}
			</div>
		</div>
	</Card>

	<Card>
		<h2 class="sec">Alokasi Biaya <span class="opt">(opsional)</span></h2>
		<!-- TODO(design): Farm, Kandang, Produk, Supplier (DESIGN.md §10.2) menunggu endpoint lookup; sementara Ternak (eartag) dan Mitra. Bila eartag diisi, server mengisi kandang & mitra dari data ternak. -->
		<div class="grid">
			<div class="f">
				<label for="{uid}-ear">Ternak (eartag)</label>
				<input id="{uid}-ear" name="eartag" type="text" autocomplete="off" placeholder="Contoh: DMB-0142" value={v.eartag} aria-invalid={errors.eartag ? 'true' : undefined} aria-describedby={errors.eartag ? `${uid}-ear-e` : undefined} class:bad={errors.eartag} />
				{#if errors.eartag}<p class="err" id="{uid}-ear-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.eartag}</p>{/if}
			</div>
			{#if partners.length || v.partner_id}
				<div class="f">
					<label for="{uid}-par">Mitra</label>
					<select id="{uid}-par" name="partner_id" aria-invalid={errors.partner_id ? 'true' : undefined} aria-describedby={errors.partner_id ? `${uid}-par-e` : undefined} class:bad={errors.partner_id}>
						<option value="">Tanpa mitra</option>
						{#each partners as p (p.id)}
							<option value={p.id} selected={p.id === v.partner_id} disabled={p.disabled}>{p.label}</option>
						{/each}
					</select>
					{#if errors.partner_id}<p class="err" id="{uid}-par-e" role="alert"><Icon name="circle-alert" size={16} /> {errors.partner_id}</p>{/if}
				</div>
			{/if}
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
		letter-spacing: 0;
		text-transform: none;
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
	input,
	select,
	textarea {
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
