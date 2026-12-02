<script lang="ts">
	import { date, weight } from '#lib/format/index';
	import { addDaysIso } from '#lib/gudang/forms';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GForm from '#lib/gudang/ui/GForm.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import '#lib/gudang/gudang.css';

	let { data, form } = $props();
	const rc = $derived(data.rc);

	const productOpts = $derived([
		{ value: '', label: 'Pilih produk' },
		...data.productTypes.map((p: { id: string; label: string; sublabel?: string | null }) => ({ value: p.id, label: p.sublabel ? `${p.label} · ${p.sublabel}` : p.label }))
	]);
	const locationOpts = $derived([
		{ value: '', label: 'Belum ditempatkan' },
		...data.locations.map((l: { id: string; label: string; sublabel?: string | null }) => ({ value: l.id, label: l.sublabel ? `${l.sublabel} · ${l.label}` : l.label }))
	]);

	// Pratinjau masa simpan (nilai final dari server): tanggal potong + masa simpan jenis produk terpilih.
	// Nilai awal dari server (aman untuk SSR); setelah galat server, form mengembalikan isian pengguna.
	// svelte-ignore state_referenced_locally
	let product = $state(form?.values?.product_type_id ?? rc.default_product_type?.id ?? '');
	// svelte-ignore state_referenced_locally
	let mode = $state(form?.values?.recording_mode || 'per_carcass');
	// svelte-ignore state_referenced_locally
	let picked = $state<string[] | null>(form?.values?.carcass_ids !== undefined ? form.values.carcass_ids.split(',').filter(Boolean) : null);
	const shelf = $derived.by(() => {
		const meta = data.productTypes.find((p: { id: string }) => p.id === product)?.meta as { shelf_life_days?: number } | undefined;
		return meta?.shelf_life_days ?? (product === rc.default_product_type?.id ? rc.default_product_type?.shelf_life_days : undefined);
	});
	const expiryText = $derived(shelf === undefined ? '' : `Masa simpan ${shelf} hari sejak tanggal potong. Kedaluwarsa otomatis ${date(addDaysIso(rc.slaughter_batch.slaughter_date, shelf))}.`);
	const isChecked = (id: string) => (picked === null ? true : picked.includes(id));
	const selected = $derived(rc.carcasses.filter((c: { id: string }) => isChecked(c.id)));
	const selectedWeight = $derived(selected.reduce((a: number, c: { carcass_weight_g: number }) => a + c.carcass_weight_g, 0));
</script>

<svelte:head><title>Terima ke Cold Storage · AFMS</title></svelte:head>

<a class="g-back" href="/slaughter/{rc.slaughter_batch.id}">← Kembali</a>
<PageHeader title="Terima ke Cold Storage" subtitle="{rc.slaughter_batch.number} · dipotong {date(rc.slaughter_batch.slaughter_date)}" />

{#if rc.carcasses.length === 0}
	<Card pad={false}>
		<EmptyState icon="circle-alert" title="Tidak ada karkas yang menunggu diterima" description="Semua karkas batch ini sudah diterima ke cold storage atau belum dicatat." />
	</Card>
{:else}
	<GForm result={form} idem={data.idem} submitLabel="Terima ke Cold Storage" cancelHref="/slaughter/{rc.slaughter_batch.id}">
		{#snippet children({ errors, v })}
			<input type="hidden" name="slaughter_date" value={rc.slaughter_batch.slaughter_date} />
			<Card>
				<h2 class="g-card-title">Karkas yang Diterima</h2>
				<fieldset class="carc" aria-describedby={errors.carcass_ids ? 'carc-e' : undefined}>
					<legend class="sr-only">Pilih karkas</legend>
					{#each rc.carcasses as c (c.id)}
						<label class="row">
							<input type="checkbox" name="carcass_ids" value={c.id} checked={isChecked(c.id)} onchange={(e) => {
								const cur = new Set(picked ?? rc.carcasses.map((x: { id: string }) => x.id));
								if (e.currentTarget.checked) cur.add(c.id);
								else cur.delete(c.id);
								picked = [...cur];
							}} aria-invalid={errors.carcass_ids ? 'true' : undefined} />
							<span><strong>{c.eartag}</strong> · {c.number}</span>
							<span class="g-muted">{weight(c.carcass_weight_g)}</span>
						</label>
					{/each}
				</fieldset>
				{#if errors.carcass_ids}<p class="err" id="carc-e" role="alert">{errors.carcass_ids}</p>{/if}
				<p class="g-muted">{selected.length} karkas dipilih · {weight(selectedWeight)}</p>
			</Card>

			<Card>
				<h2 class="g-card-title">Penyimpanan</h2>
				<div class="g-form-grid">
					<GField name="product_type_id" type="select" label="Produk" bind:value={product} options={productOpts} error={errors.product_type_id} />
					<GField name="location_id" type="select" label="Lokasi Penyimpanan" optional value={v.location_id ?? ''} options={locationOpts} error={errors.location_id} />
					<GField name="received_on" type="date" label="Tanggal Terima" value={v.received_on ?? data.today} max={data.today} min={rc.slaughter_batch.slaughter_date} error={errors.received_on} hint={expiryText || undefined} />
					<fieldset class="mode">
						<legend>Pencatatan Stok</legend>
						<label><input type="radio" name="recording_mode" value="per_carcass" bind:group={mode} /> Per karkas</label>
						<label><input type="radio" name="recording_mode" value="combined" bind:group={mode} /> Digabung</label>
						{#if errors.recording_mode}<p class="err" role="alert">{errors.recording_mode}</p>{/if}
					</fieldset>
					<GField name="note" type="textarea" label="Catatan" optional wide value={v.note ?? ''} error={errors.note} />
				</div>
			</Card>
		{/snippet}
	</GForm>
{/if}

<style>
	.carc {
		display: grid;
		gap: 8px;
		margin: 0 0 8px;
		padding: 0;
		border: 0;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 44px;
		font: 400 14px/20px var(--font-sans);
	}
	.row input {
		width: 20px;
		height: 20px;
	}
	.row .g-muted {
		margin-left: auto;
	}
	.mode {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		border: 0;
		align-content: start;
	}
	.mode legend {
		padding: 0;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.mode label {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 36px;
		font: 400 14px/20px var(--font-sans);
	}
	.err {
		margin: 0;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
</style>
