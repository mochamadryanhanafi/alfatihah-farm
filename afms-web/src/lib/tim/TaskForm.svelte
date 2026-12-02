<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import type { FormResult } from './forms';
	import type { BlockItem, LookupItem } from './lookups.server';
	import TimBanner from './TimBanner.svelte';
	import TimField from './TimField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	// Formulir Tambah/Ubah Tugas (DESIGN.md §7.2: seksi Tugas · Jadwal · Petugas & Lokasi). Validasi server saat simpan.
	let {
		values,
		result,
		templates,
		categories,
		employees,
		pens,
		blocks,
		lookupFailed = false,
		idem,
		hidden = {},
		cancelHref
	}: {
		values: Record<string, string>;
		result?: FormResult | null;
		templates: LookupItem[];
		categories: LookupItem[];
		employees: LookupItem[];
		pens: LookupItem[];
		blocks: BlockItem[];
		lookupFailed?: boolean;
		idem?: string;
		hidden?: Record<string, string>;
		cancelHref: string;
	} = $props();

	const v = $derived(result?.values ?? values);
	const errors = $derived(result?.errors ?? {});
	// svelte-ignore state_referenced_locally
	let source = $state(v.source || 'template');
	// svelte-ignore state_referenced_locally
	let pen = $state(v.pen_id ?? '');
	// svelte-ignore state_referenced_locally
	let pic = $state(v.pic_employee_id ?? '');
	// svelte-ignore state_referenced_locally
	let key = $state(idem ?? '');
	let busy = $state(false);
	const assistants = $derived(new Set((v.assistant_employee_ids ?? '').split(',').filter(Boolean)));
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
	/** Isian berubah → percobaan baru → kunci idempotensi baru. */
	function rotateKey() {
		if (idem !== undefined) key = crypto.randomUUID();
	}
</script>

<form method="POST" use:enhance={onSubmit} oninput={rotateKey} novalidate>
	{#if idem !== undefined}<input type="hidden" name="idem" value={key} />{/if}
	{#each Object.entries(hidden) as [k, val] (k)}<input type="hidden" name={k} value={val} />{/each}

	<TimBanner {result} />
	{#if lookupFailed}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>Sebagian pilihan (master tugas, ABK, atau kandang) tidak dapat dimuat. Muat ulang halaman sebelum menyimpan.</span></p>
	{/if}

	<Card>
		<h2 class="sec">Tugas</h2>
		<div class="grid">
			<TimField label="Sumber pekerjaan" error={errors.source} wide>
				{#snippet children(a)}
					<div class="radios" role="radiogroup" aria-labelledby={a.id}>
						<label class="r"><input type="radio" name="source" value="template" bind:group={source} /> Dari Master Tugas</label>
						<label class="r"><input type="radio" name="source" value="custom" bind:group={source} /> Tulis sendiri</label>
					</div>
				{/snippet}
			</TimField>
			{#if source === 'template'}
				<TimField label="Jobdesk" error={errors.template_id}>
					{#snippet children(a)}
						<select id={a.id} name="template_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Pilih jobdesk</option>
							{#each templates as t (t.id)}<option value={t.id} selected={t.id === v.template_id} disabled={t.disabled}>{t.label}{t.sublabel ? ` — ${t.sublabel}` : ''}</option>{/each}
						</select>
					{/snippet}
				</TimField>
			{:else}
				<TimField label="Nama tugas" error={errors.title} hint="Maksimal 80 karakter.">
					{#snippet children(a)}
						<input id={a.id} name="title" type="text" maxlength="80" autocomplete="off" value={v.title ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
					{/snippet}
				</TimField>
			{/if}
			<TimField label="Kategori" optional error={errors.category_id}>
				{#snippet children(a)}
					<select id={a.id} name="category_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">{source === 'template' ? 'Ikuti kategori master tugas' : 'Tanpa kategori'}</option>
						{#each categories as c (c.id)}<option value={c.id} selected={c.id === v.category_id}>{c.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Catatan" optional error={errors.notes} hint="Maksimal 500 karakter." wide>
				{#snippet children(a)}
					<textarea id={a.id} name="notes" rows="2" maxlength="500" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes ?? ''}</textarea>
				{/snippet}
			</TimField>
		</div>
	</Card>

	<Card>
		<h2 class="sec">Jadwal</h2>
		<div class="grid">
			<TimField label="Tanggal" error={errors.date}>
				{#snippet children(a)}
					<input id={a.id} name="date" type="date" value={v.date ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />
				{/snippet}
			</TimField>
		</div>
	</Card>

	<Card>
		<h2 class="sec">Petugas &amp; Lokasi</h2>
		<div class="grid">
			<TimField label="PIC" error={errors.pic_employee_id}>
				{#snippet children(a)}
					<select id={a.id} name="pic_employee_id" bind:value={pic} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih PIC</option>
						{#each employees as e (e.id)}<option value={e.id} disabled={e.disabled}>{e.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Petugas tambahan" optional error={errors.assistant_employee_ids} hint="Pendamping PIC; maksimal 10 orang." wide>
				{#snippet children(a)}
					<div class="checks" id={a.id} role="group" aria-label="Petugas tambahan">
						{#each employees.filter((e) => e.id !== pic) as e (e.id)}
							<label class="r"><input type="checkbox" name="assistant_employee_ids" value={e.id} checked={assistants.has(e.id)} disabled={e.disabled} /> {e.label}</label>
						{/each}
					</div>
				{/snippet}
			</TimField>
			<TimField label="Kandang" optional error={errors.pen_id}>
				{#snippet children(a)}
					<select id={a.id} name="pen_id" bind:value={pen} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Semua kandang</option>
						{#each pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
			<TimField label="Blok" optional error={errors.block_id} hint={pen ? undefined : 'Pilih kandang dahulu.'}>
				{#snippet children(a)}
					<select id={a.id} name="block_id" disabled={!pen} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Semua blok</option>
						{#each penBlocks as b (b.id)}<option value={b.id} selected={b.id === v.block_id}>{b.label}</option>{/each}
					</select>
				{/snippet}
			</TimField>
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
	.radios,
	.checks {
		display: flex;
		flex-wrap: wrap;
		gap: 8px 20px;
	}
	.checks {
		max-height: 200px;
		overflow: auto;
	}
	.r {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		font: 400 14px/20px var(--font-sans);
	}
	form .r input {
		width: 18px;
		height: 18px;
		min-height: 0;
		padding: 0;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
