<script lang="ts">
	import { ORIGIN_LABEL, SEX_LABEL } from '#lib/ternak/labels';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Section from '#lib/ternakform/Section.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived((form?.values ?? data.values) as Record<string, string>);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);
	// svelte-ignore state_referenced_locally
	let origin = $state(v.origin);
</script>

<PageHeader title="Ubah Ternak" subtitle="{data.eartag} — kandang, blok, status, dan bobot tidak diubah di sini." />

{#if data.blocked}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>{data.blocked} <a href="/animals/{data.id}">Kembali ke detail</a></span>
	</p>
{:else}
	<FormShell banner={form?.banner} extra={form?.extra} reload={form?.reload} idem="-" cancelHref="/animals/{data.id}" multipart>
		<input type="hidden" name="version" value={v.version ?? data.version} />
		<input type="hidden" name="orig" value={v.orig ?? data.orig} />

		<Section title="Identitas">
			<Fld label="Eartag" required error={err.eartag}>
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="eartag" type="text" autocomplete="off" maxlength="30" value={v.eartag} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
			<Fld label="Kelamin" required error={err.sex}>
				{#snippet children({ id, describedby, invalid })}
					<select {id} name="sex" aria-invalid={invalid} aria-describedby={describedby}>
						{#each Object.entries(SEX_LABEL) as [k, l] (k)}<option value={k} selected={v.sex === k}>{l}</option>{/each}
					</select>
				{/snippet}
			</Fld>
			<Fld label="Ras" error={err.breed_id}>
				{#snippet children({ id, describedby, invalid })}
					<LookupPicker {id} name="breed_id" lookup="breeds" value={v.breed_id} text={v.breed_id__label} placeholder="Cari ras" {describedby} {invalid} />
				{/snippet}
			</Fld>
			<Fld label="Tanggal Lahir" error={err.birth_date}>
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="birth_date" type="date" max={data.today} value={v.birth_date} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
			<Fld label="Warna Eartag" error={err.eartag_color}>
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="eartag_color" type="text" autocomplete="off" maxlength="30" value={v.eartag_color} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
			<Fld label="Foto" error={err.photo_upload_id} hint="JPG, PNG, atau WebP, maksimal 5 MB. Kosongkan untuk mempertahankan foto sekarang.">
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="photo" type="file" accept="image/jpeg,image/png,image/webp" aria-invalid={invalid} aria-describedby={describedby} />
					{#if data.hasPhoto}<label class="chk"><input type="checkbox" name="remove_photo" /> Hapus foto sekarang</label>{/if}
				{/snippet}
			</Fld>
		</Section>

		<Section title="Asal Ternak">
			<Fld label="Asal" required error={err.origin}>
				{#snippet children({ id, describedby, invalid })}
					<select {id} name="origin" bind:value={origin} aria-invalid={invalid} aria-describedby={describedby}>
						{#each Object.entries(ORIGIN_LABEL) as [k, l] (k)}<option value={k}>{l}</option>{/each}
					</select>
				{/snippet}
			</Fld>
			{#if origin === 'purchase'}
				<Fld label="Supplier" error={err.supplier_id}>
					{#snippet children({ id, describedby, invalid })}
						<LookupPicker {id} name="supplier_id" lookup="suppliers" value={v.supplier_id} text={v.supplier_id__label} placeholder="Cari supplier" {describedby} {invalid} />
					{/snippet}
				</Fld>
			{:else if origin === 'born_on_farm'}
				<Fld label="ID Induk" error={err.dam_id} hint="Ternak betina yang sudah terdaftar.">
					{#snippet children({ id, describedby, invalid })}
						<LookupPicker {id} name="dam_id" lookup="livestock" params={{ sex: 'female', exclude_id: data.id }} value={v.dam_id} text={v.dam_id__label} placeholder="Cari eartag induk" {describedby} {invalid} />
					{/snippet}
				</Fld>
			{:else if origin === 'partner_consignment'}
				<Fld label="Mitra" error={err.partner_id}>
					{#snippet children({ id, describedby, invalid })}
						<LookupPicker {id} name="partner_id" lookup="partners" value={v.partner_id} text={v.partner_id__label} placeholder="Cari mitra" {describedby} {invalid} />
					{/snippet}
				</Fld>
			{/if}
			<Fld label="Tanggal Masuk" required error={err.entry_date}>
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="entry_date" type="date" max={data.today} value={v.entry_date} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
			<!-- 💰 hanya bila berizin dan server mengirim nilainya; asal selain Pembelian mengosongkan harga beli. -->
			{#if data.canPrice && origin === 'purchase'}
				<Fld label="Harga Beli (Rp)" error={err.purchase_price_amount}>
					{#snippet children({ id, describedby, invalid })}
						<input {id} name="purchase_price" type="text" inputmode="numeric" autocomplete="off" value={v.purchase_price} aria-invalid={invalid} aria-describedby={describedby} />
					{/snippet}
				</Fld>
			{/if}
		</Section>

		<Section title="Catatan" optional>
			<Fld label="Catatan" error={err.notes} wide>
				{#snippet children({ id, describedby, invalid })}
					<textarea {id} name="notes" rows="2" maxlength="1000" aria-invalid={invalid} aria-describedby={describedby}>{v.notes}</textarea>
				{/snippet}
			</Fld>
		</Section>
	</FormShell>
{/if}

<style>
	.chk {
		display: flex;
		align-items: center;
		gap: 8px;
		font: 400 14px/20px var(--font-sans);
		min-height: 44px;
	}
	.banner a {
		margin-left: 8px;
		font-weight: 600;
		color: inherit;
	}
</style>
