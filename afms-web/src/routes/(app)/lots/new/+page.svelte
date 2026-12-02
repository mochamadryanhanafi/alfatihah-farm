<script lang="ts">
	import { date } from '#lib/format/index';
	import { addDaysIso } from '#lib/gudang/forms';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GForm from '#lib/gudang/ui/GForm.svelte';
	import Card from '#lib/ui/Card.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import '#lib/gudang/gudang.css';

	let { data, form } = $props();

	type Item = { id: string; label: string; sublabel?: string | null; meta?: Record<string, unknown> };
	const productOpts = $derived([{ value: '', label: 'Pilih produk' }, ...data.productTypes.map((p: Item) => ({ value: p.id, label: p.sublabel ? `${p.label} · ${p.sublabel}` : p.label }))]);
	const locationOpts = $derived([{ value: '', label: 'Belum ditempatkan' }, ...data.locations.map((l: Item) => ({ value: l.id, label: l.sublabel ? `${l.sublabel} · ${l.label}` : l.label }))]);

	// svelte-ignore state_referenced_locally
	let product = $state(form?.values?.product_type_id ?? '');
	// svelte-ignore state_referenced_locally
	let received = $state(form?.values?.received_on ?? data.today);
	const meta = $derived(data.productTypes.find((p: Item) => p.id === product)?.meta as { unit?: string; shelf_life_days?: number } | undefined);
	// Bantuan: kedaluwarsa otomatis bila dikosongkan (nilai final dari server).
	const expiryHint = $derived(meta?.shelf_life_days && received ? `Kosongkan kedaluwarsa untuk otomatis: ${date(addDaysIso(received, meta.shelf_life_days))} (masa simpan ${meta.shelf_life_days} hari).` : undefined);
</script>

<svelte:head><title>Penerimaan Manual · AFMS</title></svelte:head>

<a class="g-back" href="/lots">← Kembali</a>
<PageHeader title="Penerimaan Manual" subtitle="Untuk produk di luar alur batch potong (kepala, kaki, daging, dan lainnya)." />

<GForm result={form} idem={data.idem} submitLabel="Simpan" cancelHref="/lots">
	{#snippet children({ errors, v })}
		<Card>
			<div class="g-form-grid">
				<GField name="product_type_id" type="select" label="Produk" bind:value={product} options={productOpts} error={errors.product_type_id} />
				<GField name="qty" label="Jumlah" value={v.qty ?? ''} inputmode="decimal" suffix={meta?.unit} error={errors.qty} />
				<GField name="weight_kg" label="Berat" value={v.weight_kg ?? ''} inputmode="decimal" suffix="kg" error={errors.weight_g} />
				<GField name="received_on" type="date" label="Tanggal Terima" bind:value={received} max={data.today} error={errors.received_on} />
				<GField name="expires_on" type="date" label="Tanggal Kedaluwarsa" optional value={v.expires_on ?? ''} hint={expiryHint} error={errors.expires_on} />
				<GField name="location_id" type="select" label="Lokasi" optional value={v.location_id ?? ''} options={locationOpts} error={errors.location_id} />
				<GField name="cost_per_kg" label="HPP per kg (Rp)" optional value={v.cost_per_kg ?? ''} inputmode="numeric" error={errors.cost_per_kg_price} />
				<GField name="note" type="textarea" label="Catatan" optional wide value={v.note ?? ''} error={errors.note} />
			</div>
		</Card>
	{/snippet}
</GForm>
