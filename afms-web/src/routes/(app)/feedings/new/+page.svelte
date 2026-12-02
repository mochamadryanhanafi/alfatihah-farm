<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import '#lib/kandang/kandang.css';
	import type { FeedingRow, FeedingValues } from '#lib/kandang/createforms';
	import type { FormErrors } from '#lib/kandang/formkit';
	import { qty as fmtQty } from '#lib/kandang/helpers';
	import { TIME_SLOT_LABEL } from '#lib/kandang/labels';
	import BlockSelect from '#lib/kandang/ui/BlockSelect.svelte';
	import Field from '#lib/kandang/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	// Formulir Catat Pemberian Pakan (AFMS-309 / DESIGN §6.5). Validasi saat simpan di server (semua galat sekaligus).
	// Stok dipotong server (FEFO); nilai pakan dan nomor catatan dihitung server. Formulir tidak memuat field uang.
	// svelte-ignore state_referenced_locally
	const init = (form?.values ?? data.values) as FeedingValues;
	// svelte-ignore state_referenced_locally
	let penId = $state(init.pen_id);
	// svelte-ignore state_referenced_locally
	let blockId = $state(init.block_id);
	// svelte-ignore state_referenced_locally
	let slot = $state(init.time_slot);
	// svelte-ignore state_referenced_locally
	let rows = $state<FeedingRow[]>(init.rows.map((r: FeedingRow) => ({ ...r })));
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);
	const errors: FormErrors = $derived((form?.errors ?? {}) as FormErrors);
	const v: FeedingValues = $derived((form?.values ?? data.values) as FeedingValues);
	const slots = Object.entries(TIME_SLOT_LABEL);

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			(document.querySelector<HTMLElement>('form [aria-invalid="true"]') ?? document.getElementById('items-err'))?.focus();
		};
	};
</script>

<a class="k-back" href="/feedings">← Kembali</a>
<PageHeader title="Catat Pemberian" subtitle="Catat pakan yang diberikan ke kandang. Stok berkurang otomatis; nomor catatan dan nilai pakan dihitung server." />

{#if data.prefilled}
	<!-- TODO(design): teks "Catat lagi" belum ada di DESIGN.md -->
	<p class="banner info k-banner" role="status"><Icon name="circle-alert" size={20} /><span>Isian diambil dari catatan sebelumnya. Periksa tanggal, waktu, dan jumlah sebelum menyimpan.</span></p>
{/if}

<form method="POST" use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={key} />

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>{form.banner}{#each form.extra ?? [] as m (m)}<br />{m}{/each}</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Data Pemberian</h2>
		<div class="grid">
			<Field label="Tanggal" error={errors.date}>
				{#snippet children(a)}<input id={a.id} name="date" type="date" max={data.today} value={v.date} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>

			<fieldset class="slots" aria-describedby={errors.time_slot ? 'slot-err' : undefined}>
				<legend>Waktu</legend>
				<div class="seg">
					{#each slots as [k, text] (k)}
						<label class:on={slot === k}><input type="radio" name="time_slot" value={k} bind:group={slot} />{text}</label>
					{/each}
				</div>
				{#if errors.time_slot}<p class="err" id="slot-err" role="alert"><Icon name="circle-alert" size={16} /> {errors.time_slot}</p>{/if}
			</fieldset>

			<Field label="Kandang" error={errors.pen_id}>
				{#snippet children(a)}
					<select id={a.id} name="pen_id" bind:value={penId} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Pilih kandang</option>
						{#each data.pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<BlockSelect {penId} bind:value={blockId} name="block_id" label="Blok (opsional)" emptyLabel="Tanpa blok" error={errors.block_id} />

			<Field label="Petugas" hint="Terkunci: pengguna yang masuk.">
				{#snippet children(a)}<input id={a.id} type="text" value={data.officer.name} readonly aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Tujuan" error={errors.purpose}>
				{#snippet children(a)}<input id={a.id} name="purpose" type="text" maxlength="80" autocomplete="off" value={v.purpose} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<div class="wide">
				<Field label="Keterangan (opsional, maksimal 200 karakter)" error={errors.notes}>
					{#snippet children(a)}<textarea id={a.id} name="notes" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes}</textarea>{/snippet}
				</Field>
			</div>
		</div>
	</Card>

	<Card>
		<h2 class="sec">Jumlah Pakan</h2>
		{#if errors.items}<p class="err" id="items-err" tabindex="-1" role="alert"><Icon name="circle-alert" size={16} /> {errors.items}</p>{/if}
		{#if data.items.length === 0}
			<!-- TODO(design): teks kosong daftar pakan aktif belum ada di DESIGN.md -->
			<p class="note">Belum ada item pakan aktif. Daftarkan item kategori Pakan di Stok &amp; Persediaan.</p>
		{:else}
			<div class="rows">
				{#each data.items as it, i (it.item_id)}
					<div class="row">
						<input type="hidden" name="item_id" value={it.item_id} />
						<div class="nm">
							<strong>{it.name}</strong>
							<span class="k-muted">Stok {fmtQty(it.on_hand_qty)} {it.unit}</span>
						</div>
						<Field label="Jumlah" error={errors[`items.${i}.qty`] ?? errors[`items.${i}.item_id`]}>
							{#snippet children(a)}<input id={a.id} name="qty" type="text" inputmode="decimal" autocomplete="off" bind:value={rows[i].qty} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
						</Field>
						<Field label="Satuan" error={errors[`items.${i}.input_unit`]}>
							{#snippet children(a)}
								<select id={a.id} name="input_unit" bind:value={rows[i].input_unit} aria-invalid={a.invalid} aria-describedby={a.describedby}>
									<option value="base">{it.unit}</option>
									{#if it.package_unit}<option value="package">{it.package_unit}{it.package_size_qty ? ` (isi ${it.package_size_qty} ${it.unit})` : ''}</option>{/if}
								</select>
							{/snippet}
						</Field>
					</div>
				{/each}
			</div>
		{/if}
		<p class="note">Isi hanya jenis pakan yang diberikan; baris kosong atau 0 tidak dikirim. Bila jumlah melebihi stok, seluruh catatan ditolak.</p>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan</Button>
		<Button variant="secondary" href="/feedings">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 960px;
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
	.slots {
		margin: 0;
		padding: 0;
		border: 0;
		min-width: 0;
	}
	.slots legend {
		padding: 0;
		margin-bottom: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.seg {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
	}
	.seg label {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--size-control);
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 500 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.seg label.on {
		border-color: var(--color-brand-600);
		background: var(--color-brand-100);
		color: var(--color-brand-700);
	}
	.seg input {
		position: absolute;
		opacity: 0;
		pointer-events: none;
	}
	.seg label:has(input:focus-visible) {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}
	.rows {
		display: grid;
		gap: 12px;
	}
	.row {
		display: grid;
		gap: 12px;
		padding-bottom: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	@media (min-width: 720px) {
		.row {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1.3fr);
		}
	}
	.nm {
		display: grid;
		gap: 2px;
		align-content: center;
		min-height: var(--size-control);
	}
	.note {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 4px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
