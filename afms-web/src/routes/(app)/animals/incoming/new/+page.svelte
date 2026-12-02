<script lang="ts">
	import { CONDITION_LABEL, ORIGIN_LABEL, SEX_LABEL } from '#lib/ternak/labels';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Section from '#lib/ternakform/Section.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived(form?.values ?? data.values);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);

	// svelte-ignore state_referenced_locally
	let origin = $state(v.origin);
	// svelte-ignore state_referenced_locally
	let penId = $state(v.pen_id);
	// svelte-ignore state_referenced_locally
	let block = $state({ id: v.block_id, label: v.block_id__label });
	let quarantineBlock = $state<string | null>(null);
</script>

<PageHeader title="Catat Ternak Masuk" subtitle="Catat satu ekor ternak baru. Penempatan di blok karantina otomatis membuka episode karantina." />

<FormShell banner={form?.banner} extra={form?.extra} reload={form?.reload} idem={data.idem} cancelHref="/animals/incoming" multipart>
	<Section title="Identitas">
		<Fld label="Eartag" required error={err.eartag}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="eartag" type="text" autocomplete="off" maxlength="30" placeholder="Contoh: DMB-0174" value={v.eartag} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<Fld label="Kelamin" required error={err.sex}>
			{#snippet children({ id, describedby, invalid })}
				<select {id} name="sex" aria-invalid={invalid} aria-describedby={describedby}>
					<option value="">Pilih kelamin</option>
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
		<Fld label="Foto" hint="JPG, PNG, atau WebP, maksimal 5 MB." error={err.photo_upload_id}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="photo" type="file" accept="image/jpeg,image/png,image/webp" aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
	</Section>

	<Section title="Asal Ternak">
		<Fld label="Asal" required error={err.origin}>
			{#snippet children({ id, describedby, invalid })}
				<select {id} name="origin" bind:value={origin} aria-invalid={invalid} aria-describedby={describedby}>
					<option value="">Pilih asal</option>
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
			<Fld label="Induk" error={err.dam_id} hint="Ternak betina yang sudah terdaftar.">
				{#snippet children({ id, describedby, invalid })}
					<LookupPicker {id} name="dam_id" lookup="livestock" params={{ sex: 'female' }} value={v.dam_id} text={v.dam_id__label} placeholder="Cari eartag induk" {describedby} {invalid} />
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
		<Fld label="Bobot Awal (kg)" required error={err.initial_weight_g}>
			{#snippet children({ id, describedby, invalid })}
				<input {id} name="initial_weight_kg" type="text" inputmode="decimal" autocomplete="off" placeholder="Contoh: 27,8" value={v.initial_weight_kg} aria-invalid={invalid} aria-describedby={describedby} />
			{/snippet}
		</Fld>
		<!-- 💰 hanya untuk pemilik izin lihat keuangan, dan hanya asal Pembelian (kontrak 02 §5.10). -->
		{#if data.canPrice && origin === 'purchase'}
			<Fld label="Harga Beli (Rp)" error={err.purchase_price_amount} hint="Mengisi harga beli membuat biaya Pembelian Ternak otomatis di server.">
				{#snippet children({ id, describedby, invalid })}
					<input {id} name="purchase_price" type="text" inputmode="numeric" autocomplete="off" placeholder="Contoh: 1850000" value={v.purchase_price} aria-invalid={invalid} aria-describedby={describedby} />
				{/snippet}
			</Fld>
		{/if}
	</Section>

	<Section title="Penempatan Awal">
		<Fld label="Kandang" required error={err.pen_id}>
			{#snippet children({ id, describedby, invalid })}
				<LookupPicker
					{id}
					name="pen_id"
					lookup="pens"
					value={v.pen_id}
					text={v.pen_id__label}
					placeholder="Cari kandang"
					{describedby}
					{invalid}
					onselect={(o) => {
						penId = o?.id ?? '';
						block = { id: '', label: '' };
						quarantineBlock = null;
					}}
				/>
			{/snippet}
		</Fld>
		<Fld label="Blok" error={err.block_id}>
			{#snippet children({ id, describedby, invalid })}
				{#key penId}
					{#if penId}
						<LookupPicker
							{id}
							name="block_id"
							lookup="blocks"
							params={{ pen_id: penId, with_occupancy: 'true' }}
							value={block.id}
							text={block.label}
							placeholder="Cari blok"
							{describedby}
							{invalid}
							onselect={(o) => (quarantineBlock = o && o.meta?.is_quarantine ? o.label : null)}
						/>
					{:else}
						<input {id} type="text" disabled placeholder="Pilih kandang dulu" aria-describedby={describedby} />
					{/if}
				{/key}
			{/snippet}
		</Fld>
		{#if quarantineBlock}
			<p class="banner info wide" role="status">
				<Icon name="circle-alert" size={20} />
				<span>{quarantineBlock} adalah blok karantina. Ternak ini langsung tercatat sedang dikarantina.</span>
			</p>
		{/if}
		<Fld label="Kondisi" error={err.condition}>
			{#snippet children({ id, describedby, invalid })}
				<select {id} name="condition" aria-invalid={invalid} aria-describedby={describedby}>
					{#each Object.entries(CONDITION_LABEL) as [k, l] (k)}<option value={k} selected={(v.condition || 'healthy') === k}>{l}</option>{/each}
				</select>
			{/snippet}
		</Fld>
	</Section>

	<Section title="Catatan" optional>
		<Fld label="Catatan" error={err.notes} wide>
			{#snippet children({ id, describedby, invalid })}
				<textarea {id} name="notes" rows="2" maxlength="1000" aria-invalid={invalid} aria-describedby={describedby}>{v.notes}</textarea>
			{/snippet}
		</Fld>
	</Section>
</FormShell>

<style>
	.wide {
		margin: 0;
	}
	@media (min-width: 720px) {
		.wide {
			grid-column: 1 / -1;
		}
	}
</style>
