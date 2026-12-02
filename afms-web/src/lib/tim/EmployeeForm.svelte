<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import type { FormResult } from './forms';
	import { SHIFT_LABEL } from './labels';
	import type { BlockItem, LookupItem } from './lookups.server';
	import TimBanner from './TimBanner.svelte';
	import TimField from './TimField.svelte';
	import FileField from '#lib/impor/FileField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Formulir Tambah/Ubah ABK (DESIGN.md §7.1: Identitas · Penempatan Awal [hanya tambah]). Gaji pokok diatur terpisah
	// di Detail ABK (PUT /v1/employees/{id}/salary) karena kontrak tidak menerima field gaji di sini.
	let {
		values,
		result,
		positions,
		pens,
		blocks,
		create,
		lookupFailed = false,
		idem,
		hidden = {},
		cancelHref,
		hasPhoto = false
	}: {
		values: Record<string, string>;
		result?: FormResult | null;
		positions: LookupItem[];
		pens: LookupItem[];
		blocks: BlockItem[];
		create: boolean;
		lookupFailed?: boolean;
		idem?: string;
		hidden?: Record<string, string>;
		cancelHref: string;
		/** Ubah ABK: sudah ada foto → tampilkan pilihan "Hapus foto" (photo_upload_id = null). */
		hasPhoto?: boolean;
	} = $props();

	const v = $derived(result?.values ?? values);
	const errors = $derived(result?.errors ?? {});
	// svelte-ignore state_referenced_locally
	let pen = $state(v.pen_id ?? '');
	// svelte-ignore state_referenced_locally
	let key = $state(idem ?? '');
	let busy = $state(false);
	const penBlocks = $derived(blocks.filter((b) => b.pen_id === pen));

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
	function rotateKey() {
		if (idem !== undefined) key = crypto.randomUUID();
	}
</script>

<form method="POST" enctype="multipart/form-data" use:enhance={onSubmit} oninput={rotateKey} novalidate>
	{#if idem !== undefined}<input type="hidden" name="idem" value={key} />{/if}
	{#each Object.entries(hidden) as [k, val] (k)}<input type="hidden" name={k} value={val} />{/each}

	<TimBanner {result} />
	{#if lookupFailed}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>Sebagian pilihan (jabatan atau kandang) tidak dapat dimuat. Muat ulang halaman sebelum menyimpan.</span></p>
	{/if}

	<Card>
		<h2 class="sec">Identitas</h2>
		<div class="grid">
			<TimField label="Nama" error={errors.name}>
				{#snippet children(a)}
					<input id={a.id} name="name" type="text" maxlength="100" autocomplete="off" value={v.name ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
				{/snippet}
			</TimField>
			<TimField label="No. HP" optional error={errors.phone} hint="8–15 digit; tanda hubung dan spasi diabaikan.">
				{#snippet children(a)}
					<input id={a.id} name="phone" type="text" inputmode="tel" autocomplete="off" value={v.phone ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
				{/snippet}
			</TimField>
			<TimField label="Jabatan" optional error={errors.position_id}>
				{#snippet children(a)}
					<select id={a.id} name="position_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Belum diisi</option>
						{#each positions as p (p.id)}<option value={p.id} selected={p.id === v.position_id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Tanggal masuk" optional error={errors.join_date}>
				{#snippet children(a)}
					<input id={a.id} name="join_date" type="date" value={v.join_date ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
				{/snippet}
			</TimField>
			<TimField label="Status" error={errors.status}>
				{#snippet children(a)}
					<select id={a.id} name="status" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="active" selected={(v.status || 'active') === 'active'}>Aktif</option>
						<option value="inactive" selected={v.status === 'inactive'}>Nonaktif</option>
					</select>
				{/snippet}
			</TimField>
			<!-- TODO(design): label & petunjuk "Foto" belum ada di DESIGN.md §7.1 (foto ABK = desain pelengkap P-06). -->
			<div class="photo wide">
				<FileField label="Foto" name="photo" accept="image/jpeg,image/png,image/webp" hint="JPG, PNG, atau WebP, maksimal 5 MB." error={errors.photo_upload_id} />
				{#if hasPhoto}
					<label class="rm"><input type="checkbox" name="remove_photo" value="1" /> Hapus foto saat ini</label>
				{/if}
			</div>
			<TimField label="Catatan" optional error={errors.notes} hint="Maksimal 500 karakter." wide>
				{#snippet children(a)}
					<textarea id={a.id} name="notes" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes ?? ''}</textarea>
				{/snippet}
			</TimField>
		</div>
	</Card>

	{#if create}
		<Card>
			<h2 class="sec">Penempatan Awal <span class="opt">(opsional)</span></h2>
			{#if errors.placement}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.placement}</p>{/if}
			<div class="grid">
				<TimField label="Kandang" optional error={errors.pen_id}>
					{#snippet children(a)}
						<select id={a.id} name="pen_id" bind:value={pen} aria-invalid={a.invalid ?? (errors.placement ? 'true' : undefined)} aria-describedby={a.describedby}>
							<option value="">Belum ditempatkan</option>
							{#each pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
						</select>
					{/snippet}
				</TimField>
				<TimField label="Blok" optional error={errors.block_id}>
					{#snippet children(a)}
						<select id={a.id} name="block_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih blok</option>
							{#each penBlocks as b (b.id)}<option value={b.id} selected={b.id === v.block_id}>{b.label}</option>{/each}
						</select>
					{/snippet}
				</TimField>
				<TimField label="Shift" optional error={errors.shift}>
					{#snippet children(a)}
						<select id={a.id} name="shift" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih shift</option>
							{#each Object.entries(SHIFT_LABEL) as [k, l] (k)}<option value={k} selected={k === v.shift}>{l}</option>{/each}
						</select>
					{/snippet}
				</TimField>
			</div>
		</Card>
	{/if}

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
	}
	.photo {
		display: grid;
		gap: 8px;
	}
	@media (min-width: 720px) {
		.wide {
			grid-column: 1 / -1;
		}
	}
	.rm {
		display: flex;
		align-items: center;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
		min-height: var(--size-control);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0 0 12px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
