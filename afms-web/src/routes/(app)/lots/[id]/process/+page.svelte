<script lang="ts">
	import { date, weight } from '#lib/format/index';
	import { emptyOutput, gramsToKgInput, MAX_OUTPUTS, parseKgToGrams, type OutputRow } from '#lib/gudang/forms';
	import { stockNumber } from '#lib/gudang/labels';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GForm from '#lib/gudang/ui/GForm.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import '#lib/gudang/gudang.css';

	let { data, form } = $props();
	const s = $derived(data.stock);

	type Item = { id: string; label: string; sublabel?: string | null };
	const productOpts = $derived([{ value: '', label: 'Pilih produk' }, ...data.productTypes.map((p: Item) => ({ value: p.id, label: p.sublabel ? `${p.label} · ${p.sublabel}` : p.label }))]);
	// Lokasi hasil kosong = "Sama dengan sumber" (kontrak §5.19).
	const locationOpts = $derived([{ value: '', label: 'Sama dengan sumber' }, ...data.locations.map((l: Item) => ({ value: l.id, label: l.sublabel ? `${l.sublabel} · ${l.label}` : l.label }))]);

	// Nilai awal aman untuk SSR; setelah galat server, baris dipulihkan dari isian yang dikembalikan.
	// svelte-ignore state_referenced_locally
	const v0 = form?.values;
	const n0 = Number(v0?.output_count);
	// svelte-ignore state_referenced_locally
	let rows = $state<OutputRow[]>(
		v0 && n0 > 0
			? Array.from({ length: n0 }, (_, i) => ({
					product_type_id: v0[`outputs.${i}.product_type_id`] ?? '',
					qty: v0[`outputs.${i}.qty`] ?? '',
					weight_kg: v0[`outputs.${i}.weight_kg`] ?? '',
					location_id: v0[`outputs.${i}.location_id`] ?? ''
				}))
			: [emptyOutput(), emptyOutput(), emptyOutput()]
	);
	// svelte-ignore state_referenced_locally
	let inputKg = $state(v0?.input_kg ?? gramsToKgInput(data.stock.weight_g));
	// svelte-ignore state_referenced_locally
	let processedOn = $state(v0?.processed_on ?? data.today);

	// Pratinjau lokal (nilai final dari server): total hasil dan susut.
	const inputG = $derived(parseKgToGrams(inputKg) ?? 0);
	const outG = $derived(rows.reduce((a, r) => a + (parseKgToGrams(r.weight_kg) ?? 0), 0));
	const shrink = $derived(inputG - outG);
</script>

<svelte:head><title>Proses Produk · AFMS</title></svelte:head>

<a class="g-back" href="/lots/{s.id}">← Kembali</a>
<PageHeader title="Proses Produk" subtitle="{stockNumber(s.number)} · {s.product_type.name} · stok {weight(s.weight_g)}" />

<GForm result={form} idem={data.idem} submitLabel="Proses Produk" cancelHref="/lots/{s.id}">
	{#snippet children({ errors, v })}
		<input type="hidden" name="received_on" value={s.received_on} />
		<input type="hidden" name="stock_weight_g" value={s.weight_g} />
		<Card>
			<h2 class="g-card-title">Bahan</h2>
			<div class="g-form-grid">
				<GField name="processed_on" type="date" label="Tanggal Proses" bind:value={processedOn} min={s.received_on} max={data.today} error={errors.processed_on} />
				<GField name="input_kg" label="Berat yang Diproses" bind:value={inputKg} inputmode="decimal" suffix="kg" error={errors.input_weight_g} hint="Stok tersedia {weight(s.weight_g)} · diterima {date(s.received_on)}." />
				<GField name="note" type="textarea" label="Catatan" optional wide value={v.note ?? ''} error={errors.note} />
			</div>
		</Card>

		<Card>
			<h2 class="g-card-title">Produk Hasil</h2>
			{#if errors.outputs}<p class="err" role="alert">{errors.outputs}</p>{/if}
			<div class="outs">
				{#each rows as r, i (i)}
					<div class="out">
						<GField name="outputs.{i}.product_type_id" type="select" label="Produk" bind:value={r.product_type_id} options={productOpts} error={errors[`outputs.${i}.product_type_id`]} />
						<GField name="outputs.{i}.qty" label="Jumlah" bind:value={r.qty} inputmode="decimal" error={errors[`outputs.${i}.qty`]} />
						<GField name="outputs.{i}.weight_kg" label="Berat" bind:value={r.weight_kg} inputmode="decimal" suffix="kg" error={errors[`outputs.${i}.weight_g`]} />
						<GField name="outputs.{i}.location_id" type="select" label="Lokasi" bind:value={r.location_id} options={locationOpts} error={errors[`outputs.${i}.location_id`]} />
					</div>
				{/each}
			</div>
			{#if rows.length < MAX_OUTPUTS}
				<div class="add"><Button variant="secondary" onclick={() => (rows = [...rows, emptyOutput()])}>Tambah Baris Hasil</Button></div>
			{/if}
			<p class="g-muted sum">Total hasil {weight(outG)} · susut {weight(Math.max(shrink, 0))}. Susut tidak menjadi stok.</p>
		</Card>
	{/snippet}
</GForm>

<style>
	.outs {
		display: grid;
		gap: 16px;
	}
	.out {
		display: grid;
		gap: 12px;
		padding-bottom: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.out {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.add {
		margin-top: 12px;
	}
	.sum {
		margin: 12px 0 0;
	}
	.err {
		margin: 0 0 12px;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
</style>
